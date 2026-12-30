//go:build !server

package opennox

import (
	"image"
	"log/slog"
	"testing"

	"github.com/opennox/libs/noximage"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
)

func TestClipWallSegment(t *testing.T) {
	c := new(Client)
	c.tiles.sightScanlineCrossingCounts_956A00[4] = 2
	c.tiles.sightScanlineCrossings_957820[4].crossingX = [sightCrossingsPerRow]int{10, 20}
	var cli legacy.Client = c
	for _, tc := range []struct {
		from, to    image.Point
		left, right int
		visible     bool
	}{
		{image.Pt(1, 4), image.Pt(24, 4), 10, 20, true},
		{image.Pt(24, 4), image.Pt(1, 4), 10, 20, true},
		{image.Pt(24, 4), image.Pt(25, 4), 0, 0, true},
		{image.Pt(1, 5), image.Pt(24, 5), 0, 640, false},
	} {
		if l, r, ok := cli.ClipWallSegment(tc.from, tc.to, 0, 640); l != tc.left || r != tc.right || ok != tc.visible {
			t.Errorf("segment %v–%v = (%d, %d, %t), want (%d, %d, %t)", tc.from, tc.to, l, r, ok, tc.left, tc.right, tc.visible)
		}
	}
}

func TestClipWallSegmentPastTopSightRow(t *testing.T) {
	previousWidth, previousHeight := nox_win_width, nox_win_height
	nox_win_width, nox_win_height = 640, 480
	t.Cleanup(func() { nox_win_width, nox_win_height = previousWidth, previousHeight })

	c := new(Client)
	// GAME.EXE 004C42A0 checks for sight while walking upward from below
	// the viewport. With empty rows it returns false after scanning past Y=0.
	from, to := image.Pt(14, 483), image.Pt(50, 0)
	left, right, visible := c.ClipWallSegment(from, to, 0, 640)
	if left != 14 || right != 640 || visible {
		t.Fatalf("clipped segment = (%d, %d, %t), want (14, 640, false)", left, right, visible)
	}
}

func TestClipWallSegmentRoundsEveryRowTowardZero(t *testing.T) {
	previousWidth, previousHeight := nox_win_width, nox_win_height
	nox_win_width, nox_win_height = 80, 28
	t.Cleanup(func() { nox_win_width, nox_win_height = previousWidth, previousHeight })
	c := new(Client)
	for row := 3; row <= 24; row++ {
		c.tiles.sightScanlineCrossingCounts_956A00[row] = 4
		c.tiles.sightScanlineCrossings_957820[row].crossingX = [sightCrossingsPerRow]int{8, 20, 28, 50}
	}
	// GAME.EXE 004C42A0 sees different entry and exit columns when each
	// sample is stored using the original x87 rounding mode.
	for _, tc := range []struct {
		start, end  image.Point
		left, right int
	}{
		{image.Pt(28, 0), image.Pt(50, 6), 37, 80},
		{image.Pt(0, 8), image.Pt(52, 14), 7, 25},
	} {
		left, right, visible := c.ClipWallSegment(tc.start, tc.end, 0, 80)
		if left != tc.left || right != tc.right || !visible {
			t.Errorf("wall %v to %v = (%d, %d, %t), want (%d, %d, true)",
				tc.start, tc.end, left, right, visible, tc.left, tc.right)
		}
	}
}

func TestClipWallSegmentDoesNotUseLastRowForAnEmptyOutsideRow(t *testing.T) {
	previousWidth, previousHeight := nox_win_width, nox_win_height
	nox_win_width, nox_win_height = 1920, 900
	t.Cleanup(func() { nox_win_width, nox_win_height = previousWidth, previousHeight })
	c := new(Client)
	c.tiles.sightScanlineCrossingCounts_956A00[899] = 2
	c.tiles.sightScanlineCrossings_957820[899].crossingX = [sightCrossingsPerRow]int{7, 487}
	left, right, visible := c.ClipWallSegment(image.Pt(55, 904), image.Pt(414, 904), 0, 1920)
	if left != 0 || right != 1920 || visible {
		t.Fatalf("wall below the sight raster = (%d, %d, %t), want (0, 1920, false)", left, right, visible)
	}
}

