package opennox

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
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

func TestGUIFPSPacketGraphUsesOriginalWordAccumulator(t *testing.T) {
	render := noxrender.NewRender(nil, nil)
	t.Cleanup(render.Part.Free)
	render.SetData(&noxrender.RenderData{})
	render.SetPixBuffer(noximage.NewImage16(image.Rect(0, 0, 64, 64)))
	g := gui.New(render)
	t.Cleanup(g.DestroyAll)
	counter := guiFPS{
		win:                             g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 32, 32, nil),
		networkGraphSampleIndex_6DE85C:  30,
		networkGraphDrawCount_6DE860:    2,
		receivedPacketsSinceDraw_6DE85A: 0xffff,
	}
	counter.networkGraphSamples_6DE81C[30] = 2
	counter.networkGraphSamples_6DE81C[0] = 0xffff
	counter.noteReceivedPacket_470A80()
	counter.guiDrawFPS(render, counter.win, 77*time.Millisecond)
	if got := counter.networkGraphSamples_6DE81C[30]; got != 2 {
		t.Errorf("wrapped packet WORD added a sample: slot 30 = %d, want 2", got)
	}
	if counter.networkGraphSampleIndex_6DE85C != 0 || counter.networkGraphDrawCount_6DE860 != 0 ||
		counter.networkGraphSamples_6DE81C[0] != 0xffff {
		t.Errorf("ring rotation = index %d, draw count %d, first sample %d",
			counter.networkGraphSampleIndex_6DE85C, counter.networkGraphDrawCount_6DE860, counter.networkGraphSamples_6DE81C[0])
	}
	counter.noteReceivedPacket_470A80()
	counter.noteReceivedPacket_470A80()
	counter.guiDrawFPS(render, counter.win, 77*time.Millisecond)
	if got := counter.networkGraphSamples_6DE81C[0]; got != 0 {
		t.Errorf("one draw should wrap the active sample WORD once, got %d", got)
	}
}

func TestGUIFPSPingCaptionUsesOriginalDWORD(t *testing.T) {
	for _, tc := range []struct {
		millis uint32
		text   string
		ink    color.Color
	}{
		{0, "0", nox_color_green},
		{249, "249", nox_color_green},
		{250, "250", nox_color_yellow_2589772},
		{499, "499", nox_color_yellow_2589772},
		{500, "500", nox_color_red},
		{0x80000000, "-2147483648", nox_color_red},
		{0xffffffff, "-1", nox_color_red},
	} {
		text, ink := formatFPSCounterPing_470945(time.Duration(tc.millis) * time.Millisecond)
		if text != tc.text || ink != tc.ink {
			t.Errorf("ping word %#x shows %q in %v, want %q in %v", tc.millis, text, ink, tc.text, tc.ink)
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
