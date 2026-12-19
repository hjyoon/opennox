package legacy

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
	"unsafe"

	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

type drawableTrailTraceRenderer struct {
	Render2
	render         *noxrender.NoxRender
	events         [][8]int64
	traceOnly      bool
	afterFirstDraw func()
}

func (r *drawableTrailTraceRenderer) Data() *noxrender.RenderData { return r.render.Data() }
func (r *drawableTrailTraceRenderer) AddPoint(p image.Point)      { r.render.AddPoint(p) }

func (r *drawableTrailTraceRenderer) record(kind int64, from, to image.Point, ink uint32) {
	var alphaOn int64
	if r.Data().IsAlphaEnabled() {
		alphaOn = 1
	}
	r.events = append(r.events, [8]int64{kind, int64(from.X), int64(from.Y), int64(to.X), int64(to.Y),
		int64(ink), alphaOn, int64(r.Data().Alpha())})
	if len(r.events) == 1 {
		r.afterFirstDraw()
	}
}

func (r *drawableTrailTraceRenderer) DrawLineFromPointsPacked(ink uint32, points ...image.Point) bool {
	for _, point := range points {
		r.render.AddPoint(point)
	}
	to, _ := r.render.LastPoint(false)
	from, _ := r.render.LastPoint(false)
	r.record(2, from, to, ink)
	return r.traceOnly || r.render.DrawLineFromPointsPacked(ink, from, to)
}

type originalDrawableTrailCase struct {
	Kind                                       string
	Origin, Previous, Screen, World, NewOrigin [2]int32
	History, NewHistory, NextHistory           [6][2]int32
	Frame                                      int
	Elevation, SpriteZ                         int16
	Count, NewCount, NextCount                 uint8
	Direction                                  [2]uint32
	Change, Stride                             int
	Clip                                       [4]int
	Alpha, FinalAlpha, TraceOnly               bool
	Opacity, FinalOpacity                      uint8
	Events                                     [][8]int64
	LastColor                                  uint32
	SHA                                        string
}

func drawableTrailTestPoint(point [2]int32) image.Point {
	return image.Pt(int(point[0]), int(point[1]))
}

