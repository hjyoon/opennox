package legacy

import (
	"encoding/json"
	"image"
	"image/color"
	"os"
	"slices"
	"testing"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

type movingSparkOriginalCase struct {
	Mode, Direction, Velocity, SpriteZ int
	Cached, PoolFull                   bool
	Position                           [2]int
	Fixed                              [2]uint32
	Speed, Frame, Start, Expire        uint32
	Z                                  uint16
	Viewport                           [6]int
	Palette                            [19]uint32
	Result                             int32
	Events                             [][7]int64
	Final, Replacement                 [11]int64
}

type movingSparkTraceRender struct {
	Render2
	state *noxrender.RenderData
	trace [][7]int64
}

func (r *movingSparkTraceRender) emit(kind int64, args ...int64) {
	event := [7]int64{kind}
	copy(event[1:], args)
	r.trace = append(r.trace, event)
}

func (r *movingSparkTraceRender) Data() *noxrender.RenderData { return r.state }

func (r *movingSparkTraceRender) DrawGlow_4B6720(pos image.Point, ink color.Color, radius, brightness int) {
	r.emit(2, int64(pos.X), int64(pos.Y), int64(noxcolor.ToRGBA5551Color(ink)), int64(radius), int64(brightness))
}

func (r *movingSparkTraceRender) DrawPointPacked(pos image.Point, radius int, word uint32) {
	r.emit(3, int64(pos.X), int64(pos.Y), int64(radius), int64(word))
}

func TestOriginalMovingSparkDraw4B6970(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_MOVING_SPARK_DRAW")
	if path == "" {
		path = "testdata/moving_spark_draw_4b6970.json"
	}
	input, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []movingSparkOriginalCase
	if err := json.Unmarshal(input, &cases); err != nil || len(cases) == 0 {
		t.Fatalf("unusable original moving-spark corpus %s: %v", path, err)
	}

	// The eight stock DRAW entries and the BlueRainSparkDraw caller of 004B6970.
	callbacks := [...]unsafe.Pointer{
		sparkDrawIDs.red, sparkDrawIDs.blue, sparkDrawIDs.cyan, sparkDrawIDs.green,
		sparkDrawIDs.yellow, sparkDrawIDs.violet, sparkDrawIDs.white, sparkDrawIDs.deathBall,
	}
	var palette [19]*uint32
	for i := range palette[:18] {
		palette[i] = memmap.PtrUint32(0x5D4594, effectPaletteStartOffset_715088+4*uintptr(i))
	}
	palette[2] = (*uint32)(&legacyWords.effectYellowColor_715090)
	palette[3] = (*uint32)(&legacyWords.effectBlueColor_715094)
	palette[4] = (*uint32)(&legacyWords.effectLightBlueColor_715098)
	palette[10] = (*uint32)(&legacyWords.effectPaleYellowColor_7150B0)
	palette[18] = &clientRenderColors.white
	for _, slot := range palette {
		saved := *slot
		t.Cleanup(func() { *slot = saved })
	}
	whiteSparkType := memmap.PtrUint32(0x5D4594, whiteSparkTypeOffset_71512C)
	savedType, savedFactory := *whiteSparkType, game3EffectsFactory
	t.Cleanup(func() {
		*whiteSparkType = savedType
		game3EffectsFactory = savedFactory
	})
	state, free := noxrender.NewRenderData()
	t.Cleanup(free)

	var events, mismatches int
	for i, tc := range cases {
		for j, slot := range palette {
			*slot = tc.Palette[j]
		}
		*whiteSparkType = 0
		if tc.Cached {
			*whiteSparkType = 73
		}
		state.SetColor2Packed(0xdefea5ed)
		source := &client.Drawable{
			WorldPosition:     image.Pt(tc.Position[0], tc.Position[1]),
			PreviousPositionX: uint32(tc.Position[0] - 7), PreviousPositionY: uint32(tc.Position[1] + 3),
			Elevation: tc.Z, SpriteZOffset: uint16(tc.SpriteZ),
			VerticalSpeed: int8(tc.Velocity), AngleOrIdleState: byte(tc.Direction),
		}
		spark := source.UnionSpark()
		spark.PositionXFixed12, spark.PositionYFixed12 = tc.Fixed[0], tc.Fixed[1]
		spark.Speed, spark.StartFrame, spark.ExpireFrame = tc.Speed, tc.Start, tc.Expire
		viewport := &noxrender.Viewport{
			Screen: image.Rect(tc.Viewport[0], tc.Viewport[1], tc.Viewport[2], tc.Viewport[3]),
			World:  image.Rectangle{Min: image.Pt(tc.Viewport[4], tc.Viewport[5])},
		}
		var replacement *client.Drawable
		frame := tc.Frame
		render := &movingSparkTraceRender{state: state}
		services := game3EffectServices{
			render: render,
			frame:  func() uint32 { return frame },
			update: func(drawable *client.Drawable, pos image.Point) {
				render.emit(1, int64(pos.X), int64(pos.Y), int64(drawable.Elevation), int64(drawable.VerticalSpeed))
				drawable.PreviousPositionX = uint32(drawable.WorldPosition.X)
				drawable.PreviousPositionY = uint32(drawable.WorldPosition.Y)
				if pos.X < 0 || pos.Y < 0 || pos.X >= client.DrawableWorldLimit || pos.Y >= client.DrawableWorldLimit {
					pos = image.Pt(50, 50)
				}
				drawable.WorldPosition = pos
			},
			deleteSelf: func(drawable *client.Drawable) {
				render.emit(4, int64(drawable.WorldPosition.X), int64(drawable.WorldPosition.Y), int64(drawable.Elevation), int64(drawable.VerticalSpeed))
			},
			typeID: func(name string) uint32 {
				if name != "WhiteSpark" {
					t.Fatalf("looked up %q, want WhiteSpark", name)
				}
				render.emit(5)
				return 73
			},
			load: func(typeID uint32, pos image.Point) *client.Drawable {
				render.emit(6, int64(typeID), int64(pos.X), int64(pos.Y))
				if tc.PoolFull {
					return nil
				}
				replacement = &client.Drawable{WorldPosition: pos}
				return replacement
			},
		}
		game3EffectsFactory = func() game3EffectServices { return services }
		var result int32
		if tc.Mode < len(callbacks) {
			source.DrawFuncPtr = callbacks[tc.Mode]
			result = int32(source.CallDraw(viewport))
		} else {
			result = drawBlueRainSpark_4B7060(viewport, source, services, func(minimum, maximum int32) int32 {
				render.emit(7, int64(minimum), int64(maximum))
				switch [2]int32{minimum, maximum} {
				case [2]int32{0, 255}:
					return 41
				case [2]int32{1, 1611}:
					return 1200
				case [2]int32{10, 96}:
					frame += 3
					return 30
				case [2]int32{5, 15}:
					return 12
				case [2]int32{0, 8}:
					return 7
				default:
					t.Fatalf("unexpected random range %d..%d", minimum, maximum)
					return 0
				}
			}, func(drawable *client.Drawable) {
				if drawable != replacement {
					t.Fatal("activated the wrong rain spark")
				}
				render.emit(8)
			})
		}
		final := [11]int64{
			int64(source.WorldPosition.X), int64(source.WorldPosition.Y),
			int64(int32(source.PreviousPositionX)), int64(int32(source.PreviousPositionY)), int64(source.Elevation), int64(source.VerticalSpeed),
			int64(spark.PositionXFixed12), int64(spark.PositionYFixed12), int64(state.Color2Packed()), int64(frame), int64(*whiteSparkType),
		}
		var spawned [11]int64
		if replacement != nil {
			payload := replacement.UnionSpark()
			spawned = [11]int64{
				int64(replacement.WorldPosition.X), int64(replacement.WorldPosition.Y), int64(replacement.Elevation),
				int64(replacement.SpriteZOffset), int64(replacement.VerticalSpeed), int64(replacement.AngleOrIdleState),
				int64(payload.PositionXFixed12), int64(payload.PositionYFixed12), int64(payload.Speed), int64(payload.StartFrame), int64(payload.ExpireFrame),
			}
		}
		if result != tc.Result || final != tc.Final || spawned != tc.Replacement || !slices.Equal(render.trace, tc.Events) {
			mismatches++
			if mismatches <= 5 {
				t.Errorf("case %d mode %d got result %d trace %v state %v replacement %v, want %d %v %v %v",
					i, tc.Mode, result, render.trace, final, spawned, tc.Result, tc.Events, tc.Final, tc.Replacement)
			}
		}
		events += len(tc.Events)
	}
	t.Logf("%d original moving spark calls and %d service events, %d mismatches", len(cases), events, mismatches)
}

func TestMovingSparkPreservesInvalidLifetimeProtection(t *testing.T) {
	drawable := &client.Drawable{WorldPosition: image.Pt(50, 50)}
	effect := drawable.UnionSpark()
	effect.StartFrame, effect.ExpireFrame = 5, 5
	deleted := false
	services := game3EffectServices{
		frame: func() uint32 { return 4 },
		deleteSelf: func(got *client.Drawable) {
			deleted = got == drawable
		},
	}
	viewport := &noxrender.Viewport{Screen: image.Rect(0, 0, 100, 100)}
	if got := drawSparkLifetime_4B6880(viewport, drawable, 0, 0, services); got != 0 || !deleted {
		t.Fatalf("invalid-duration result = %d, deleted = %t", got, deleted)
	}
}
