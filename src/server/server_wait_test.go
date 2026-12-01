package server

import (
	"testing"
	"time"
)

func TestWaitForDrawDefersLoopHooks(t *testing.T) {
	s := &Server{loopHooks: make(chan func(), 1)}
	ran := false
	s.loopHooks <- func() { ran = true }
	s.WaitForDraw(time.Millisecond)
	if ran || len(s.loopHooks) != 1 {
		t.Fatal("waiting for the draw ran a frame-boundary hook")
	}
}
