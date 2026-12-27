// Copyright (C) 2026 shpxdev
//
// Added to a pinned copy of meowcaller (MIT) at build time, inside its package,
// so the bot can drive meowcaller's media loop while keeping its own signaling.

package meowcaller

import (
	"context"
	"sync"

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
	cancel context.CancelFunc

	mu      sync.Mutex
	pending string
}

// StartHosted runs the media loop until Stop, or until it fails (reported through done).
func StartHosted(cfg HostedConfig, log zerolog.Logger, src AudioSource, sink AudioSink, done func(error)) *HostedCall {
	rd := &relayData{relayKeyASCII: cfg.RelayKey, relayTokens: cfg.Tokens}
	for _, ep := range cfg.Endpoints {
		rd.endpoints = append(rd.endpoints, relayEndpoint{
			relayName: ep.Name, tokenID: ep.TokenID, authTokenID: ep.AuthTokenID, isFNA: ep.FNA,
			addresses: []relayAddress{{ipv4: ep.IP, port: ep.Port}},
		})
	}
	e := &engine{c: &Client{log: log}, calls: map[string]*engineCall{}}
	e.sendCallNode = func(context.Context, waBinary.Node) error { return nil }

	call := &Call{eng: e, id: cfg.CallID, player: NewPlayer(), sink: sink}
	call.player.Play(src)

	direction := CallDirectionOutgoing
	if cfg.Inbound {
		direction = CallDirectionIncoming
	}
	ctx, cancel := context.WithCancel(context.Background())
	e.calls[cfg.CallID] = &engineCall{
		call: call, callKey: cfg.CallKey, relay: rd, selfLID: cfg.SelfLID, peerLID: cfg.PeerLID,
		direction: direction, started: true, cancel: cancel,
	}
	h := &HostedCall{eng: e, id: cfg.CallID, cancel: cancel}
	go func() {
		err := e.runMedia(ctx, cfg.CallID, call, cfg.CallKey, cfg.SelfLID, cfg.PeerLID, rd, cfg.Inbound)
		if ctx.Err() != nil {
			err = nil
		}
		cancel()
		done(err)
	}()
	return h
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

// Stop ends the media loop.
func (h *HostedCall) Stop() { h.cancel() }
