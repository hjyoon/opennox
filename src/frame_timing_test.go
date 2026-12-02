package opennox

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/opennox/opennox/v1/client/render"
)

func TestFrameTimingReportsIntervalsAndSlowStages(t *testing.T) {
	var output bytes.Buffer
	timing := newFrameTiming(slog.New(slog.NewTextHandler(&output, nil)), 40*time.Millisecond)
	start := time.Unix(1, 0)
	for i, elapsed := range []time.Duration{0, 30, 80, 100} {
		timing.current = frameTimingStages{
			started:      start.Add(elapsed*time.Millisecond - 10*time.Millisecond),
			serverUpdate: time.Millisecond,
			presentation: render.PresentationTiming{Finished: start.Add(elapsed * time.Millisecond)},
		}
		if elapsed == 80 {
			timing.current.presentation.Swap = 8 * time.Millisecond
		}
		timing.record(uint32(i+1), true)
	}
	timing.reset()
	// The next accepted presentation begins a new window after a long pause.
	timing.current.presentation.Finished = start.Add(time.Minute)
	timing.record(5, true)
	timing.close()

	log := output.String()
	if strings.Count(log, "slow frame") != 1 ||
		strings.Count(log, "frame timing summary") != 1 {
		t.Fatalf("unexpected timing reports:\n%s", log)
	}
	for _, text := range []string{"frame=3", "interval=50ms", "swap=8ms", "server_update=1ms",
		"samples=3", "avg_fps=30", "p99=50ms", "max=50ms", "slow_frames=1"} {
		if !strings.Contains(log, text) {
			t.Errorf("missing %q in timing reports:\n%s", text, log)
		}
	}
}