// The PE32 trace runs the original trail functions at 00495BB0, 00495BF0, and
// 00495D00. Sprite draws are observed at the DRAW callback. Line cases use the
// original RGB555 rasterizer except when tracing coordinates outside a surface.
func TestOriginalDrawableTrails(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_DRAWABLE_TRAILS")
	if path == "" {
		path = "testdata/drawable_trails_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []originalDrawableTrailCase
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) < 16 {
		t.Fatalf("invalid original drawable trail trace %s: %v", path, err)
	}

	render := noxrender.NewRender(nil, nil)
	t.Cleanup(render.Part.Free)
	data, free := noxrender.NewRenderData()
	t.Cleanup(free)
	render.SetData(data)
	trace := &drawableTrailTraceRenderer{render: render}
	oldClient := GetClient
	GetClient = func() Client { return lightningSegmentTestClient{render: trace} }
	t.Cleanup(func() { GetClient = oldClient })

	var marker byte
	callback := unsafe.Pointer(&marker)
	oldDefault := client.ThingDrawDefault
	client.ThingDrawDefault = callback
	client.BindDrawGo(callback, func(_ *noxrender.Viewport, drawable *client.Drawable) int32 {
		trace.record(1, drawable.Pos(), image.Point{}, data.Color2Packed())
		return 1
	})
	t.Cleanup(func() {
		client.BindDrawGo(callback, nil)
		client.ThingDrawDefault = oldDefault
	})

	const directionOffset = 0x5B6658 - 0x587000
	var directions [8]*[2]float32
	for index := range directions {
		entry := memmap.PtrT[[2]float32](0x587000, uintptr(directionOffset+64*index))
		directions[index] = entry
		saved := *entry
		t.Cleanup(func() { *entry = saved })
	}

	var lines, sprites, pixelWords, differences, pixelDifferences int
	for index, tc := range cases {
		drawable := &client.Drawable{
			WorldPosition: drawableTrailTestPoint(tc.Origin), PreviousPositionX: uint32(tc.Previous[0]),
			PreviousPositionY: uint32(tc.Previous[1]), Elevation: uint16(tc.Elevation), SpriteZOffset: uint16(tc.SpriteZ),
			AnimationFrame: uint32(tc.Frame), DrawFuncPtr: callback,
		}
		view := &noxrender.Viewport{
			Screen: image.Rectangle{Min: drawableTrailTestPoint(tc.Screen)},
			World:  image.Rectangle{Min: drawableTrailTestPoint(tc.World)},
		}
		effect := &client.DrawableFX{Kind: client.DrawableEffectSpriteTrail, TrailPointCount: tc.Count, TrailPoints: tc.History}
		var next client.DrawableFX
		*directions[tc.Frame] = [2]float32{math.Float32frombits(tc.Direction[0]), math.Float32frombits(tc.Direction[1])}
		*directions[tc.Frame^1] = [2]float32{0.125, -1.375}

		frame := &noximage.Image16{Pix: make([]uint16, tc.Stride*80), Stride: tc.Stride, Rect: image.Rect(0, 0, 96, 80)}
		for i := range frame.Pix {
			frame.Pix[i] = 0x1400 | uint16((i/tc.Stride*3+i%tc.Stride*5)&255)
		}
		render.SetPixBuffer(frame)
		data.SetClip(true)
		data.SetImageClipBounds(image.Rect(tc.Clip[0], tc.Clip[1], tc.Clip[2], tc.Clip[3]))
		data.SetPrimitiveClipBounds(image.Rect(tc.Clip[0], tc.Clip[1], tc.Clip[2]-1, tc.Clip[3]-1))
		data.SetColor2Packed(0x77651234)
		data.SetAlpha(tc.Opacity)
		data.SetAlphaEnabled(tc.Alpha)
		render.ClearPoints()
		sentinel := image.Pt(17, 29)
		render.AddPoint(sentinel)

		trace.events = trace.events[:0]
		trace.traceOnly = tc.TraceOnly
		trace.afterFirstDraw = func() {
			switch tc.Change {
			case 1:
				view.Screen.Min = view.Screen.Min.Add(image.Pt(6, -4))
				view.World.Min = view.World.Min.Add(image.Pt(-5, 3))
				drawable.Elevation, drawable.SpriteZOffset = 13, 65529
				*directions[tc.Frame] = [2]float32{-0.75, 0.625}
				drawable.AnimationFrame ^= 1
			case 2:
				effect.TrailPointCount = 1
			case 3:
				effect.TrailPointCount = 5
			case 4:
				effect.NextOnDrawable = nil
			case 5:
				drawable.AnimationFrame ^= 1
			}
			if tc.Change >= 1 && tc.Change <= 3 {
				drawable.SetPos(drawableTrailTestPoint([2]int32{tc.Origin[0] + 12, tc.Origin[1] - 8}))
				effect.TrailPoints[1][0] -= 2
				effect.TrailPoints[1][1] += 4
			}
		}

		switch tc.Kind {
		case "line":
			effect.Kind = client.DrawableEffectLineTrail
			drawLineTrail_495D00(drawable, effect, view)
		case "sprite":
			drawSpriteTrail_495BF0(drawable, effect, view)
		case "chain":
			next = client.DrawableFX{Kind: client.DrawableEffectLineTrail, TrailPointCount: 2, TrailPoints: tc.History}
			drawable.EffectListHead, effect.NextOnDrawable = effect, &next
			drawDrawableTrails_495BB0(drawable, view)
		default:
			t.Fatalf("unknown original trail kind %q", tc.Kind)
		}
		remaining, hasSentinel := render.LastPoint(false)
		_, extra := render.LastPoint(false)

		pixels := make([]byte, 0, len(frame.Pix)*2)
		for _, value := range frame.Pix {
			pixels = binary.LittleEndian.AppendUint16(pixels, value)
		}
		hash := sha256.Sum256(pixels)
		rasterMatch := hex.EncodeToString(hash[:]) == tc.SHA
		if !rasterMatch {
			pixelDifferences++
		}
		if !rasterMatch || !slices.Equal(trace.events, tc.Events) || data.Color2Packed() != tc.LastColor ||
			data.IsAlphaEnabled() != tc.FinalAlpha || data.Alpha() != tc.FinalOpacity ||
			effect.TrailPointCount != tc.NewCount || effect.TrailPoints != tc.NewHistory ||
			next.TrailPointCount != tc.NextCount || next.TrailPoints != tc.NextHistory ||
			drawable.Pos() != drawableTrailTestPoint(tc.NewOrigin) || !hasSentinel || remaining != sentinel || extra {
			differences++
			if differences <= 6 {
				t.Logf("case %d %s change=%d raster=%t: got events %v, want %v, history %v/%v, ink %#x/%#x",
					index, tc.Kind, tc.Change, rasterMatch, trace.events, tc.Events, effect.TrailPoints, tc.NewHistory,
					data.Color2Packed(), tc.LastColor)
			}
		}
		for _, event := range trace.events {
			if event[0] == 1 {
				sprites++
			} else {
				lines++
			}
		}
		if tc.Kind != "sprite" && !tc.TraceOnly {
			pixelWords += len(frame.Pix)
		}
	}
	t.Logf("original trails cases=%d, sprite calls=%d, line segments=%d, RGB555 words=%d, differences=%d (%d raster)",
		len(cases), sprites, lines, pixelWords, differences, pixelDifferences)
	if differences != 0 {
		t.Fail()
	}
}
