package opennox

import (
	"testing"
	"time"
)

func TestPerfmonRetriesZeroElapsedSample4365DF(t *testing.T) {
	const previous = time.Second
	m := Perfmon{nextCnt: 10, prevTicks: previous, fps: 30}
	for _, tc := range []struct {
		name      string
		frame     uint
		tick      time.Duration
		wantClock bool
		wantNext  uint
		wantPrev  time.Duration
		wantFPS   int
	}{
		{"before sample", 9, previous, false, 10, previous, 30},
		{"same tick", 10, previous, true, 10, previous, 30},
		{"fraction of a millisecond", 11, previous + 500*time.Microsecond, true, 10, previous, 30},
		{"retry succeeds", 12, previous + 200*time.Millisecond, true, 22, previous + 200*time.Millisecond, 50},
		{"wait for next sample", 21, previous + 500*time.Millisecond, false, 22, previous + 200*time.Millisecond, 50},
		{"regular sample after recovery", 22, previous + 500*time.Millisecond, true, 32, previous + 500*time.Millisecond, 33},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m.cnt = tc.frame
			called := false
			m.sampleFPS_4365DF(func() time.Duration {
				called = true
				if m.nextCnt != tc.frame+10 {
					t.Fatalf("sampling deadline before clock read = %d, want %d", m.nextCnt, tc.frame+10)
				}
				return tc.tick
			})
			if called != tc.wantClock || m.nextCnt != tc.wantNext || m.prevTicks != tc.wantPrev || m.fps != tc.wantFPS {
				t.Fatalf("clock read=%t, next=%d, last=%s, FPS=%d, want %t, %d, %s, %d",
					called, m.nextCnt, m.prevTicks, m.fps, tc.wantClock, tc.wantNext, tc.wantPrev, tc.wantFPS)
			}
		})
	}
}
