//go:build !server

package opennox

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"math"
	"os"
	"slices"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

const outlineProbeInitialColor = 0x77651234

type outlineReplayClient struct {
	legacy.Client
	render legacy.Render2
}

func (c outlineReplayClient) R2() legacy.Render2 { return c.render }

type outlineReplayRender struct {
	legacy.Render2
	render    *noxrender.NoxRender
	edges     [][6]int64
	traceOnly bool
	afterLine func(int)
}

func (r *outlineReplayRender) Data() *noxrender.RenderData { return r.render.Data() }
func (r *outlineReplayRender) AddPoint(point image.Point)  { r.render.AddPoint(point) }

func (r *outlineReplayRender) DrawLineFromPoints(ink color.Color, points ...image.Point) bool {
	word := uint32(noxcolor.ToRGBA5551Color(ink))
	return r.DrawLineFromPointsPacked(word|word<<16, points...)
}

func (r *outlineReplayRender) DrawLineFromPointsPacked(ink uint32, points ...image.Point) bool {
	for _, point := range points {
		r.render.AddPoint(point)
	}
	to, ok := r.render.LastPoint(false)
	if !ok {
		return false
	}
	from, ok := r.render.LastPoint(false)
	if !ok {
		return false
	}
	var alpha int64
	if r.Data().IsAlphaEnabled() {
		alpha = 1
	}
	r.edges = append(r.edges, [6]int64{int64(from.X), int64(from.Y), int64(to.X), int64(to.Y), int64(ink), alpha})
	if !r.traceOnly {
		r.render.DrawLineFromPointsPacked(ink, from, to)
	}
	r.afterLine(len(r.edges))
	return true
}

