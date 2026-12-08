// Package inputtrace records opt-in mouse diagnostics off the game thread.
package inputtrace

import (
	"encoding/json"
	"errors"
	"io"
	"sync"
	"time"
)

const Filename = "input-trace.jsonl"

// ControlMark locates a traced control record in an outgoing packet stream.
// Marks accompany the Go-owned queue only and are never sent on the wire.
type ControlMark struct {
	Offset int
	ID     uint64
}

// Event carries no coordinates, key text or network identities. ElapsedUS
// uses the same monotonic origin in both rotated log segments.
type Event struct {
	Stage     string    `json:"stage"`
	ID        uint64    `json:"id,omitempty"`
	MotionID  uint64    `json:"motion_id,omitempty"`
	PressID   uint64    `json:"press_id,omitempty"`
	ElapsedUS int64     `json:"elapsed_us"`
	Button    string    `json:"button,omitempty"`
	Edge      string    `json:"edge,omitempty"`
	Tick      uint      `json:"input_tick,omitempty"`
	Frame     uint32    `json:"game_frame,omitempty"`
	Control   string    `json:"control,omitempty"`
	Object    uint32    `json:"object_code,omitempty"`
	Detail    string    `json:"detail,omitempty"`
	At        time.Time `json:"-"`
}

type Recorder struct {
	start  time.Time
	events chan Event
	done   chan struct{}

	mu      sync.Mutex
	closed  bool
	dropped uint64
	err     error // Published by closing done.
}

func New(out io.WriteCloser) *Recorder {
	r := &Recorder{
		start: time.Now(), events: make(chan Event, 2048), done: make(chan struct{}),
	}
	go r.write(out)
	return r
}

// Record never waits for file I/O.
func (r *Recorder) Record(e Event) {
	if r == nil {
		return
	}
	if e.At.IsZero() {
		e.At = time.Now()
	}
	e.ElapsedUS = e.At.Sub(r.start).Microseconds()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return
	}
	select {
	case r.events <- e:
	default:
		r.dropped++
	}
}

func (r *Recorder) Close() error {
	r.mu.Lock()
	if !r.closed {
		r.closed = true
		close(r.events)
	}
	r.mu.Unlock()
	<-r.done
	return r.err
}

func (r *Recorder) write(out io.WriteCloser) {
	enc := json.NewEncoder(out)
	err := enc.Encode(struct {
		Stage   string    `json:"stage"`
		Version int       `json:"schema_version"`
		Started time.Time `json:"started"`
	}{"trace_start", 1, r.start.UTC()})
	for e := range r.events {
		if err == nil {
			err = enc.Encode(e)
		}
	}
	if err == nil {
		err = enc.Encode(struct {
			Stage   string `json:"stage"`
			Dropped uint64 `json:"dropped"`
		}{"trace_end", r.dropped})
	}
	r.err = errors.Join(err, out.Close())
	close(r.done)
}
