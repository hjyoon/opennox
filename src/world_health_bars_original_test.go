package opennox

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

type worldHealthBarReplay struct {
	legacy.Render2
	render    *noxrender.NoxRender
	ops       [][7]int64
	after     func(int)
	traceOnly bool
}

func (r *worldHealthBarReplay) Data() *noxrender.RenderData { return r.render.Data() }

func (r *worldHealthBarReplay) record(kind int64, x, y, w, h int, ink uint32) {
	var alpha int64
	if r.Data().IsAlphaEnabled() {
		alpha = 1
	}
	r.ops = append(r.ops, [7]int64{kind, int64(x), int64(y), int64(w), int64(h), int64(ink), alpha})
}

func (r *worldHealthBarReplay) DrawRectFilledOpaquePacked(x, y, w, h int, ink uint32) {
	r.record(1, x, y, w, h, ink)
	if !r.traceOnly {
		r.render.DrawRectFilledOpaquePacked(x, y, w, h, ink)
	}
	r.after(len(r.ops))
}

func (r *worldHealthBarReplay) DrawBorderPacked(x, y, w, h int, ink uint32) {
	r.record(2, x, y, w, h, ink)
	if !r.traceOnly {
		r.render.DrawBorderPacked(x, y, w, h, ink)
	}
	r.after(len(r.ops))
}

// The original ally health bar entries use the unmodified PE32 color setter,
// rectangle fill, outline, and RGB555 dispatch to produce these traces.
func TestOriginalWorldHealthBars(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_HEALTH_OVERLAYS")
	if path == "" {
		path = "testdata/world_health_bars_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Kind                  string
		Origin, World, Screen [2]int
		Colors                [5]uint32
		Geometry              [3]uint32
		Elevation             int16
		HP, Maximum           int
		Poison                byte
		Live, TraceOnly       bool
		Alpha, FinalAlpha     bool
		Opacity, FinalOpacity byte
		Stride                int
		Clip                  [4]int
		Rectangles            [][7]int64
		LastColor             uint32
		SHA                   string
	}
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) < 14 {
		t.Fatalf("invalid original health bar corpus %s: %v", path, err)
	}

	render := noxrender.NewRender(nil, nil)
	t.Cleanup(render.Part.Free)
	data, free := noxrender.NewRenderData()
	t.Cleanup(free)
	render.SetData(data)
	trace := &worldHealthBarReplay{render: render}

	red := memmap.PtrUint32(0x85B3FC, legacy.DefaultRedColorOffset_85B7A8)
	darkGreen := memmap.PtrUint32(0x85B3FC, legacy.DefaultDarkGreenColorOffset_85B7D4)
	oldRed, oldDarkGreen := *red, *darkGreen
	oldBlack := legacy.Get_nox_color_black_2650656()
	oldPoison := legacy.ClientHighlightColor_853BAC()
	oldBorder := legacy.Get_nox_color_violet_2598268()
	t.Cleanup(func() {
		*red, *darkGreen = oldRed, oldDarkGreen
		legacy.Set_nox_color_black_2650656(oldBlack)
		legacy.SetClientHighlightColor_853BAC(oldPoison)
		legacy.Set_nox_color_violet_2598268(oldBorder)
	})
	point := func(xy [2]int) image.Point { return image.Pt(xy[0], xy[1]) }
	var calls, rectangles, words, differences, rasterDifferences int
	for i, tc := range cases {
		legacy.Set_nox_color_black_2650656(tc.Colors[0])
		*red = tc.Colors[1]
		legacy.SetClientHighlightColor_853BAC(tc.Colors[2])
		legacy.Set_nox_color_violet_2598268(tc.Colors[3])
		*darkGreen = tc.Colors[4]

		drawable := &client.Drawable{
			WorldPosition: point(tc.Origin), Elevation: uint16(tc.Elevation),
			ZSizeMin: math.Float32frombits(tc.Geometry[1]), ZSizeMax: math.Float32frombits(tc.Geometry[2]),
		}
		drawable.Shape.Circle.Radius = math.Float32frombits(tc.Geometry[0])
		viewport := &noxrender.Viewport{World: image.Rectangle{Min: point(tc.World)}, Screen: image.Rectangle{Min: point(tc.Screen)}}
		canvas := &noximage.Image16{Pix: make([]uint16, tc.Stride*80), Stride: tc.Stride, Rect: image.Rect(0, 0, 96, 80)}
		for j := range canvas.Pix {
			canvas.Pix[j] = 0x1480 | uint16((3*(j/tc.Stride)+5*(j%tc.Stride))&127)
		}
		render.SetPixBuffer(canvas)
		data.SetClip(true)
		data.SetImageClipBounds(image.Rect(tc.Clip[0], tc.Clip[1], tc.Clip[2], tc.Clip[3]))
		data.SetPrimitiveClipBounds(image.Rect(tc.Clip[0], tc.Clip[1], tc.Clip[2]-1, tc.Clip[3]-1))
		data.SetColor2Packed(0x77651234)
		data.SetAlpha(tc.Opacity)
		data.SetAlphaEnabled(tc.Alpha)
		trace.ops = trace.ops[:0]
		trace.traceOnly = tc.TraceOnly
		trace.after = func(count int) {
			if !tc.Live {
				return
			}
			switch count {
			case 1:
				*red = 0x00ee03e0
				legacy.SetClientHighlightColor_853BAC(0x123403ff)
			case 2:
				legacy.Set_nox_color_violet_2598268(0x7c0003ff)
				*darkGreen = 0x03e002df
			}
		}
		switch tc.Kind {
		case "player":
			drawOtherPlayerHealthBar_4B8EB0(trace, viewport, drawable, tc.HP, tc.Poison != 0)
		case "monster":
			drawMonsterHealthBar_4BC080(trace, viewport, drawable, tc.HP, tc.Maximum, tc.Poison != 0)
		default:
			t.Fatalf("unknown health bar %q", tc.Kind)
		}

		pixels := make([]byte, 0, 2*len(canvas.Pix))
		for _, word := range canvas.Pix {
			pixels = binary.LittleEndian.AppendUint16(pixels, word)
		}
		checksum := sha256.Sum256(pixels)
		rasterMatch := hex.EncodeToString(checksum[:]) == tc.SHA
		if !rasterMatch {
			rasterDifferences++
		}
		callMatch := slices.Equal(trace.ops, tc.Rectangles)
		if !rasterMatch || !callMatch ||
			data.Color2Packed() != tc.LastColor || data.IsAlphaEnabled() != tc.FinalAlpha || data.Alpha() != tc.FinalOpacity {
			differences++
			if differences <= 7 {
				t.Logf("case %d %s: raster matched=%t rectangles matched=%t, color %#08x want %#08x, alpha=%t/%d want %t/%d",
					i, tc.Kind, rasterMatch, callMatch, data.Color2Packed(), tc.LastColor,
					data.IsAlphaEnabled(), data.Alpha(), tc.FinalAlpha, tc.FinalOpacity)
				if !callMatch {
					t.Logf("case %d calls=%v want %v", i, trace.ops, tc.Rectangles)
				}
			}
		}
		calls++
		rectangles += len(trace.ops)
		if !tc.TraceOnly {
			words += len(canvas.Pix)
		}
	}
	t.Logf("original health bar cases=%d, rectangle operations=%d, RGB555 words=%d, differences=%d (%d raster)",
		calls, rectangles, words, differences, rasterDifferences)
	if differences != 0 {
		t.Fail()
	}
}