// The fixture executes the three original DRAW routines, their point stack,
// and the PE32 RGB555 raster selected at 0049E3F0.
func TestOriginalObjectOutlines(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_OBJECT_OUTLINES")
	if path == "" {
		path = "testdata/object_outlines_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Kind                  string
		Origin, World, Screen [2]int64
		Frame, Palette        uint32
		Shape                 [8]uint32
		RGB                   [6]byte
		Opacity, OpacityAfter byte
		Alpha, FinalAlpha     bool
		Stride, Change        int
		Clip                  [4]int
		TraceOnly             bool
		Events                [][6]int64
		LastColor             uint32
		Result                int
		SHA                   string
	}
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) < 16 {
		t.Fatalf("invalid original object outline corpus %s: %v", path, err)
	}
	render := noxrender.NewRender(nil, nil)
	t.Cleanup(render.Part.Free)
	data, free := noxrender.NewRenderData()
	t.Cleanup(free)
	render.SetData(data)
	trace := &outlineReplayRender{render: render}
	saved := legacy.GetClient
	legacy.GetClient = func() legacy.Client { return outlineReplayClient{render: trace} }
	t.Cleanup(func() { legacy.GetClient = saved })

	red := memmap.PtrUint32(0x85B3FC, legacy.DefaultRedColorOffset_85B7A8)
	oldBlack, oldRed := legacy.Get_nox_color_black_2650656(), *red
	t.Cleanup(func() {
		legacy.Set_nox_color_black_2650656(oldBlack)
		*red = oldRed
	})

	point := func(xy [2]int64) image.Point {
		return image.Pt(int(int32(xy[0])), int(int32(xy[1])))
	}
	sentinel := image.Pt(17, 29)
	var runs, edges, words, differences, rasterDifferences int
	for i, tc := range cases {
		legacy.Set_nox_color_black_2650656(tc.Palette)
		*red = tc.Palette
		drawable := &client.Drawable{WorldPosition: point(tc.Origin), DrawFuncPtr: legacy.Get_nox_thing_trigger_draw()}
		box := &drawable.Shape.Box
		shape := []*float32{&box.NorthX, &box.NorthY, &box.WestX, &box.WestY, &box.EastX, &box.EastY, &box.SouthX, &box.SouthY}
		for j, field := range shape {
			*field = math.Float32frombits(tc.Shape[j])
		}
		plate := drawable.UnionPlateColors()
		plate.PrimaryRGBAndSecondaryRed = binary.LittleEndian.Uint32(tc.RGB[:4])
		plate.SecondaryGreenBlue = 0xbeef0000 | uint32(binary.LittleEndian.Uint16(tc.RGB[4:]))
		viewport := &noxrender.Viewport{World: image.Rectangle{Min: point(tc.World)}, Screen: image.Rectangle{Min: point(tc.Screen)}}

		frame := &noximage.Image16{Pix: make([]uint16, tc.Stride*80), Stride: tc.Stride, Rect: image.Rect(0, 0, 96, 80)}
		for j := range frame.Pix {
			frame.Pix[j] = 0x1400 | uint16((3*(j/tc.Stride)+5*(j%tc.Stride))&255)
		}
		render.SetPixBuffer(frame)
		data.SetClip(true)
		data.SetImageClipBounds(image.Rect(tc.Clip[0], tc.Clip[1], tc.Clip[2], tc.Clip[3]))
		data.SetPrimitiveClipBounds(image.Rect(tc.Clip[0], tc.Clip[1], tc.Clip[2]-1, tc.Clip[3]-1))
		data.SetColor2Packed(outlineProbeInitialColor)
		data.SetAlpha(tc.Opacity)
		data.SetAlphaEnabled(tc.Alpha)
		render.ClearPoints()
		render.AddPoint(sentinel)
		trace.traceOnly, trace.edges = tc.TraceOnly, trace.edges[:0]
		gameFrame := tc.Frame
		trace.afterLine = func(count int) {
			switch {
			case tc.Change == 1 && count == 1:
				data.SetColor2Packed(0x24567c1f)
			case tc.Change == 2 && count == 4:
				plate.PrimaryRGBAndSecondaryRed = plate.PrimaryRGBAndSecondaryRed&0xffffff | 196<<24
				plate.SecondaryGreenBlue = 0xbeef0000 | 41 | 76<<8
			case tc.Change == 3 && count == 16:
				gameFrame = 29
				drawable.WorldPosition.X += 7
				viewport.World.Min.Y += 3
				*red = 0x00ff03ff
			}
		}

		var returned int
		switch tc.Kind {
		case "trigger":
			returned = drawable.CallDraw(viewport)
		case "plate":
			returned = drawPressurePlate4BBB30(trace, drawable, viewport)
		case "waypoint":
			returned = drawPlayerWaypoint4B9790(trace, drawable, viewport, func() uint32 { return gameFrame })
		default:
			t.Fatalf("unknown outline %q", tc.Kind)
		}
		top, ok := render.LastPoint(false)
		_, extra := render.LastPoint(false)
		if !ok || extra || top != sentinel {
			t.Fatalf("case %d %s changed existing point stack entry: top=%v present=%t extra=%t", i, tc.Kind, top, ok, extra)
		}
		pixels := make([]byte, 0, 2*len(frame.Pix))
		for _, v := range frame.Pix {
			pixels = binary.LittleEndian.AppendUint16(pixels, v)
		}
		hash := sha256.Sum256(pixels)
		rasterMatch := hex.EncodeToString(hash[:]) == tc.SHA
		if !rasterMatch {
			rasterDifferences++
		}
		edgeMatch := slices.Equal(trace.edges, tc.Events)
		if !rasterMatch || !edgeMatch || returned != tc.Result ||
			data.Color2Packed() != tc.LastColor || data.IsAlphaEnabled() != tc.FinalAlpha || data.Alpha() != tc.OpacityAfter {
			differences++
			if differences <= 7 {
				t.Logf("case %d %s: raster=%t trace=%t, result=%d want %d, color=%#x want %#x, alpha=%t/%d want %t/%d",
					i, tc.Kind, rasterMatch, edgeMatch, returned, tc.Result, data.Color2Packed(), tc.LastColor,
					data.IsAlphaEnabled(), data.Alpha(), tc.FinalAlpha, tc.OpacityAfter)
				if !edgeMatch {
					t.Logf("case %d edges=%v want %v", i, trace.edges, tc.Events)
				}
			}
		}
		runs++
		edges += len(trace.edges)
		if !tc.TraceOnly {
			words += len(frame.Pix)
		}
	}
	t.Logf("original outline cases=%d, edges=%d, RGB555 words=%d, differences=%d (%d raster)",
		runs, edges, words, differences, rasterDifferences)
	if differences != 0 {
		t.Fail()
	}
}
