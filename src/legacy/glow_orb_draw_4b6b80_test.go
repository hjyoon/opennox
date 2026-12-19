package legacy

import (
	"encoding/json"
	"image"
	"image/color"
	"os"
	"slices"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

// The fixtures execute both stock callbacks with the original distance,
// position update and packed-color setter. The trace records renderer calls.
type glowOrbOriginalCase struct {
	Moving, Cached             bool
	Type                       uint32
	Position, Previous, Target [2]int
	Speed, Change              int
	Viewport                   [6]int
	Palette                    [8]uint32
	Fade                       uint32
	Result                     int32
	Events                     [][7]int64
	Final                      [8]int64
}

type glowOrbTraceRender struct {
	Render2
	state    *noxrender.RenderData
	drawable *client.Drawable
	change   int
	trace    [][7]int64
	points   []image.Point
}

func (r *glowOrbTraceRender) emit(kind int64, args ...int64) {
	event := [7]int64{kind}
	copy(event[1:], args)
	r.trace = append(r.trace, event)
}

func (r *glowOrbTraceRender) Data() *noxrender.RenderData { return r.state }

func (r *glowOrbTraceRender) DrawGlow_4B6720(point image.Point, color color.Color, radius, brightness int) {
	r.emit(4, int64(point.X), int64(point.Y), int64(noxcolor.ToRGBA5551Color(color)), int64(radius), int64(brightness))
	if r.change == 1 {
		r.drawable.UnionGlowOrb().RadiusAndFade = 0xb5020109
	}
}

func (r *glowOrbTraceRender) DrawPointPacked(point image.Point, radius int, word uint32) {
	r.emit(5, int64(point.X), int64(point.Y), int64(radius), int64(r.state.Color2Packed()))
	if word != r.state.Color2Packed() {
		panic("orb point word differs from the renderer")
	}
	if r.change == 2 {
		r.drawable.UnionGlowOrb().RadiusAndFade = 0xc6010202
		r.drawable.PreviousPositionX = uint32(r.drawable.WorldPosition.X - 8)
		r.drawable.PreviousPositionY = uint32(r.drawable.WorldPosition.Y + 5)
	}
	r.state.SetColor2Packed(0x10293847)
}

func (r *glowOrbTraceRender) AddPoint(point image.Point) { r.points = append(r.points, point) }

func (r *glowOrbTraceRender) AddPointRel(delta image.Point) {
	r.AddPoint(r.points[len(r.points)-1].Add(delta))
}

func (r *glowOrbTraceRender) DrawLineFromPointsPacked(word uint32, points ...image.Point) bool {
	r.points = append(r.points, points...)
	first, last := r.points[0], r.points[1]
	r.points = r.points[:0]
	r.emit(6, int64(first.X), int64(first.Y), int64(last.X), int64(last.Y), int64(word))
	if r.change == 3 {
		r.drawable.UnionGlowOrb().RadiusAndFade = 0xd7010301
	}
	return true
}

func TestOriginalGlowOrbDraw4B6B80(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_GLOW_ORB_DRAW")
	if path == "" {
		path = "testdata/glow_orb_draw_4b6b80.json"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []glowOrbOriginalCase
	if err := json.Unmarshal(data, &cases); err != nil || len(cases) == 0 {
		t.Fatalf("unusable original glow-orb corpus %s: %v", path, err)
	}
	slots := [...]uintptr{
		drainManaOrbTypeOffset_715110, healOrbTypeOffset_715114, charmOrbTypeOffset_715118,
		whiteOrbTypeOffset_71511C, manaBombOrbTypeOffset_715120, whiteMoveOrbTypeOffset_715124, blueMoveOrbTypeOffset_715128,
	}
	palette := [...]*uint32{
		memmap.PtrUint32(0x5D4594, effectOrangeColorOffset_71508C), (*uint32)(&legacyWords.effectYellowColor_715090),
		(*uint32)(&legacyWords.effectBlueColor_715094), (*uint32)(&legacyWords.effectLightBlueColor_715098),
		memmap.PtrUint32(0x5D4594, effectGreenColorOffset_7150C0), memmap.PtrUint32(0x5D4594, effectPaleGreenColorOffset_7150C4),
		memmap.PtrUint32(0x5D4594, effectGrayColorOffset_7150C8), memmap.PtrUint32(0x5D4594, effectWhiteColorOffset_7150CC),
	}
	for _, offset := range slots {
		slot := memmap.PtrUint32(0x5D4594, offset)
		saved := *slot
		t.Cleanup(func() { *slot = saved })
	}
	for _, color := range palette {
		saved := *color
		t.Cleanup(func() { *color = saved })
	}

	state, free := noxrender.NewRenderData()
	t.Cleanup(free)
	var events, mismatches int
	for i, tc := range cases {
		for j, slot := range palette {
			*slot = tc.Palette[j]
		}
		for j, offset := range slots {
			id := uint32(0)
			if tc.Cached {
				id = uint32(11 + j)
			}
			*memmap.PtrUint32(0x5D4594, offset) = id
		}
		state.SetColor2Packed(0xdefea5ed)
		drawable := &client.Drawable{
			TypeIDVal: tc.Type, WorldPosition: image.Pt(tc.Position[0], tc.Position[1]),
			PreviousPositionX: uint32(tc.Previous[0]), PreviousPositionY: uint32(tc.Previous[1]),
			PositionUpdateFrame: 91, PreviousPositionFrame: 90,
		}
		effect := drawable.UnionGlowOrb()
		effect.DestinationXY = uint32(uint16(tc.Target[0])) | uint32(uint16(tc.Target[1]))<<16
		effect.TravelSpeedWord = uint32(tc.Speed) << 24
		effect.RadiusAndFade = tc.Fade
		render := &glowOrbTraceRender{state: state, drawable: drawable, change: tc.Change}
		viewport := &noxrender.Viewport{
			Screen: image.Rect(tc.Viewport[0], tc.Viewport[1], tc.Viewport[2], tc.Viewport[3]),
			World:  image.Rectangle{Min: image.Pt(tc.Viewport[4], tc.Viewport[5])},
		}
		services := game3EffectServices{
			render: render,
			typeID: func(name string) uint32 {
				names := [...]string{"DrainManaOrb", "HealOrb", "CharmOrb", "WhiteOrb", "ManaBombOrb", "WhiteMoveOrb", "BlueMoveOrb"}
				index := slices.Index(names[:], name)
				render.emit(1, int64(index))
				return uint32(index + 11)
			},
			update: func(drawable *client.Drawable, point image.Point) {
				render.emit(2, int64(point.X), int64(point.Y))
				drawable.PreviousPositionX = uint32(drawable.WorldPosition.X)
				drawable.PreviousPositionY = uint32(drawable.WorldPosition.Y)
				if point.X < 0 || point.Y < 0 || point.X >= client.DrawableWorldLimit || point.Y >= client.DrawableWorldLimit {
					point = image.Pt(50, 50)
				}
				drawable.WorldPosition = point
				drawable.PreviousPositionFrame = drawable.PositionUpdateFrame
				drawable.PositionUpdateFrame = 0x12345678
			},
			deleteSelf: func(drawable *client.Drawable) { render.emit(3, int64(drawable.UnionGlowOrb().RadiusAndFade)) },
		}
		result := drawGlowOrb_4B6B80(viewport, drawable, tc.Moving, services)
		final := [8]int64{
			int64(drawable.WorldPosition.X), int64(drawable.WorldPosition.Y),
			int64(int32(drawable.PreviousPositionX)), int64(int32(drawable.PreviousPositionY)),
			int64(drawable.PositionUpdateFrame), int64(drawable.PreviousPositionFrame), int64(effect.RadiusAndFade), int64(state.Color2Packed()),
		}
		if result != tc.Result || final != tc.Final || !slices.Equal(render.trace, tc.Events) || len(render.points) != 0 {
			mismatches++
			if mismatches <= 5 {
				t.Errorf("case %d type %d moving %t change %d got %d %v %v, want %d %v %v",
					i, tc.Type, tc.Moving, tc.Change, result, final, render.trace, tc.Result, tc.Final, tc.Events)
			}
		}
		events += len(tc.Events)
	}
	t.Logf("%d original glow-orb calls and %d service events, %d mismatches", len(cases), events, mismatches)
}
