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
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func assertStockLightGrid(t *testing.T, cl *Client, offset image.Point, ambient noxrender.RGB, wantCells int, wantGrid string) {
	t.Helper()
	cells := 0
	grid := make([]byte, 0, originalLightGridColumns*originalLightGridRows*12)
	for _, column := range cl.tiles.lightGrid_853BC0[offset.X : offset.X+originalLightGridColumns] {
		for _, rgb := range column[offset.Y : offset.Y+originalLightGridRows] {
			if rgb != ambient {
				cells++
			}
			grid = binary.LittleEndian.AppendUint32(grid, uint32(rgb.R))
			grid = binary.LittleEndian.AppendUint32(grid, uint32(rgb.G))
			grid = binary.LittleEndian.AppendUint32(grid, uint32(rgb.B))
		}
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(grid)); got != wantGrid || cells != wantCells {
		t.Errorf("lighting grid = %s (%d changed cells), want %s (%d changed cells)", got, cells, wantGrid, wantCells)
	}
}

func TestFireplaceLightGridMatchesGAMEEXE(t *testing.T) {
	legacy.Nox_xxx_initSinCosTables_414C90()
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
					assertStockLightGrid(t, &cl, view.offset, ambient, tc.wantCells, tc.wantGrid)
				})
			}
		})
	}
}

func TestLightGridUsesOriginalDWORDCoordinatesAndFalloff(t *testing.T) {
	legacy.Nox_xxx_initSinCosTables_414C90()
	ambient := noxrender.RGB{R: 43 << 16, G: 66 << 16, B: 103 << 16}
	// Captured from GAME.EXE 00469140 with the complete 57 by 45 RGB grid.
	for _, tc := range []struct {
		name      string
		mode      uint32
		radius    uint32
		intensity uint32
		subtract  uint32
		wantCells int
		wantGrid  string
	}{
		{"weak radial", client.DrawableLightRadialMode, 230, 0x18000, 0, 121, "32df9b24f3190823c5fa04a012a62b52f35d4d165fc10c4403eea62eae047626"},
		{"weak radial subtract", client.DrawableLightRadialMode, 230, 0x18000, 1, 121, "fee065980cb1bb19faeb15749e61f91bb24635c9309f578477446b6251f3a8bc"},
		{"weak cone", client.DrawableLightConeMode, 230, 0x18000, 0, 24, "7bd065a86dd3887eb564b853c6896a0f5e9a78039f39f96f83b7e8442f18a954"},
		{"cone radius wrap", client.DrawableLightConeMode, 0x10073, 0x280000, 0, 21, "18d506b2d917b432ed2393f5054c3133b5bfe241d2d2b45ca09386c748b63e2c"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var cl Client
			cl.tiles.resetLightGrid(ambient)
			dr := &client.Drawable{
				WorldPosition:         image.Pt(276, 345),
				ObjClass:              object.ClassLight,
				ObjFlags:              object.FlagActive | object.FlagEnabled,
				LightRadius:           tc.radius,
				LightIntensityFixed16: tc.intensity,
				LightDirectionMode:    tc.mode,
				LightDir:              0x2000,
				LightPenumbra:         0x2000,
				SubtractLight:         tc.subtract,
			}
			dr.SetLightColor(205, 71, 153)
			cl.addDrawableLight_469140(dr)
			assertStockLightGrid(t, &cl, image.Point{}, ambient, tc.wantCells, tc.wantGrid)
		})
	}
}

func TestVisibleLightGridUsesWrappedViewportCoordinates_468F80(t *testing.T) {
	viewport := &noxrender.Viewport{
		World: image.Rectangle{Min: image.Pt(2147483641, 0)},
		Size:  image.Pt(640, 480),
	}
	wantBounds := image.Rectangle{
		Min: image.Pt(2147483541, -100),
		Max: image.Pt(-2147482915, 580),
	}
	if got := visibleLightSearchBounds_4690FB(viewport); got != wantBounds {
		t.Errorf("light search bounds = %v, want %v", got, wantBounds)
	}
	if got := alignLightGridAxis_468F91(int32(viewport.World.Min.X)); got != 2147483597 {
		t.Errorf("light grid origin X = %d, want 2147483597", got)
	}
}

func TestRadialLightUsesWrappedRendererBounds_46922C(t *testing.T) {
	ambient := noxrender.RGB{R: 43 << 16, G: 66 << 16, B: 103 << 16}
	for _, tc := range []struct {
		name     string
		originX  int
		position image.Point
		radius   uint32
		cells    int
		grid     string
	}{
		{"source position wraps", 2147483630, image.Pt(-2147483620, 46), 85, 9, "b0671c9de3c72b920974f38381167dc994c2e4622a6676c91b01e833c4ff3f86"},
		{"upper radius bound divides unsigned", 0, image.Pt(46, 46), 0x7fffffff, 1, "0457bb1a703df6b5ff4fad943e53ad23d2ed9aabb49e2f376af82963cc9bbb0e"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var c Client
			c.tiles.lightGridOriginX_85B7C8 = tc.originX
			c.tiles.resetLightGrid(ambient)
			drawable := &client.Drawable{
				WorldPosition:         tc.position,
				ObjClass:              object.ClassLight,
				ObjFlags:              object.FlagActive | object.FlagEnabled,
				LightRadius:           tc.radius,
				LightIntensityFixed16: 20 << 16,
				LightDirectionMode:    client.DrawableLightRadialMode,
			}
			drawable.SetLightColor(205, 71, 153)
			c.addDrawableLight_469140(drawable)
			assertStockLightGrid(t, &c, image.Point{}, ambient, tc.cells, tc.grid)
		})
	}
}

func TestDrawableLightGridUsesSignedMapFields(t *testing.T) {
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

func TestDrawableLightReadsCurrentMinimum_4691FA(t *testing.T) {
	minimum := memmap.PtrFloat32(0x587000, minimumDrawableLightIntensityOffset_5ACD58)
	previous := *minimum
	t.Cleanup(func() { *minimum = previous })
	for _, tc := range []struct {
		name      string
		minimum   float32
		intensity uint32
		lit       bool
	}{
		{"exact minimum", 2.5, 0x28000, false},
		{"one unit above minimum", 2.5, 0x28001, true},
		{"fractional minimum truncates", 1.0000238418579102, 0x10002, true},
		{"larger minimum rejects an earlier light", 31.25, 0x28001, false},
		{"unrepresentable minimum retains the one-unit floor", 32768, 0x10000, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			*minimum = tc.minimum
			var cl Client
			drawable := &client.Drawable{
				WorldPosition:         image.Pt(12*common.GridStep, 15*common.GridStep),
				ObjClass:              object.ClassLight,
				ObjFlags:              object.FlagActive | object.FlagEnabled,
				LightRadius:           65,
				LightIntensityFixed16: tc.intensity,
				LightDirectionMode:    client.DrawableLightRadialMode,
			}
			drawable.SetLightColor(255, 0, 0)
			cl.addDrawableLight_469140(drawable)
			if lit := cl.tiles.lightGrid_853BC0[12][15].R != 0; lit != tc.lit {
				t.Errorf("light with minimum %g and intensity %08x = %t, want %t", tc.minimum, tc.intensity, lit, tc.lit)
			}
		})
	}
}

func TestDrawableFlickerUsesOriginalRadiusAndRandomOrder_469140(t *testing.T) {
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
