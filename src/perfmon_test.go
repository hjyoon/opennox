package opennox

import (
	"image"
	"image/color"
	"testing"
	"time"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func TestPerfmonRetriesZeroElapsedSample4365DF(t *testing.T) {
	const previous = time.Second
	m := newPerfmon()
	m.lastFPSSampleMillis_69B354 = uint32(previous.Milliseconds())
	for _, tc := range []struct {
		name      string
		frame     uint32
		tick      time.Duration
		wantClock bool
		wantNext  uint32
		wantPrev  time.Duration
		wantFPS   uint32
	}{
		{"before sample", 9, previous, false, 10, previous, 30},
		{"same tick", 10, previous, true, 10, previous, 30},
		{"fraction of a millisecond", 11, previous + 500*time.Microsecond, true, 10, previous, 30},
		{"retry succeeds", 12, previous + 200*time.Millisecond, true, 22, previous + 200*time.Millisecond, 50},
		{"wait for next sample", 21, previous + 500*time.Millisecond, false, 22, previous + 200*time.Millisecond, 50},
		{"regular sample after recovery", 22, previous + 500*time.Millisecond, true, 32, previous + 500*time.Millisecond, 33},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m.renderedFrames_69B34C = tc.frame
			called := false
			m.sampleFPS_4365DF(func() time.Duration {
				called = true
				if m.nextFPSSampleFrame_59BEEC != tc.frame+10 {
					t.Fatalf("sampling deadline before clock read = %d, want %d", m.nextFPSSampleFrame_59BEEC, tc.frame+10)
				}
				return tc.tick
			})
			wantMillis := uint32(tc.wantPrev.Milliseconds())
			if called != tc.wantClock || m.nextFPSSampleFrame_59BEEC != tc.wantNext ||
				m.lastFPSSampleMillis_69B354 != wantMillis || m.displayedFPS_59BEE4 != tc.wantFPS {
				t.Fatalf("clock read=%t, next=%d, last=%dms, FPS=%d, want %t, %d, %dms, %d",
					called, m.nextFPSSampleFrame_59BEEC, m.lastFPSSampleMillis_69B354, m.displayedFPS_59BEE4,
					tc.wantClock, tc.wantNext, wantMillis, tc.wantFPS)
			}
		})
	}
}

func TestPerfmonSamplesFPSWithOriginalDWORDClock(t *testing.T) {
	if got := newPerfmon().displayedFPS_59BEE4; got != 30 {
		t.Errorf("FPS before the first sample = %d, want 30", got)
	}
	for _, tc := range []struct {
		name      string
		frame     uint32
		previous  time.Duration
		current   time.Duration
		wantFPS   uint32
		wantFrame uint32
	}{
		{"whole millisecond comparison", 10, time.Second - 400*time.Microsecond, time.Second + 100*time.Microsecond, 10000, 20},
		{"clock rollover", 10, 0xfffffffe * time.Millisecond, 3 * time.Millisecond, 2000, 20},
		{"frame rollover", 0xffffffff, time.Second, time.Second + 200*time.Millisecond, 50, 9},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := Perfmon{
				nextFPSSampleFrame_59BEEC:  tc.frame,
				renderedFrames_69B34C:      tc.frame,
				lastFPSSampleMillis_69B354: uint32(tc.previous.Milliseconds()),
				displayedFPS_59BEE4:        31,
			}
			m.sampleFPS_4365DF(func() time.Duration { return tc.current })
			if m.displayedFPS_59BEE4 != tc.wantFPS || m.nextFPSSampleFrame_59BEEC != tc.wantFrame {
				t.Errorf("FPS = %d deadline = %d, want %d and %d", m.displayedFPS_59BEE4, m.nextFPSSampleFrame_59BEEC, tc.wantFPS, tc.wantFrame)
			}
		})
	}
}

