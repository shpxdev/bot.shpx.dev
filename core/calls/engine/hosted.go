// Copyright (C) 2026 shpxdev
//
// Added to a pinned copy of meowcaller (MIT) at build time, inside its package,
// so the bot can drive meowcaller's media loop while keeping its own signaling.

package meowcaller

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"sync"
	"time"

	waBinary "github.com/polymorfa/hypermeow/binary"
	"github.com/rs/zerolog"
)

// HostedEndpoint is one relay address as parsed by the host.
type HostedEndpoint struct {
	Name        string `json:"name"`
	IP          string `json:"ip"`
	Port        uint16 `json:"port"`
	TokenID     uint32 `json:"tokenId"`
	AuthTokenID uint32 `json:"authTokenId"`
	FNA         bool   `json:"fna"`
}

// HostedConfig is everything the media loop needs for a 1:1 audio call.
type HostedConfig struct {
	CallID    string
	CallKey   []byte
	SelfLID   string
	PeerLID   string
	Inbound   bool
	RelayKey  []byte
	Tokens    [][]byte
	Endpoints []HostedEndpoint
}

// HostedCall is a running media session.
type HostedCall struct {
	eng    *engine
	id     string
	ctx    context.Context
	cancel context.CancelFunc

	mu        sync.Mutex
	stopVideo context.CancelFunc
}

// StartHosted runs the media loop until Stop, or until it fails (reported through done).
func StartHosted(cfg HostedConfig, log zerolog.Logger, src AudioSource, sink AudioSink, video VideoSink, done func(error)) *HostedCall {
	rd := &relayData{relayKeyASCII: cfg.RelayKey, relayTokens: cfg.Tokens}
	for _, ep := range cfg.Endpoints {
		rd.endpoints = append(rd.endpoints, relayEndpoint{
			relayName: ep.Name, tokenID: ep.TokenID, authTokenID: ep.AuthTokenID, isFNA: ep.FNA,
			addresses: []relayAddress{{ipv4: ep.IP, port: 3480}},
		})
	}
	e := &engine{c: &Client{log: log}, calls: map[string]*engineCall{}}
	e.sendCallNode = func(context.Context, waBinary.Node) error { return nil }

	call := &Call{eng: e, id: cfg.CallID, player: NewPlayer(), sink: sink}
	call.player.Play(src)
	call.ReceiveVideo(video)

	direction := CallDirectionOutgoing
	if cfg.Inbound {
		direction = CallDirectionIncoming
	}
	ctx, cancel := context.WithCancel(context.Background())
	e.calls[cfg.CallID] = &engineCall{
		call: call, callKey: cfg.CallKey, relay: rd, selfLID: cfg.SelfLID, peerLID: cfg.PeerLID,
		direction: direction, started: true, cancel: cancel,
	}
	h := &HostedCall{eng: e, id: cfg.CallID, ctx: ctx, cancel: cancel}
	go func() {
		err := e.keepFirstReachable(ctx, rd)
		if err == nil {
			err = e.runMedia(ctx, cfg.CallID, call, cfg.CallKey, cfg.SelfLID, cfg.PeerLID, rd, cfg.Inbound)
		}
		if ctx.Err() != nil {
			err = nil
		}
		cancel()
		done(err)
	}()
	return h
}

// keepFirstReachable dials every relay at once and keeps the first that answers,
// since the preferred one is not always reachable.
func (e *engine) keepFirstReachable(ctx context.Context, rd *relayData) error {
	results := make(chan int, len(rd.endpoints))
	for i, ep := range rd.endpoints {
		addr := &net.UDPAddr{IP: net.ParseIP(ep.addresses[0].ipv4), Port: int(ep.addresses[0].port)}
		go func() {
			start := time.Now()
			ch, err := e.dialRelay(ctx, addr)
			if err != nil {
				e.c.log.Info().Str("relay_name", ep.relayName).Str("addr", addr.String()).Err(err).Msg("relay probe failed")
				results <- -1
				return
			}
			e.c.log.Info().Str("relay_name", ep.relayName).Str("addr", addr.String()).Dur("ms", time.Since(start)).Msg("relay probe ok")
			results <- i
			ch.Close()
		}()
	}
	total := len(rd.endpoints)
	for range total {
		if i := <-results; i >= 0 {
			rd.endpoints = []relayEndpoint{rd.endpoints[i]}
			return nil
		}
	}
	return fmt.Errorf("no relay answered (%d tried)", total)
}

// Rekey follows the device that actually answered.
func (h *HostedCall) Rekey(peerLID string) error {
	h.eng.mu.Lock()
	m := h.eng.calls[h.id]
	var fn func(string) error
	if m != nil {
		m.peerLID = peerLID
		fn = m.rekeyPeer
	}
	h.eng.mu.Unlock()
	if fn != nil {
		return fn(peerLID)
	}
	return nil
}

// videoFPS must match the rate the host encodes at (core/calls/video.js).
const videoFPS = 15

// PlayVideo sends an Annex-B H.264 clip, one access unit per frame interval,
// replacing any clip still playing.
func (h *HostedCall) PlayVideo(h264 []byte) {
	ctx, cancel := context.WithCancel(h.ctx)
	h.mu.Lock()
	if h.stopVideo != nil {
		h.stopVideo()
	}
	h.stopVideo = cancel
	h.mu.Unlock()

	units := splitAccessUnits(h264)
	go func() {
		defer cancel()
		const step = time.Second / videoFPS
		tick := time.NewTicker(step)
		defer tick.Stop()
		for len(units) > 0 {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
			// the sender only exists once the relay is connected
			if h.videoReady() && h.eng.sendVideoFrame(h.id, units[0], step) == nil {
				units = units[1:]
			}
		}
	}()
}

// StopVideo drops the clip being sent.
func (h *HostedCall) StopVideo() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.stopVideo != nil {
		h.stopVideo()
	}
}

func (h *HostedCall) videoReady() bool {
	h.eng.mu.Lock()
	defer h.eng.mu.Unlock()
	m := h.eng.calls[h.id]
	if m == nil || m.videoTx == nil {
		return false
	}
	if !m.localVideo {
		m.localVideo = true
		m.videoTx.enable(false)
	}
	return true
}

// splitAccessUnits cuts a stream at its access unit delimiters.
func splitAccessUnits(h264 []byte) [][]byte {
	delimiter := []byte{0, 0, 1, 9}
	var units [][]byte
	start := 0
	for from := 0; ; {
		i := bytes.Index(h264[from:], delimiter)
		if i < 0 {
			break
		}
		at := from + i
		from = at + len(delimiter)
		if at > 0 && h264[at-1] == 0 {
			at--
		}
		if at > start {
			units = append(units, h264[start:at])
			start = at
		}
	}
	if start < len(h264) {
		units = append(units, h264[start:])
	}
	return units
}

// Stop ends the media loop.
func (h *HostedCall) Stop() { h.cancel() }
