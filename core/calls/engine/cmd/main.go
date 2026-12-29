// Copyright (C) 2026 shpxdev
//
// Call media engine: framed messages on stdin/stdout, one process for all calls.
// Frame: uint32 header length, JSON header, uint32 body length, body.

package main

import (
	"bufio"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"os"
	"sync"
	"time"

	"github.com/purpshell/meowcaller"
	"github.com/rs/zerolog"
)

const maxFrame = 64 << 20

type header struct {
	Type   string  `json:"type"`
	CallID string  `json:"callId,omitempty"`
	Event  string  `json:"event,omitempty"`
	Detail string  `json:"detail,omitempty"`
	Level  string  `json:"level,omitempty"`
	Msg    string  `json:"msg,omitempty"`
	PeerID string  `json:"peerLid,omitempty"`
	Cfg    *config `json:"cfg,omitempty"`

	Timestamp   uint32 `json:"timestamp,omitempty"`
	Orientation int    `json:"orientation,omitempty"`
}

type config struct {
	Key     string `json:"key"`
	CallID  string `json:"callId"`
	CallKey string `json:"callKey"`
	SelfLID string `json:"selfLid"`
	PeerLID string `json:"peerLid"`
	Inbound bool   `json:"inbound"`
	Relay   struct {
		Key       string                      `json:"key"`
		Tokens    []*string                   `json:"tokens"`
		Endpoints []meowcaller.HostedEndpoint `json:"endpoints"`
	} `json:"relay"`
}

var outMu sync.Mutex

func send(h header, body []byte) {
	j, err := json.Marshal(h)
	if err != nil {
		return
	}
	buf := binary.BigEndian.AppendUint32(nil, uint32(len(j)))
	buf = append(buf, j...)
	buf = binary.BigEndian.AppendUint32(buf, uint32(len(body)))
	buf = append(buf, body...)
	outMu.Lock()
	defer outMu.Unlock()
	if _, err := os.Stdout.Write(buf); err != nil {
		os.Exit(1)
	}
}

func readPart(r io.Reader) ([]byte, error) {
	var n [4]byte
	if _, err := io.ReadFull(r, n[:]); err != nil {
		return nil, err
	}
	size := binary.BigEndian.Uint32(n[:])
	if size > maxFrame {
		return nil, io.ErrUnexpectedEOF
	}
	b := make([]byte, size)
	_, err := io.ReadFull(r, b)
	return b, err
}

// queue is a live source: it never ends, sends silence when empty and
// reports "played" each time everything queued has been sent.
type queue struct {
	mu      sync.Mutex
	samples []float32
	playing bool
	key     string
}

func (q *queue) ReadFrame() ([]float32, error) {
	q.mu.Lock()
	if len(q.samples) == 0 {
		finished := q.playing
		q.playing = false
		q.mu.Unlock()
		if finished {
			send(header{Type: "event", CallID: q.key, Event: "played"}, nil)
		}
		return nil, nil
	}
	frame := make([]float32, meowcaller.FrameSamples)
	n := copy(frame, q.samples)
	q.samples = q.samples[n:]
	q.mu.Unlock()
	return frame, nil
}

func (q *queue) Close() error { return nil }

func (q *queue) push(pcm []byte) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i := 0; i+1 < len(pcm); i += 2 {
		q.samples = append(q.samples, float32(int16(binary.LittleEndian.Uint16(pcm[i:])))/32768)
	}
	q.playing = q.playing || len(q.samples) > 0
}

func (q *queue) clear() {
	q.mu.Lock()
	q.samples, q.playing = nil, false
	q.mu.Unlock()
}

// sink forwards the peer's audio to the host as 16 kHz s16le.
type sink struct {
	key    string
	active sync.Once
}

func (s *sink) WriteFrame(frame []float32) error {
	s.active.Do(func() { send(header{Type: "event", CallID: s.key, Event: "active"}, nil) })
	pcm := make([]byte, 0, len(frame)*2)
	for _, v := range frame {
		x := max(-1, min(1, v))
		pcm = binary.LittleEndian.AppendUint16(pcm, uint16(int16(x*32767)))
	}
	send(header{Type: "pcm", CallID: s.key}, pcm)
	return nil
}

func (s *sink) Close() error { return nil }

// videoSink forwards the peer's H.264 access units, stamped on the 90 kHz video clock.
type videoSink struct {
	key         string
	since       time.Time
	orientation int
}

