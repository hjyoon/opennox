package opennox

import (
	"image"
	"image/color"
	"testing"
	"time"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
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

func TestNetworkPerfmonGraphsUseEachClientsHistory(t *testing.T) {
	oldSize, oldHost := videoCanvasSize(), noxflags.GetGame()&noxflags.GameHost
	t.Cleanup(func() {
		setVideoCanvasSize(oldSize)
		noxflags.SetGame(oldHost)
	})
	size := image.Pt(640, 480)
	setVideoCanvasSize(size)
	noxflags.UnsetGame(noxflags.GameHost)

	world := server.New(nil, nil, strman.New())
	t.Cleanup(world.Close)
	plot := func(packetBytes int, roundTrip time.Duration) *noximage.Image16 {
		render := noxrender.NewRender(nil, world)
		t.Cleanup(render.Part.Free)
		render.SetData(&noxrender.RenderData{})
		render.Data().SetRenderBounds(image.Rectangle{Max: size})
		render.Data().SetRenderClipRect_49F6F0(image.Point{}, size)
		canvas := noximage.NewImage16(image.Rectangle{Max: size})
		render.SetPixBuffer(canvas)
		c := &Client{
			Client: &client.Client{Server: world},
			r:      NewNoxRender(render),
			networkDiagnostics: clientNetworkDiagnostics{
				lastServerDatagramBytes_69B7F4: packetBytes,
				clientRoundTripTime_85298C:     roundTrip,
			},
		}
		c.drawBandwidth(c.networkPacketSize())
		c.drawPing()
		if render.Data().Clip() {
			t.Error("network graphs left clipping enabled")
		}
		return canvas
	}

	first := plot(80, 100*time.Millisecond)
	second := plot(40, 400*time.Millisecond)
	wrapped := plot(0, 0x80000000*time.Millisecond)
	if got := wrapped.Pix[wrapped.PixOffset(635, 430)]; got != uint16(noxcolor.ToRGBA5551Color(nox_color_green)) {
		t.Errorf("wrapped native ping sample lies above its zero baseline: pixel=%#x", got)
	}
	clipped := plot(0, (1<<32-2000)*time.Millisecond)
	if got := clipped.Pix[clipped.PixOffset(630, 430)]; got != uint16(noxcolor.ToRGBA5551Color(nox_color_green)) {
		t.Errorf("clipping an off-canvas sample dropped the visible start: pixel=%#x", got)
	}
	for _, graph := range []struct {
		name  string
		ink   color.Color
		baseY int
		peakA int
		peakB int
	}{
		{"bandwidth", nox_color_yellow_2589772, 479, 20, 10},
		{"ping", nox_color_green, 430, 6, 24},
	} {
		t.Run(graph.name, func(t *testing.T) {
			ink := uint16(noxcolor.ToRGBA5551Color(graph.ink))
			hasInk := func(canvas *noximage.Image16, x, y int) bool { return canvas.Pix[canvas.PixOffset(x, y)] == ink }
			if !hasInk(first, 635, graph.baseY-graph.peakA) || !hasInk(second, 635, graph.baseY-graph.peakB) {
				t.Error("latest sample is missing from the right edge")
			}
			if hasInk(second, 630, graph.baseY-graph.peakA) {
				t.Error("the first client's sample appears on the second client's plot")
			}
			for y := graph.baseY - 29; y < graph.baseY; y++ {
				if hasInk(second, 636, y) {
					t.Fatalf("sample connects back to the start after the right edge at y=%d", y)
				}
			}
		})
	}
}
