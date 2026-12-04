package opennox

import (
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
)

func TestGUIFPSRoundsMeasuredDrawRate(t *testing.T) {
	const start = 15000
	for _, tc := range []struct {
		elapsed uint64
		want    int
	}{
		{333, 30},
		{334, 30},
		{345, 29},
		{400, 25},
	} {
		var counter guiFPS
		for i := range uint64(10) {
			counter.sample(start + i*tc.elapsed/10)
		}
		if counter.fps != 0 {
			t.Fatal("FPS was sampled before ten draw intervals")
		}
		counter.sample(start + tc.elapsed)
		if counter.fps != tc.want {
			t.Errorf("ten intervals in %d ms = %d FPS, want %d", tc.elapsed, counter.fps, tc.want)
		}
	}
}

func TestGUIFPSReopenStartsANewSample(t *testing.T) {
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	counter := guiFPS{win: g.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusHidden, 0, 0, 32, 32, nil)}
	counter.toggleFPSCounter_470A60()
	for i := range uint64(11) {
		counter.sample(i * 40)
	}
	if counter.fps != 25 {
		t.Fatalf("initial FPS = %d, want 25", counter.fps)
	}
	counter.toggleFPSCounter_470A60()
	counter.toggleFPSCounter_470A60()
	for i := range uint64(11) {
		counter.sample(10000 + i*33)
	}
	if counter.fps != 30 {
		t.Fatalf("reopened counter included the hidden interval: FPS = %d, want 30", counter.fps)
	}
}