func (v *videoSink) SetOrientation(o int) { v.orientation = o }

func (v *videoSink) WriteVideo(unit []byte) error {
	if v.since.IsZero() {
		v.since = time.Now()
	}
	send(header{
		Type: "video", CallID: v.key,
		Timestamp:   uint32(time.Since(v.since).Microseconds() * 9 / 100),
		Orientation: max(v.orientation, 0),
	}, unit)
	return nil
}

func (v *videoSink) Close() error { return nil }

type session struct {
	call *meowcaller.HostedCall
	q    *queue
}

var (
	mu       sync.Mutex
	sessions = map[string]*session{}
	// audio queued before the media loop starts must not be lost
	queues = map[string]*queue{}
)

func queueFor(key string) *queue {
	if q := queues[key]; q != nil {
		return q
	}
	q := &queue{key: key}
	queues[key] = q
	return q
}

func decode(c *config) (meowcaller.HostedConfig, error) {
	out := meowcaller.HostedConfig{
		CallID: c.CallID, SelfLID: c.SelfLID, PeerLID: c.PeerLID, Inbound: c.Inbound,
		Endpoints: c.Relay.Endpoints,
	}
	var err error
	if out.CallKey, err = base64.StdEncoding.DecodeString(c.CallKey); err != nil {
		return out, err
	}
	if out.RelayKey, err = base64.StdEncoding.DecodeString(c.Relay.Key); err != nil {
		return out, err
	}
	for _, t := range c.Relay.Tokens {
		var b []byte
		if t != nil {
			if b, err = base64.StdEncoding.DecodeString(*t); err != nil {
				return out, err
			}
		}
		out.Tokens = append(out.Tokens, b)
	}
	return out, nil
}

func start(c *config, log zerolog.Logger) {
	cfg, err := decode(c)
	if err != nil {
		send(header{Type: "event", CallID: c.Key, Event: "ended", Detail: "bad call configuration"}, nil)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if sessions[c.Key] != nil {
		return
	}
	s := &session{q: queueFor(c.Key)}
	sessions[c.Key] = s
	s.call = meowcaller.StartHosted(cfg, log.With().Str("call", c.CallID).Logger(), s.q, &sink{key: c.Key}, &videoSink{key: c.Key}, func(err error) {
		mu.Lock()
		current := sessions[c.Key] == s
		if current {
			delete(sessions, c.Key)
			delete(queues, c.Key)
		}
		mu.Unlock()
		if current && err != nil {
			send(header{Type: "event", CallID: c.Key, Event: "ended", Detail: err.Error()}, nil)
		}
	})
}

type logWriter struct{}

func (logWriter) Write(p []byte) (int, error) {
	send(header{Type: "log", Level: "debug", Msg: string(p)}, nil)
	return len(p), nil
}

func main() {
	log := zerolog.New(logWriter{}).Level(zerolog.InfoLevel)
	in := bufio.NewReader(os.Stdin)
	send(header{Type: "ready"}, nil)
	for {
		raw, err := readPart(in)
		if err != nil {
			return
		}
		body, err := readPart(in)
		if err != nil {
			return
		}
		var h header
		if json.Unmarshal(raw, &h) != nil {
			continue
		}
		switch h.Type {
		case "start":
			if h.Cfg != nil {
				start(h.Cfg, log)
			}
		case "stop":
			mu.Lock()
			if s := sessions[h.CallID]; s != nil {
				s.call.Stop()
				delete(sessions, h.CallID)
			}
			delete(queues, h.CallID)
			mu.Unlock()
		case "rekey":
			mu.Lock()
			s := sessions[h.CallID]
			mu.Unlock()
			if s != nil {
				if err := s.call.Rekey(h.PeerID); err != nil {
					send(header{Type: "event", CallID: h.CallID, Event: "error", Detail: err.Error()}, nil)
				}
			}
		case "play":
			mu.Lock()
			q := queueFor(h.CallID)
			mu.Unlock()
			q.push(body)
		case "clear":
			mu.Lock()
			q := queueFor(h.CallID)
			mu.Unlock()
			q.clear()
			mu.Lock()
			if s := sessions[h.CallID]; s != nil {
				s.call.StopVideo()
			}
			mu.Unlock()
		case "playVideo":
			mu.Lock()
			s := sessions[h.CallID]
			mu.Unlock()
			if s != nil {
				s.call.PlayVideo(body)
			}
		}
	}
}