func newPerfmonTestCanvas(t *testing.T, world *server.Server, size image.Point) (*Client, *noximage.Image16) {
	t.Helper()
	render := noxrender.NewRender(nil, world)
	t.Cleanup(render.Part.Free)
	render.SetData(&noxrender.RenderData{})
	render.Data().SetRenderBounds(image.Rectangle{Max: size})
	render.Data().SetRenderClipRect_49F6F0(image.Point{}, size)
	canvas := noximage.NewImage16(image.Rectangle{Max: size})
	render.SetPixBuffer(canvas)
	return &Client{Client: &client.Client{Server: world}, r: NewNoxRender(render)}, canvas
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
		c, canvas := newPerfmonTestCanvas(t, world, size)
		c.networkDiagnostics = clientNetworkDiagnostics{
			lastServerDatagramBytes_69B7F4: packetBytes,
			clientRoundTripTime_85298C:     roundTrip,
		}
		c.drawBandwidth(c.networkPacketSize())
		c.drawPing()
		if c.r.Data().Clip() {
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

func TestFPSAndProfileGraphsEndAtTheirNewestSample(t *testing.T) {
	previousSize := videoCanvasSize()
	t.Cleanup(func() { setVideoCanvasSize(previousSize) })
	size := image.Pt(640, 480)
	setVideoCanvasSize(size)
	world := server.New(nil, nil, strman.New())
	t.Cleanup(world.Close)
	c, canvas := newPerfmonTestCanvas(t, world, size)
	m := &Perfmon{
		displayedFPS_59BEE4:        18,
		fpsHistoryIndex_69AD3C:     127,
		profileHistoryIndex_69B140: 127,
		clientProfileMillis_69A92C: 3,
	}
	c.drawFPS(m)
	c.drawProfile(m, 50)

	red := uint16(noxcolor.ToRGBA5551Color(nox_color_red))
	blue := uint16(noxcolor.ToRGBA5551Color(defaultSkyBlue_85B7D0))
	for _, sample := range []struct {
		series    string
		end       image.Point
		baselineY int
		ink       uint16
	}{
		{"FPS", image.Pt(635, 12), 30, red},
		{"client", image.Pt(635, 90), 90, blue},
		{"server", image.Pt(635, 75), 90, red},
	} {
		if got := canvas.Pix[canvas.PixOffset(sample.end.X, sample.end.Y)]; got != sample.ink {
			t.Errorf("%s latest sample at %v is %#x, want %#x", sample.series, sample.end, got, sample.ink)
		}
		for y := sample.baselineY - 30; y <= sample.baselineY; y++ {
			if canvas.Pix[canvas.PixOffset(636, y)] == sample.ink {
				t.Errorf("%s repeats the start of the history at x=636 y=%d", sample.series, y)
				break
			}
		}
	}
}

func TestPerfmonProfileMeasuresWholeWrappingMilliseconds(t *testing.T) {
	previous := platform.Get()
	t.Cleanup(func() { platform.Set(previous) })
	clock := &platformE2E{}
	platform.Set(clock)
	var m Perfmon

	clock.tick(600 * time.Microsecond)
	stopClient := m.startProfileClient()
	clock.tick(400 * time.Microsecond)
	stopClient()
	if got := m.clientProfileMillis_69A92C; got != 1 {
		t.Errorf("profile across a millisecond boundary = %dms, want 1ms", got)
	}

	clock.tick((1<<32 - 2) * time.Millisecond)
	var world Server
	stopServer := world.startProfileServer()
	clock.tick(3 * time.Millisecond)
	stopServer()
	if got := world.serverProfileMillis_69A934; got != 3 {
		t.Errorf("profile across a DWORD wrap = %dms, want 3ms", got)
	}
}

func TestPerfmonDrawAllowsRosterWithoutLocalHostSocket(t *testing.T) {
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
	local := world.Players.ResetInd(server.HostPlayerIndex)
	local.NetCodeVal = 1
	local.SetName("Local")
	c, _ := newPerfmonTestCanvas(t, world, size)
	c.srv = &Server{Server: world}
	m := newPerfmon()
	m.enabled = true
	if world.NetStr.Host() != nil || len(world.Players.List()) != 1 {
		t.Fatal("the fixture must contain a local roster entry with no host socket")
	}
	c.DrawPerfmon(m)
	if m.renderedFrames_69B34C != 1 {
		t.Fatal("the performance monitor did not finish the frame")
	}
}

func TestPerfmonProfilesUseClientAndServerUpdateOwners(t *testing.T) {
	if isDedicatedServer {
		t.Skip("requires the client draw callback")
	}
	previousClock, previousSize := platform.Get(), videoCanvasSize()
	oldHost := noxflags.GetGame() & noxflags.GameHost
	t.Cleanup(func() {
		platform.Set(previousClock)
		setVideoCanvasSize(previousSize)
		noxflags.SetGame(oldHost)
	})
	clock := &platformE2E{}
	platform.Set(clock)
	size := image.Pt(640, 480)
	setVideoCanvasSize(size)
	noxflags.UnsetGame(noxflags.GameHost)

	type sample struct {
		client     *Client
		canvas     *noximage.Image16
		clientTime int
		serverTime int
	}
	var samples []sample
	for _, times := range [][2]int{{10, 20}, {40, 60}} {
		world := &Server{Server: server.New(nil, nil, strman.New())}
		t.Cleanup(world.Server.Close)
		c, canvas := newPerfmonTestCanvas(t, world.Server, size)
		c.srv = world
		c.perfmon = *newPerfmon()
		c.perfmon.enabled = true
		c.DrawFunc = func() bool {
			clock.tick(time.Duration(times[0]) * time.Millisecond)
			return false
		}
		world.SetGameTickHandler_43DDF0(func() bool {
			clock.tick(time.Duration(times[1]) * time.Millisecond)
			return true
		})
		if !world.Update() || c.Update() {
			t.Fatal("unexpected update result in the timing fixture")
		}
		samples = append(samples, sample{c, canvas, times[0], times[1]})
	}

	for i, sample := range samples {
		sample.client.DrawPerfmon(&sample.client.perfmon)
		for _, entry := range []struct {
			name   string
			millis int
			ink    color.Color
		}{
			{"client", sample.clientTime, defaultSkyBlue_85B7D0},
			{"server", sample.serverTime, nox_color_red},
		} {
			y := 90 - 30*entry.millis/100
			got := sample.canvas.Pix[sample.canvas.PixOffset(635, y)]
			if want := uint16(noxcolor.ToRGBA5551Color(entry.ink)); got != want {
				t.Errorf("world %d %s graph has %#x at the %dms endpoint, want %#x", i+1, entry.name, got, entry.millis, want)
			}
		}
	}

	clock.tick(2 * time.Second)
	for i, sample := range samples {
		world := sample.client.srv
		world.logBandwidthSamples()
		if world.lastBandwidthLogAt != clock.Ticks() || !world.bandwidthLogHeaderWritten {
			t.Errorf("world %d skipped its first bandwidth log", i+1)
		}
	}
}
