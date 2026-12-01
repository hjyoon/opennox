package server

import (
	"testing"
	"time"
)

func TestWaitForGameFrameDefersLoopHooks(t *testing.T) {
	s := &Server{loopHooks: make(chan func(), 1)}
	ran := false
	s.loopHooks <- func() { ran = true }
	s.WaitForGameFrame(time.Millisecond)
	if ran || len(s.loopHooks) != 1 {
		t.Fatal("waiting for a snapshot ran a frame-boundary hook")
	}
}