func TestSightScanlineSlopesMatchGAMEEXE_4C52E0(t *testing.T) {
	previousHeight := nox_win_height
	nox_win_height = 8
	t.Cleanup(func() { nox_win_height = previousHeight })

	vertices := []image.Point{{X: 2, Y: 1}, {X: 14, Y: 4}, {X: 11, Y: 7}, {Y: 4}}
	var c Client
	c.buildSightScanlines_4C52E0(vertices)

	want := [][2]int{{2, 2}, {2, 6}, {1, 10}, {0, 14}, {3, 13}, {7, 12}}
	if first, last := c.tiles.sightFirstScanline_9569EC, c.tiles.sightLastScanline_973A20; first != 1 || last != len(want) {
		t.Fatalf("occupied rows %d–%d, want 1–%d", first, last, len(want))
	}
	for i, expected := range want {
		y := i + 1
		count := c.tiles.sightScanlineCrossingCounts_956A00[y]
		if count != len(expected) {
			t.Fatalf("row %d: %d crossings, want %d", y, count, len(expected))
		}
		if got := [2]int(c.tiles.sightScanlineCrossings_957820[y].crossingX[:count]); got != expected {
			t.Fatalf("row %d: crossings %v, want %v", y, got, expected)
		}
	}
}

func TestEmptySightPolygonResetsScanlines_497103(t *testing.T) {
	c := &Client{Client: new(client.Client)}
	c.tiles.sightFirstScanline_9569EC = 1
	c.tiles.sightLastScanline_973A20 = 7
	c.tiles.sightScanlineCrossingCounts_956A00[1] = 2

	c.rasterizeSightMask_497103()

	if first, last := c.tiles.sightFirstScanline_9569EC, c.tiles.sightLastScanline_973A20; first != nox_win_height || last != 0 {
		t.Fatalf("empty polygon row range %d–%d, want %d–0", first, last, nox_win_height)
	}
	if count := c.tiles.sightScanlineCrossingCounts_956A00[1]; count != 0 {
		t.Fatalf("empty polygon left %d crossings in row 1", count)
	}
}

func TestSightMaskDrawsFullyPopulatedScanline_4C5500(t *testing.T) {
	const backgroundPixel uint16 = 0x7fff
	const paletteWord = 0x13574e21
	setWorldPaletteForTest(t, paletteWord, 0, 0)
	size := image.Pt(80, 1)
	pix := noximage.NewImage16(image.Rectangle{Max: size})
	for i := range pix.Pix {
		pix.Pix[i] = backgroundPixel
	}
	render := noxrender.NewRender(slog.Default(), nil)
	render.SetPixBuffer(pix)
	data := new(noxrender.RenderData)
	data.SetClipFlag(1)
	data.SetAlphaEnabled(true)
	data.SetAlpha(31)
	render.SetData(data)
	var previousRenderData *noxrender.RenderData
	if noxClient != nil && noxClient.r != nil {
		previousRenderData = noxClient.r.Data()
	}
	legacy.SetCurrentRenderData_973FA8(data)
	t.Cleanup(func() { legacy.SetCurrentRenderData_973FA8(previousRenderData) })

	if noxflags.HasEngine(noxflags.EngineSoftShadowEdge) {
		noxflags.UnsetEngine(noxflags.EngineSoftShadowEdge)
		t.Cleanup(func() { noxflags.SetEngine(noxflags.EngineSoftShadowEdge) })
	}
	c := &Client{r: NewNoxRender(render)}
	c.tiles.sightFirstScanline_9569EC, c.tiles.sightLastScanline_973A20 = 0, 1
	c.tiles.sightScanlineCrossingCounts_956A00[0] = sightCrossingsPerRow
	crossings := &c.tiles.sightScanlineCrossings_957820[0].crossingX
	for span := 0; span < sightCrossingsPerRow/2; span++ {
		crossings[2*span] = 5 * span
		crossings[2*span+1] = 5*span + 2
	}
	c.drawOutsideSightScanlines_4C5500(&noxrender.Viewport{Screen: pix.Rect, Size: size})

	// The original raster writes an initial low word for an unaligned span.
	wantPixels := [...]uint16{0x4e21, backgroundPixel, 0x4e21, 0x1357, 0x4e21, 0x1357, backgroundPixel, 0x4e21, 0x4e21, 0x1357}
	for x, pixel := range pix.Row(0) {
		want := wantPixels[x%len(wantPixels)]
		if pixel != want {
			t.Fatalf("pixel at X=%d got %#04x, want %#04x", x, pixel, want)
		}
	}
	if data.ClipFlag() != 1 || data.Color2Packed() != paletteWord || !data.IsAlphaEnabled() || data.Alpha() != 31 {
		t.Fatalf("sight mask state = clip %d, color %08x, alpha %t/%d", data.ClipFlag(), data.Color2Packed(), data.IsAlphaEnabled(), data.Alpha())
	}
}
