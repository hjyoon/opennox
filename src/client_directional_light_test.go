//go:build !server

package opennox

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"image"
	"testing"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/prand"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func TestFireplaceLightGridMatchesGAMEEXE(t *testing.T) {
	setLegacyValue := func(base, offset uintptr, value int32) {
		slot := memmap.PtrInt32(base, offset)
		before := *slot
		*slot = value
		t.Cleanup(func() { *slot = before })
	}
	setLegacyValue(0x587000, coneLightMaxIntensityOffset_5A9BE4, 0x1f0000)
	setLegacyValue(0x587000, coneLightDistanceScaleOffset_5A9BE8, 961)
	setLegacyValue(0x587000, radialLightMaxIntensityOffset_5A9BF0, 0x1f0000)
	setLegacyValue(0x587000, radialLightDistanceScaleOffset_5A9BF4, 961)
	// These entries from the original sine table cover the axes and cone edges.
	for i, sine := range [...]int32{0, 2896, 4095, 2896, 0, -2896, -4095, -2896} {
		setLegacyValue(0x85B3FC, lightSineTableOffset_85E3E0+uintptr(i)*512*4, sine)
	}

	ambient := noxrender.RGB{R: 32 << 16, G: 48 << 16, B: 64 << 16}
	// GAME.EXE 00469140 rendered each stock fireplace with flicker held at zero or its maximum.
	for _, tc := range []struct {
		name      string
		direction int32
		flicker   bool
		wantCells int
		wantGrid  string
	}{
		{"Fireplace1", 225, false, 45, "e93a4247cd379c704aeb374b19808160066ef6f1379fdf6e067eac394c1a17b6"},
		{"Fireplace2", 315, false, 48, "de9581aca09594c7e77ee486bd0ffd5e137a5266398ed2a83457d55a43bd44f3"},
		{"Fireplace3", 135, false, 46, "43e788737247c495a1d515eb5970dac2ac7918a077c3ed791dc4d4ded5dbba0f"},
		{"Fireplace4", 45, false, 52, "de8ad2b3d67db88bb70a9a15a6ee4b9ce8ec6e31dad27f23b9cdb04b4ab87efe"},
		{"FreestandingFireplace", -1, false, 185, "bc1a4edc9ceaf33929b6f2735cd0c111de5aba4410b96b9c7c482b9b5da19580"},
		{"Fireplace1-flicker", 225, true, 69, "bc41a9aa5e86ba0f2a54608d8c13a62e014f8c197ca82061bae21082173d1534"},
		{"Fireplace2-flicker", 315, true, 70, "81a3c783afa592b7fbd805f708472ce2ea344d9c200d3ac0df553cd3f5133415"},
		{"Fireplace3-flicker", 135, true, 73, "49676bdbd770bc469a2368711f1f5da4ad4ad4829e20308b8354a0a07f4405eb"},
		{"Fireplace4-flicker", 45, true, 76, "0a4d5b13f1b5149121670c41972adab857d9841001fdaf4483695d88181cacda"},
		{"FreestandingFireplace-flicker", -1, true, 293, "2c90fd8f1830b320f5d1453e35274613771796db64a492206e66656b81edba71"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, view := range []struct {
				name   string
				offset image.Point
			}{
				{"stock", image.Point{}},
				{"widescreen", image.Pt(64, 32)},
			} {
				t.Run(view.name, func(t *testing.T) {
					var cl Client
					cl.tiles.resetLightGrid(ambient)
					dr := &client.Drawable{
						WorldPosition:      image.Pt(276, 345).Add(view.offset.Mul(common.GridStep)),
						ObjClass:           object.ClassLight,
						ObjFlags:           object.FlagActive | object.FlagEnabled,
						LightDirectionMode: 0xFFFF,
					}
					dr.SetLightColor(255, 125, 10)
					dr.SetLightIntensity(100)
					if tc.direction >= 0 {
						dr.SetLightDirection(tc.direction)
						dr.SetLightPenumbra(45)
					}
					if tc.flicker {
						dr.ObjFlags |= object.FlagFlicker
						cl.srv = &Server{Server: &server.Server{}}
						cl.srv.Rand.Other = prand.New(24) // First draw adds the maximum 15.
					}
					cl.addDrawableLight_469140(dr)

					cells := 0
					const stockColumns, stockRows = 57, 45
					grid := make([]byte, 0, stockColumns*stockRows*12)
					for _, column := range cl.tiles.lightGrid_853BC0[view.offset.X : view.offset.X+stockColumns] {
						for _, rgb := range column[view.offset.Y : view.offset.Y+stockRows] {
							if rgb != ambient {
								cells++
							}
							grid = binary.LittleEndian.AppendUint32(grid, uint32(rgb.R))
							grid = binary.LittleEndian.AppendUint32(grid, uint32(rgb.G))
							grid = binary.LittleEndian.AppendUint32(grid, uint32(rgb.B))
						}
					}
					if got := fmt.Sprintf("%x", sha256.Sum256(grid)); got != tc.wantGrid || cells != tc.wantCells {
						t.Errorf("lighting grid = %s (%d lit cells), want %s (%d lit cells)", got, cells, tc.wantGrid, tc.wantCells)
					}
				})
			}
		})
	}
}

