//go:build !server

package opennox

import (
	"image"
	"log/slog"
	"slices"
	"testing"

	"github.com/opennox/libs/noximage"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

func TestResetLightGridRestoresDrawnColumns(t *testing.T) {
	var c Client
	checkAmbient := func(ambient noxrender.RGB) {
		t.Helper()
		c.tiles.resetLightGrid(ambient)
		for x, column := range &c.tiles.lightGrid_853BC0 {
			for y, color := range column {
				if color != ambient {
					t.Fatalf("light at (%d, %d) = %v, want %v", x, y, color, ambient)
				}
			}
		}
	}
	for _, ambient := range []noxrender.RGB{
		{},
		{R: 42 << 16, G: 60 << 16, B: 75 << 16},
		{R: 255 << 16, G: 255 << 16, B: 255 << 16},
	} {
		checkAmbient(ambient)
		for _, pos := range []image.Point{{}, {X: 7, Y: 9}, {X: lightGridW - 1, Y: lightGridH - 1}} {
			flip := ambient.R == 255<<16
			c.accumulateLightCell_4695E0(pos.X, pos.Y, noxrender.RGB{R: 255}, 0x10000, flip)
			if c.tiles.lightGrid_853BC0[pos.X][pos.Y] == ambient {
				t.Fatalf("fixture did not change light at %v", pos)
			}
		}
		checkAmbient(ambient)
	}
	c.accumulateLightCell_4695E0(5, 5, noxrender.RGB{G: 255}, 0x10000, true)
	checkAmbient(noxrender.RGB{})
}

func TestFloorRGB555ShadingMatchesLegacyChannels(t *testing.T) {
	for _, light := range [][3]uint32{
		{0, 0, 0},
		{0xff00, 0xff00, 0xff00},
		{0x6b9f, 0x4ac4, 0x854b},
		{0xffff0001, 0xffffffff, 0x7fffffff},
	} {
		red, green, blue := light[0], light[1], light[2]
		for color := range 1 << 16 {
			pixel := uint16(color)
			r := uint16(red*uint32(pixel>>7&0xf8)>>16) & 0xf8
			g := uint16(green*uint32(pixel>>2&0xf8)>>16) & 0xf8
			b := uint16(blue*uint32(pixel&0x1f)>>13) & 0xf8
			want := r<<7 | g<<2 | b>>3
			if got := noxrender.ShadeRGB555(pixel, red, green, blue); got != want {
				t.Fatalf("lighting %x on pixel %04x produced %04x, want %04x", light, pixel, got, want)
			}
		}
	}
}

func TestFloorLightRampFollowsCurrentEndpoints(t *testing.T) {
	var c Client
	for i := range c.tiles.floorLightChannelSteps_8529A0 {
		c.tiles.floorLightChannelSteps_8529A0[i] = (i - 255) * 11
	}
	const col, row = 6, 8
	ambient := noxrender.RGB{R: 40 << 16, G: 80 << 16, B: 120 << 16}
	c.tiles.resetLightGrid(ambient)
	checkRamp := func(y int) {
		t.Helper()
		top, bottom := c.tiles.lightGrid_853BC0[col][y], c.tiles.lightGrid_853BC0[col][y+1]
		c.updateFloorLightRamp_4814F0(image.Pt(col, y))
		got := &c.tiles.floorLightRamps_84EB20[col]
		if got.row != y {
			t.Fatalf("ramp is tagged with row %d, want %d", got.row, y)
		}
		wantChannel := func(a, b, i int) int {
			return (a >> 8) + i*(((b>>8)-(a>>8))>>8)*11
		}
		for i, sample := range got.colors {
			want := noxrender.RGB{
				R: wantChannel(top.R, bottom.R, i),
				G: wantChannel(top.G, bottom.G, i),
				B: wantChannel(top.B, bottom.B, i),
			}
			if sample != want {
				t.Fatalf("light in row %d at pixel %d = %v, want %v", y, i, sample, want)
			}
		}
	}
	checkRamp(row)
	checkRamp(row + 1)
	c.accumulateLightCell_4695E0(col, row+1, noxrender.RGB{R: 128, B: 48}, 0x10000, false)
	checkRamp(row + 1)
	checkRamp(row)
	c.tiles.resetLightGrid(ambient)
	checkRamp(row)
	c.tiles.resetLightGrid(noxrender.RGB{R: 5 << 16, B: 90 << 16})
	checkRamp(row)
}

func TestSolidFloorScanlineAcrossBufferWrap(t *testing.T) {
	worldX, worldY := legacy.FloorBufferWorldX_973CB8(), legacy.FloorBufferWorldY_973CBC()
	wrapX, wrapY := legacy.FloorBufferWrapX_973CC8(), legacy.FloorBufferWrapY_973CCC()
	oldPixels := noxPixBuffer.img
	t.Cleanup(func() {
		legacy.SetFloorBufferWorldX_973CB8(worldX)
		legacy.SetFloorBufferWorldY_973CBC(worldY)
		legacy.SetFloorBufferWrapX_973CC8(wrapX)
		legacy.SetFloorBufferWrapY_973CCC(wrapY)
		noxPixBuffer.img = oldPixels
	})
	legacy.SetFloorBufferWorldX_973CB8(0)
	legacy.SetFloorBufferWorldY_973CBC(0)
	legacy.SetFloorBufferWrapX_973CC8(5)
	legacy.SetFloorBufferWrapY_973CCC(0)

	const untouched uint16 = 0xdead
	canvas := noximage.NewImage16(image.Rect(0, 0, 8, 3))
	noxPixBuffer.img = noximage.NewImage16(canvas.Bounds())
	renderer := noxrender.NewRender(slog.Default(), nil)
	renderer.SetPixBuffer(canvas)
	c := &Client{r: NewNoxRender(renderer)}
	c.tiles.floorBufferByteStride_973CA8 = 16
	c.tiles.floorPixels = []uint16{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	c.tiles.sightFirstScanline_9569EC, c.tiles.sightLastScanline_973A20 = 1, 2
	c.tiles.sightScanlineCrossingCounts_956A00[1] = 2
	c.tiles.sightScanlineCrossings_957820[1].crossingX = [sightCrossingsPerRow]int{1, 6}

	want := []uint16{untouched, 15, 16, 1, 2, 3, untouched, untouched}
	for _, worldOrigin := range []image.Point{{}, image.Pt(-0x80000000, 1<<28)} {
		for i := range canvas.Pix {
			canvas.Pix[i] = untouched
		}
		c.drawSolidFloor_4821A6(worldOrigin)
		if got := canvas.Row(1); !slices.Equal(got, want) {
			t.Fatalf("wrapped floor row at %v = %04x, want %04x", worldOrigin, got, want)
		}
		for _, row := range []int{0, 2} {
			for _, pixel := range canvas.Row(row) {
				if pixel != untouched {
					t.Fatalf("changed pixel outside the visible floor at row %d", row)
				}
			}
		}
	}
	for _, pixel := range noxPixBuffer.img.Pix {
		if pixel != 0 {
			t.Fatal("solid floor changed the inactive frame buffer")
		}
	}

	c.tiles.sightScanlineCrossings_957820[1].crossingX[1] = 1
	before := slices.Clone(canvas.Pix)
	c.drawSolidFloor_4821A6(image.Pt(-100, 0))
	if !slices.Equal(canvas.Pix, before) {
		t.Fatal("zero-width floor span changed the frame buffer")
	}
}

func TestTexturedFloorLowResolutionRepeatsVisibleSpans482305(t *testing.T) {
	worldX, worldY := legacy.FloorBufferWorldX_973CB8(), legacy.FloorBufferWorldY_973CBC()
	wrapX, wrapY := legacy.FloorBufferWrapX_973CC8(), legacy.FloorBufferWrapY_973CCC()
	highRes := legacy.Get_nox_client_highResFloors_154952()
	addedFlags := noxflags.EngineNoSoftLights &^ noxflags.GetEngine()
	noxflags.SetEngine(addedFlags)
	t.Cleanup(func() {
		legacy.SetFloorBufferWorldX_973CB8(worldX)
		legacy.SetFloorBufferWorldY_973CBC(worldY)
		legacy.SetFloorBufferWrapX_973CC8(wrapX)
		legacy.SetFloorBufferWrapY_973CCC(wrapY)
		legacy.Set_nox_client_highResFloors_154952(highRes)
		noxflags.UnsetEngine(addedFlags)
	})
	legacy.SetFloorBufferWorldX_973CB8(0)
	legacy.SetFloorBufferWorldY_973CBC(0)
	legacy.SetFloorBufferWrapX_973CC8(0)
	legacy.SetFloorBufferWrapY_973CCC(0)

	const untouched uint16 = 0xdead
	canvas := noximage.NewImage16(image.Rect(0, 0, 6, 2))
	render := noxrender.NewRender(slog.Default(), nil)
	render.SetPixBuffer(canvas)
	c := &Client{r: NewNoxRender(render)}
	c.tiles.floorBufferPixelWidth_973CA4 = 6
	c.tiles.floorBufferPixelHeight_973CAC = 2
	c.tiles.floorBufferByteStride_973CA8 = 12
	c.tiles.floorPixels = []uint16{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	c.tiles.sightLastScanline_973A20 = 2
	for row := 0; row < 2; row++ {
		c.tiles.sightScanlineCrossingCounts_956A00[row] = 4
		c.tiles.sightScanlineCrossings_957820[row].crossingX = [sightCrossingsPerRow]int{1, 3, 4, 5}
	}

	firstRow := []uint16{untouched, 2, 3, untouched, 5, untouched}
	for _, tc := range []struct {
		highRes int
		want    []uint16
	}{
		{0, firstRow},
		{1, []uint16{untouched, 8, 9, untouched, 11, untouched}},
	} {
		for i := range canvas.Pix {
			canvas.Pix[i] = untouched
		}
		legacy.Set_nox_client_highResFloors_154952(tc.highRes)
		c.drawTexturedFloor_482305(image.Point{})
		if got := canvas.Row(0); !slices.Equal(got, firstRow) {
			t.Fatalf("high-res %d: first row %04x, want %04x", tc.highRes, got, firstRow)
		}
		if got := canvas.Row(1); !slices.Equal(got, tc.want) {
			t.Fatalf("high-res %d: second row %04x, want %04x", tc.highRes, got, tc.want)
		}
	}
	for i := range canvas.Pix {
		canvas.Pix[i] = untouched
	}
	legacy.SetFloorBufferWorldX_973CB8(0x7fffffff)
	c.drawTexturedFloor_482305(image.Pt(-0x80000000, 0))
	want := []uint16{untouched, 3, 4, untouched, 6, untouched}
	if got := canvas.Row(0); !slices.Equal(got, want) {
		t.Fatalf("wrapped camera origin: first row %04x, want %04x", got, want)
	}
}

func TestLitFloorSpanAcrossBufferWrap(t *testing.T) {
	engine := noxflags.GetEngine()
	x, y := legacy.FloorBufferWorldX_973CB8(), legacy.FloorBufferWorldY_973CBC()
	dx, dy := legacy.FloorBufferWrapX_973CC8(), legacy.FloorBufferWrapY_973CCC()
	t.Cleanup(func() {
		noxflags.ResetEngine()
		noxflags.SetEngine(engine)
		legacy.SetFloorBufferWorldX_973CB8(x)
		legacy.SetFloorBufferWorldY_973CBC(y)
		legacy.SetFloorBufferWrapX_973CC8(dx)
		legacy.SetFloorBufferWrapY_973CCC(dy)
	})
	noxflags.UnsetEngine(noxflags.EngineNoSoftLights)
	legacy.SetFloorBufferWorldY_973CBC(0)
	legacy.SetFloorBufferWrapX_973CC8(0)
	legacy.SetFloorBufferWrapY_973CCC(0)

	var c Client
	c.tiles.floorPixels = []uint16{0x7c00, 0x03e0, 0x001f, 0x7fff, 0x4210, 0x5294, 0x1ce7}
	const row = 3
	for i, light := range []noxrender.RGB{{R: 64, G: 192, B: 104}, {R: 160, G: 48, B: 228}, {R: 100, G: 216, B: 60}} {
		c.tiles.floorLightRamps_84EB20[i].colors[row] = noxrender.RGB{R: light.R << 8, G: light.G << 8, B: light.B << 8}
	}
	for i := range c.tiles.floorLightChannelSteps_8529A0 {
		c.tiles.floorLightChannelSteps_8529A0[i] = (i - 255) * 11
	}

	for _, tc := range []struct {
		name   string
		offset int
		pixels []uint16
	}{
		{"wrap within a light cell", 6, []uint16{0x1025, 0x4800, 0x00c0, 0x001b, 0x4cda, 0x246d, 0x2cb0, 0x1045, 0x4400, 0x0160, 0x0015}},
		{"span ends at buffer end", 4, []uint16{0x248d, 0x2c90, 0x1026}},
		{"span stays contiguous", 0, []uint16{0x4400, 0x00e0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const firstX, sentinel = 20, 0xdead
			legacy.SetFloorBufferWorldX_973CB8(firstX - tc.offset)
			out := make([]uint16, len(tc.pixels)+2)
			out[0], out[len(out)-1] = sentinel, sentinel
			span := out[1 : len(out)-1]
			c.drawTexturedFloorSpan_480950(image.Pt(firstX, 0), 0, row, ^uint32(0), span)
			if !slices.Equal(span, tc.pixels) {
				t.Fatalf("lit pixels %04x, want %04x", span, tc.pixels)
			}
			if out[0] != sentinel || out[len(out)-1] != sentinel {
				t.Fatal("drawing changed a pixel outside the destination span")
			}
		})
	}

	t.Run("uniform light across a buffer wrap", func(t *testing.T) {
		const firstX, offset = 20, 6
		legacy.SetFloorBufferWorldX_973CB8(firstX - offset)
		light := noxrender.RGB{R: 160 << 8, G: 208 << 8, B: 96 << 8}
		for i := range 3 {
			c.tiles.floorLightRamps_84EB20[i].colors[row] = light
		}
		out := make([]uint16, 11)
		c.drawTexturedFloorSpan_480950(image.Pt(firstX, 0), 0, row, ^uint32(0), out)
		for i, got := range out {
			pixel := c.tiles.floorPixels[(i+offset)%len(c.tiles.floorPixels)]
			want := noxrender.ShadeRGB555(pixel, uint32(light.R), uint32(light.G), uint32(light.B))
			if got != want {
				t.Fatalf("pixel %d = %04x, want %04x", i, got, want)
			}
		}
	})
}

func TestFloorLightPixelsMatchGAMEEXERenderModes(t *testing.T) {
	engine := noxflags.GetEngine()
	disableMMX := memmap.PtrUint32(0x5D4594, disableMMXOffset_699164)
	savedMMX := *disableMMX
	floorRowTables := memmap.Slice(0x973CE0, 0)
	savedFloorRowTables := slices.Clone(floorRowTables)
	x, y := legacy.FloorBufferWorldX_973CB8(), legacy.FloorBufferWorldY_973CBC()
	dx, dy := legacy.FloorBufferWrapX_973CC8(), legacy.FloorBufferWrapY_973CCC()
	t.Cleanup(func() {
		noxflags.ResetEngine()
		noxflags.SetEngine(engine)
		*disableMMX = savedMMX
		copy(floorRowTables, savedFloorRowTables)
		legacy.SetFloorBufferWorldX_973CB8(x)
		legacy.SetFloorBufferWorldY_973CBC(y)
		legacy.SetFloorBufferWrapX_973CC8(dx)
		legacy.SetFloorBufferWrapY_973CCC(dy)
	})
	noxflags.UnsetEngine(noxflags.EngineNoSoftLights)

	var c Client
	c.tiles.floorLightChannelSteps_8529A0[254] = -1
	c.initFloorRasterTables_485F80()
	if got := c.tiles.floorLightChannelSteps_8529A0[254]; got != 0 {
		t.Fatalf("floor light step at original address 0x852D98 = %d, want 0", got)
	}
	// RGB grid at (1135, 866) in the original arena lighting fixture.
	pos := image.Pt(1135, 866)
	c.tiles.lightGridOriginX_85B7C8, c.tiles.lightGridOriginY_85B7CC = 725, 633
	for i, light := range [...]struct{ top, bottom noxrender.RGB }{
		{noxrender.RGB{R: 12481792, G: 16224256, B: 14045440}, noxrender.RGB{R: 14515200, G: 15802112, B: 11820800}},
		{noxrender.RGB{R: 15175936, G: 15222784, B: 14108160}, noxrender.RGB{R: 14352896, G: 14352896, B: 14352896}},
		{noxrender.RGB{R: 13033472, G: 13828352, B: 10471936}, noxrender.RGB{R: 11972608, G: 11972608, B: 11972608}},
	} {
		col := 17 + i
		c.tiles.lightGrid_853BC0[col][10] = light.top
		c.tiles.lightGrid_853BC0[col][11] = light.bottom
		c.updateFloorLightRamp_4814F0(image.Pt(col, 10))
	}
	for i := range 16 {
		c.tiles.floorPixels = append(c.tiles.floorPixels, uint16((i&31)<<10|((3*i+8)&31)<<5|(17*i+9)&31))
	}
	c.tiles.floorBufferPixelWidth_973CA4 = len(c.tiles.floorPixels)
	c.tiles.floorBufferPixelHeight_973CAC = 1
	c.tiles.floorBufferByteStride_973CA8 = 2 * c.tiles.floorBufferPixelWidth_973CA4
	legacy.SetFloorBufferWorldX_973CB8(pos.X)
	legacy.SetFloorBufferWorldY_973CBC(pos.Y)
	legacy.SetFloorBufferWrapX_973CC8(0)
	legacy.SetFloorBufferWrapY_973CCC(0)

	for _, tc := range []struct {
		name       string
		disableMMX uint32
		pixels     [16]uint16
	}{
		{"00480950", 0, [16]uint16{0xe7, 0x155, 0x589, 0x9f7, 0xe2a, 0x1298, 0x16ec, 0x1b20, 0x1c0d, 0x1c41, 0x20ae, 0x24e3, 0x2950, 0x2984, 0x2df1, 0x3225}},
		{"00480BE0", 1, [16]uint16{0xe7, 0x155, 0x589, 0x9f7, 0xe4a, 0x1299, 0x16ec, 0x1b20, 0x1c0d, 0x1c41, 0x20ae, 0x24e3, 0x2950, 0x2d84, 0x2df1, 0x3245}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			*disableMMX = tc.disableMMX
			mask := floorLightCoefficientMask_430D40()
			var got [16]uint16
			c.drawTexturedFloorSpan_480950(pos, 17, 3, mask, got[:])
			if got != tc.pixels {
				t.Fatalf("pixels %04x, want %04x", got, tc.pixels)
			}
			t.Run("empty span leaves destination untouched", func(t *testing.T) {
				var uninitialized Client
				pixel := []uint16{0xdead}
				uninitialized.drawTexturedFloorSpan_480950(pos, 17, 3, mask, pixel[:0])
				if pixel[0] != 0xdead {
					t.Fatalf("pixel = %04x, want dead", pixel[0])
				}
			})
			t.Run("span starts at the right edge", func(t *testing.T) {
				legacy.SetFloorBufferWorldX_973CB8(pos.X - c.tiles.floorBufferPixelWidth_973CA4)
				t.Cleanup(func() { legacy.SetFloorBufferWorldX_973CB8(pos.X) })
				var untouched [16]uint16
				for i := range untouched {
					untouched[i] = 0xdead
				}
				got := untouched
				c.drawTexturedFloorSpan_480950(pos, 17, 3, mask, got[:])
				want := tc.pixels
				if tc.disableMMX == 0 {
					want = untouched
				}
				if got != want {
					t.Fatalf("pixels %04x, want %04x", got, want)
				}
			})
		})
	}
}
