//go:build !server

package opennox

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"math"
	"os"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

type originalProjectileTailCase struct {
	Kind                          int
	Origin, Anchor, Screen, World [2]int
	Frame, Expiry, Rate           uint32
	Elevation, SpriteZ            int16
	RawPalette, TraceOnly         bool
	Stride                        int
	Clip                          [4]int
	Alpha, FinalAlpha             bool
	Opacity, FinalOpacity         uint8
	Index, Result                 int
	Events                        [][7]int64
	Light                         [7]uint32
	LastColor                     uint32
	SHA                           string
}

// Runs each tail through registered DRAW and the world dispatcher. The
// reference executes GAME.EXE 004B5E10, 004B5F30, 004B6050 and 004B6120,
// including their light setters and RGB555 rasterization.
func TestOriginalProjectileTails(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_PROJECTILE_TAILS")
	if path == "" {
		path = "testdata/projectile_tails_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []originalProjectileTailCase
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) < 24 {
		t.Fatalf("invalid original projectile reference %s: %v", path, err)
	}

	c, dr, view, _ := magicOrbFixture416090(t, false)
	data := c.r.Data()
	oldClient := noxClient
	noxClient = c
	t.Cleanup(func() { noxClient = oldClient })
	stock := fxPaletteOriginal199(t)
	offsets := [...]uintptr{
		legacy.MagicTailGradientOffset_714C88, legacy.MagicMissileTailGradientOffset_714D88,
		legacy.ArrowTailGradientOffset_714E88, legacy.WeakArrowTailGradientOffset_714F88,
	}
	callbacks := [...]unsafe.Pointer{
		legacy.Get_nox_thing_magic_tail_link_draw(), legacy.Get_nox_thing_magic_missle_tail_link_draw(),
		legacy.Get_nox_thing_arrow_tail_link_draw(), legacy.Get_nox_thing_weak_arrow_tail_link_draw(),
	}
	var palettes [4]*[64]uint32
	for k, offset := range offsets {
		palette := memmap.PtrT[[64]uint32](0x5D4594, offset)
		palettes[k] = palette
		saved := *palette
		t.Cleanup(func() { *palette = saved })
	}

	var rasterDifferences, geometryDifferences, colorDifferences, differences, draws, pixelWords int
	for index, tc := range cases {
		tail := &client.Drawable{
			WorldPosition: image.Pt(tc.Origin[0], tc.Origin[1]), Elevation: uint16(tc.Elevation), SpriteZOffset: uint16(tc.SpriteZ),
			ExpiryFrame: tc.Expiry, DrawFuncPtr: callbacks[tc.Kind],
			LightFlags: 0x80, LightIntensity: -3.25, LightIntensityFixed16: 0x4567, LightRadius: 0x53,
			LightColor: noxrender.RGB{R: 11, G: 22, B: 33},
		}
		tail.UnionTrail().AnchorX, tail.UnionTrail().AnchorY = uint32(tc.Anchor[0]), uint32(tc.Anchor[1])
		*view = noxrender.Viewport{
			Screen: image.Rectangle{Min: image.Pt(tc.Screen[0], tc.Screen[1])},
			World:  image.Rectangle{Min: image.Pt(tc.World[0], tc.World[1])},
		}
		c.srv.SetFrame(tc.Frame)
		c.srv.SetTickRate(tc.Rate)
		palette := palettes[tc.Kind]
		copy(palette[:], stock[64*tc.Kind:64*(tc.Kind+1)])
		if tc.RawPalette {
			for slot := range palette {
				low := uint32(0x4000 + 0x21*slot + 0x51*tc.Kind)
				high := uint32(0x9000 + 73*slot + 0x101*tc.Kind)
				palette[slot] = high<<16 | low
			}
		}

		span, extraHeight := tc.Rate, 0
		if tc.Kind != 0 {
			span /= 3
		}
		if tc.Kind >= 2 {
			extraHeight = 4
		}
		state := projectileTailState_4B5E10(tail, view, tc.Frame, span, extraHeight, tc.Kind == 0)
		paletteIndex := -1
		if state.remaining != 0 {
			paletteIndex = state.paletteIndex
		}
		geometryOK := paletteIndex == tc.Index
		if len(tc.Events) == 1 {
			event := tc.Events[0]
			geometryOK = geometryOK && int64(state.point.X) == event[0] && int64(state.point.Y) == event[1] &&
				int64(state.anchor.X) == event[2] && int64(state.anchor.Y) == event[3]
		}
		if !geometryOK {
			geometryDifferences++
		}

		frame := &noximage.Image16{Pix: make([]uint16, tc.Stride*80), Stride: tc.Stride, Rect: image.Rect(0, 0, 96, 80)}
		c.r.SetPixBuffer(frame)
		for _, direct := range []bool{false, true} {
			*dr = *tail
			for j := range frame.Pix {
				frame.Pix[j] = 0x1400 | uint16((j/tc.Stride*3+j%tc.Stride*5)&255)
			}
			*data = noxrender.RenderData{}
			data.SetClip(true)
			data.SetImageClipBounds(image.Rect(tc.Clip[0], tc.Clip[1], tc.Clip[2], tc.Clip[3]))
			data.SetPrimitiveClipBounds(image.Rect(tc.Clip[0], tc.Clip[1], tc.Clip[2]-1, tc.Clip[3]-1))
			data.SetRenderBounds(frame.Rect)
			data.SetColor2Packed(0x77651234)
			data.SetAlpha(tc.Opacity)
			data.SetAlphaEnabled(tc.Alpha)
			c.r.ClearPoints()
			sentinel := image.Pt(17, 29)
			c.r.AddPoint(sentinel)

			originalView := *view
			var result int
			handled := true
			if direct {
				result = dr.CallDraw(view)
			} else if tc.Kind < 2 {
				result, handled = c.callMagicDrawableDraw4B98A0(dr, view)
			} else {
				result, handled = c.callArrowTailDraw4B6050(dr, view)
			}

			light := [7]uint32{
				dr.LightFlags, math.Float32bits(dr.LightIntensity), dr.LightRadius, dr.LightIntensityFixed16,
				uint32(dr.LightColor.R), uint32(dr.LightColor.G), uint32(dr.LightColor.B),
			}
			last, hasSentinel := c.r.LastPoint(false)
			_, extra := c.r.LastPoint(false)
			pixels := make([]byte, 0, len(frame.Pix)*2)
			for _, value := range frame.Pix {
				pixels = binary.LittleEndian.AppendUint16(pixels, value)
			}
			hash := sha256.Sum256(pixels)
			rasterOK := hex.EncodeToString(hash[:]) == tc.SHA
			if !rasterOK {
				rasterDifferences++
			}
			if data.Color2Packed() != tc.LastColor {
				colorDifferences++
			}
			if !geometryOK || !rasterOK || data.Color2Packed() != tc.LastColor || light != tc.Light ||
				result != tc.Result || !handled || data.IsAlphaEnabled() != tc.FinalAlpha || data.Alpha() != tc.FinalOpacity ||
				*view != originalView || !hasSentinel || last != sentinel || extra {
				differences++
				if differences <= 6 {
					t.Logf("case %d kind=%d direct=%t index=%d/%d geometry=%t raster=%t ink=%08x/%08x light=%v/%v",
						index, tc.Kind, direct, paletteIndex, tc.Index, geometryOK, rasterOK, data.Color2Packed(), tc.LastColor, light, tc.Light)
				}
			}
			dr.LightFlags, dr.LightIntensity, dr.LightRadius = tail.LightFlags, tail.LightIntensity, tail.LightRadius
			dr.LightIntensityFixed16, dr.LightColor = tail.LightIntensityFixed16, tail.LightColor
			if *dr != *tail {
				t.Fatalf("case %d changed drawable fields outside the light record", index)
			}
		}
		draws += len(tc.Events)
		if !tc.TraceOnly {
			pixelWords += len(frame.Pix)
		}
	}
	t.Logf("projectile cases=%d, segments=%d, RGB555 words=%d per entry, differences=%d (%d raster, %d ink, %d geometry cases)",
		len(cases), draws, pixelWords, differences, rasterDifferences, colorDifferences, geometryDifferences)
	if differences != 0 {
		t.Fail()
	}
}
