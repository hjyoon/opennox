package opennox

import (
	"bytes"
	"encoding/json"
	"io"
	"reflect"
	"testing"

	"github.com/opennox/opennox/v1/internal/inputtrace"
)

type inputTraceTestBuffer struct{ bytes.Buffer }

func (*inputTraceTestBuffer) Close() error { return nil }

func TestCursorMotionTraceRecordsFirstSubmissionAcrossGameReset(t *testing.T) {
	out := new(inputTraceTestBuffer)
	trace := &mouseInputTrace{Recorder: inputtrace.New(out)}
	t.Cleanup(func() { _ = trace.Close() })
	trace.cursorDrawn(1, 10)
	trace.frameSubmitted(10)
	trace.reset()
	trace.cursorDrawn(1, 25)
	trace.frameSubmitted(25)
	trace.cursorDrawn(2, 26)
	trace.reset()
	trace.cursorDrawn(2, 28)
	trace.frameSubmitted(28)
	if err := trace.Close(); err != nil {
		t.Fatal(err)
	}

	type observation struct {
		stage string
		id    uint64
		frame uint32
	}
	var got []observation
	dec := json.NewDecoder(out)
	for {
		var e inputtrace.Event
		if err := dec.Decode(&e); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		if e.MotionID != 0 {
			got = append(got, observation{e.Stage, e.MotionID, e.Frame})
		}
	}
	want := []observation{
		{"cursor_drawn", 1, 10},
		{"cursor_frame_submitted", 1, 10},
		{"cursor_drawn", 2, 26},
		{"cursor_frame_submitted", 2, 28},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("cursor motion trace = %v, want %v", got, want)
	}
}
