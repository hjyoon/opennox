//go:build !server

package opennox

import (
	"image"
	"math"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noximage"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/prand"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestSelectionRingReadsLivePackedPalette_4773C0(t *testing.T) {
	world := server.New(nil, console.NewMultiPrinter(), strman.New())
	t.Cleanup(world.Close)
	previousHighlight := legacy.CursorHighlight_6E0154()
	t.Cleanup(func() { legacy.SetCursorHighlight_6E0154(previousHighlight) })
	white, sky, blue := legacy.Get_nox_color_white_2523948_ptr(), legacy.Get_nox_color_blue_2650684_ptr(), legacy.Get_nox_color_cyan_2649820_ptr()
	darkRed, red := legacy.Get_nox_color_violet_2598268_ptr(), memmap.PtrUint32(0x85B3FC, legacy.DefaultRedColorOffset_85B7A8)
	for slot, packed := range map[*uint32]uint32{
		white: 0x80017c00, sky: 0x135703e0, blue: 0x7c00001f, darkRed: 0x02467fe0, red: 0xabcd3de0,
	} {
		old := *slot
		t.Cleanup(func() { *slot = old })
		*slot = packed
	}
	const initial uint32 = 0x11223344
	center := image.Pt(28, 20)
	for _, tc := range []struct {
		name    string
		class   object.Class
		maxRoll int
		roll    int
		want    uint32
	}{
		{"friendly white slot", 0, 2, 0, *white},
		{"friendly sky blue slot", 0, 2, 1, *sky},
		{"friendly blue slot", 0, 2, 2, *blue},
		{"hostile dark red slot", object.ClassMonster, 1, 0, *darkRed},
		{"hostile red slot", object.ClassPlayer, 1, 1, *red},
		{"trigger consumes the roll", object.ClassTrigger | object.ClassMonster, 1, 1, initial},
	} {
		t.Run(tc.name, func(t *testing.T) {
			seed, wantIndex := selectionRingSeedForRoll(t, tc.maxRoll, tc.roll)
			world.Rand.Other.Reset(seed)
			c := newWorldBackgroundTestClient(t)
			c.srv = &Server{Server: world}
			data := c.r.Data()
			data.SetColor2Packed(initial)
			legacy.SetCursorHighlight_6E0154(&client.Drawable{ObjClass: tc.class, NetCode32: 0x12347654, WorldPosition: center})
			c.drawSelection_4773C0(&noxrender.Viewport{Screen: c.r.PixBufferRect()})
			if got := world.Rand.Other.Index(); got != wantIndex {
				t.Errorf("random cursor = %d, want %d", got, wantIndex)
			}
			if got := data.Color2Packed(); got != tc.want {
				t.Errorf("secondary color = %08x, want %08x", got, tc.want)
			}
			wantPixel := uint16(tc.want)
			if tc.class.Has(object.ClassTrigger) {
				wantPixel = defaultBlue_85B470.Color16()
			}
			if got := c.r.PixBuffer().RGBA5551At(center.X+selectionRingClearance_47748B, center.Y).Color16(); got != wantPixel {
				t.Errorf("opaque ring pixel = %04x, want %04x", got, wantPixel)
			}
		})
	}
}

func selectionRingSeedForRoll(t *testing.T, max, want int) (seed, nextIndex int) {
	t.Helper()
	for seed := 0; seed < 64; seed++ {
		rng := prand.New(seed)
		if rng.Int(0, max) == want {
			return seed, rng.Index()
		}
	}
	t.Fatalf("no seed produces selection roll %d in [0, %d]", want, max)
	return 0, 0
}

func TestSelectionRingOriginalGeometry(t *testing.T) {
	const ringColor = noxcolor.RGBA5551(0x7c00)
	center := image.Pt(28, 20)
	for _, tc := range []struct {
		name        string
		worldOrigin image.Point
		position    image.Point
		box         bool
	}{
		{
			name:     "box sum just below 16",
			position: center, box: true,
		},
		{
			name:        "DWORD position wraps to screen center",
			worldOrigin: image.Pt(2147483620, 2147483628),
			position:    image.Pt(-2147483648, -2147483648),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pix := noximage.NewImage16(image.Rect(0, 0, 64, 48))
			render := noxrender.NewRender(nil, nil)
			t.Cleanup(render.Part.Free)
			render.SetPixBuffer(pix)
			data, free := noxrender.NewRenderData()
			t.Cleanup(free)
			data.SetClip(true)
			data.SetRenderBounds(pix.Rect)
			data.SetRenderClipRect_49F6F0(image.Point{}, pix.Rect.Size())
			render.SetData(data)
			c := &Client{r: &NoxRender{NoxRender: render}}
			target := &client.Drawable{WorldPosition: tc.position}
			if tc.box {
				target.Shape.Kind = server.ShapeKindBox
				target.Shape.Box.Width = math.Nextafter32(8, 0)
				target.Shape.Box.Height = 8
			} else {
				target.Shape.Kind = server.ShapeKindCircle
				target.Shape.Circle.Radius = 7.75
			}
			vp := &noxrender.Viewport{Screen: pix.Rect, World: image.Rectangle{Min: tc.worldOrigin}}
			c.drawSelectionRing_477470(vp, ringColor.Color32(), target)

			for _, d := range []image.Point{{X: 13}, {X: -13}, {Y: 13}, {Y: -13}} {
				pos := center.Add(d)
				if got := pix.RGBA5551At(pos.X, pos.Y); got != ringColor {
					t.Errorf("stock opaque ring at %v = %#04x, want %#04x", pos, got.Color16(), ringColor.Color16())
				}
			}
			if got := pix.RGBA5551At(center.X+14, center.Y); got != 0x3400 {
				t.Errorf("stock alpha ring at max X = %#04x, want 0x3400", got.Color16())
			}
		})
	}
}