func TestDrawableLightGridUsesSignedMapFields(t *testing.T) {
	for offset, value := range map[uintptr]int32{
		radialLightMaxIntensityOffset_5A9BF0:  0x1f0000,
		radialLightDistanceScaleOffset_5A9BF4: 961,
	} {
		slot := memmap.PtrInt32(0x587000, offset)
		previous := *slot
		*slot = value
		t.Cleanup(func() { *slot = previous })
	}

	ambient := noxrender.RGB{R: 43 << 16, G: 66 << 16, B: 103 << 16}
	// GAME.EXE 00469140 skips a negative radius or fixed-point intensity in the map record.
	for _, tc := range []struct {
		name      string
		radius    uint32
		intensity uint32
		subtract  uint32
		centerRed int
		nearRed   int // Fixed-point grid value.
	}{
		{"positive", 85, 0x001e0000, 0, 255, 0xb7d200},
		{"subtract", 85, 0x001e0000, 1, 0, 0},
		{"negative radius", 0x80000000, 0x001e0000, 0, 43, 43 << 16},
		{"negative intensity", 85, 0xffe20000, 0, 43, 43 << 16},
		{"radius square wraps", 0x10000, 0x001e0000, 0, 255, 43 << 16},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var cl Client
			cl.tiles.resetLightGrid(ambient)
			dr := &client.Drawable{
				WorldPosition:         image.Pt(12*common.GridStep, 15*common.GridStep),
				ObjClass:              object.ClassLight,
				ObjFlags:              object.FlagActive | object.FlagEnabled,
				LightRadius:           tc.radius,
				LightIntensityFixed16: tc.intensity,
				LightDirectionMode:    client.DrawableLightRadialMode,
				SubtractLight:         tc.subtract,
			}
			dr.SetLightColor(255, 0, 0)
			cl.addDrawableLight_469140(dr)

			want := ambient
			want.R = tc.centerRed << 16
			if got := cl.tiles.lightGrid_853BC0[12][15]; got != want {
				t.Fatalf("light center = %+v, want %+v", got, want)
			}
			want.R = tc.nearRed
			if got := cl.tiles.lightGrid_853BC0[13][15]; got != want {
				t.Fatalf("light next to center = %+v, want %+v", got, want)
			}
		})
	}
}

func TestDrawableFlickerUsesOriginalRadiusAndRandomOrder_469140(t *testing.T) {
	for offset, value := range map[uintptr]int32{
		radialLightMaxIntensityOffset_5A9BF0:  0x1f0000,
		radialLightDistanceScaleOffset_5A9BF4: 961,
	} {
		slot := memmap.PtrInt32(0x587000, offset)
		previous := *slot
		*slot = value
		t.Cleanup(func() { *slot = previous })
	}
	ambient := noxrender.RGB{R: 3 << 16, G: 11 << 16, B: 25 << 16}
	for _, tc := range []struct {
		name              string
		intensity         int32
		wantIndex         int
		wantFirstInnerRed int
	}{
		// At table index 4095, GAME.EXE adds 221 and clips the radius
		// at 3228. Rounding the argument to nearest would reach 3229.
		{"radius spill", 58860559, 0, 15662848},
		{"negative with nonzero divisor", -0x40001, 0, ambient.R},
		{"negative with zero divisor", -0x40000, 4095, ambient.R},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rng := prand.New(4095)
			var cl Client
			cl.srv = &Server{Server: new(server.Server)}
			cl.srv.Rand.Other = rng
			cl.tiles.resetLightGrid(ambient)
			drawable := &client.Drawable{
				WorldPosition:         image.Pt(3229, 0),
				ObjClass:              object.ClassLight,
				ObjFlags:              object.FlagActive | object.FlagEnabled | object.FlagFlicker,
				LightRadius:           20,
				LightIntensityFixed16: uint32(tc.intensity),
				LightDirectionMode:    client.DrawableLightRadialMode,
			}
			drawable.SetLightColor(255, 0, 0)
			cl.addDrawableLight_469140(drawable)

			if got := rng.Index(); got != tc.wantIndex {
				t.Errorf("Other index = %d, want %d", got, tc.wantIndex)
			}
			if got := cl.tiles.lightGrid_853BC0[0][0]; got != ambient {
				t.Errorf("outer cell = %+v, want %+v", got, ambient)
			}
			wantInner := ambient
			wantInner.R = tc.wantFirstInnerRed
			if got := cl.tiles.lightGrid_853BC0[1][0]; got != wantInner {
				t.Errorf("first inner cell = %+v, want %+v", got, wantInner)
			}
		})
	}
}

func TestLightCellClampsAfterOriginalDWORDWrap_469650(t *testing.T) {
	var c Client
	ambient := noxrender.RGB{R: 32 << 16, G: 48 << 16, B: 64 << 16}
	c.tiles.resetLightGrid(ambient)
	// The map light block stores full signed channels. GAME.EXE shifts and
	// adds in 32 bits before clamping each channel to the light grid range.
	color := noxrender.RGB{R: 0x7FFFFFFF, G: -0x80000000, B: 0x800000}
	c.accumulateLightCell_4695E0(0, 0, color, 0x10000, false)
	want := noxrender.RGB{R: 0x1FFF00, G: 0x300000, B: 0}
	if got := c.tiles.lightGrid_853BC0[0][0]; got != want {
		t.Errorf("mixed light = %+v, want %+v", got, want)
	}
}
