package opennox

import (
	"image"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
)

func TestLitFloorSpanAcrossBufferWrap(t *testing.T) {
	engine := noxflags.GetEngine()
	x, y := legacy.Get_dword_5d4594_3798820(), legacy.Get_dword_5d4594_3798824()
	dx, dy := legacy.Get_dword_5d4594_3798836(), legacy.Get_dword_5d4594_3798840()
	t.Cleanup(func() {
		noxflags.ResetEngine()
		noxflags.SetEngine(engine)
		legacy.Set_dword_5d4594_3798820(x)
		legacy.Set_dword_5d4594_3798824(y)
		legacy.Set_dword_5d4594_3798836(dx)
		legacy.Set_dword_5d4594_3798840(dy)
	})
	noxflags.UnsetEngine(noxflags.EngineNoSoftLights)
	legacy.Set_dword_5d4594_3798824(0)
	legacy.Set_dword_5d4594_3798836(0)
	legacy.Set_dword_5d4594_3798840(0)

	var c Client
	c.tiles.noxTileBuf = []uint16{0x7c00, 0x03e0, 0x001f, 0x7fff, 0x4210, 0x5294, 0x1ce7}
	const row = 3
	for i, light := range []noxrender.RGB{{R: 64, G: 192, B: 104}, {R: 160, G: 48, B: 228}, {R: 100, G: 216, B: 60}} {
		c.tiles.nox_arr_84EB20[i].Cl[row] = noxrender.RGB{R: light.R << 8, G: light.G << 8, B: light.B << 8}
	}
	for i := range c.tiles.nox_light_8529A0 {
		c.tiles.nox_light_8529A0[i] = (i - 255) * 11
	}

	for _, tc := range []struct {
		name   string
		offset int
		cell   int
		pixels []uint16
	}{
		{"wrap within a light cell", 6, 1, []uint16{0x1025, 0x4800, 0x00c0, 0x001b, 0x4cda, 0x246d, 0x2cb0, 0x1045, 0x4400, 0x0160, 0x0015}},
		{"span ends at buffer end", 4, 0, []uint16{0x248d, 0x2c90, 0x1026}},
		{"span stays contiguous", 0, 0, []uint16{0x4400, 0x00e0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const firstX, sentinel = 20, 0xdead
			legacy.Set_dword_5d4594_3798820(firstX - tc.offset)
			out := make([]uint16, len(tc.pixels)+2)
			out[0], out[len(out)-1] = sentinel, sentinel
			cell := c.noxTileDrawTextured(image.Pt(firstX, 0), 0, row, len(tc.pixels), out[1:])
			if cell != tc.cell || !slices.Equal(out[1:len(out)-1], tc.pixels) {
				t.Fatalf("lit pixels %04x in cell %d, want %04x in cell %d", out[1:len(out)-1], cell, tc.pixels, tc.cell)
			}
			if out[0] != sentinel || out[len(out)-1] != sentinel {
				t.Fatal("drawing changed a pixel outside the destination span")
			}
		})
	}
}
