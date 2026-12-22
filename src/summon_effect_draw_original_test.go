//go:build !server

package opennox

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
)

func TestSummonEffectDrawOriginal4B7D00(t *testing.T) {
	var fixture struct {
		GameExeSHA256, Entry string
		Trig                 [][2]int
		Rows                 []struct {
			Input struct {
				Name, Edit                     string
				X, Y                           int
				Current, Start, Frame, NetCode uint32
				Life                           uint16
				Frames, Delay                  byte
				Blue                           int
			}
			Lookup, Events []string
			Draws          [][4]int
			Sparks         [][6]int
			Alpha          []int
			Restored       [4]int
			Result         int
		}
	}
	data, err := os.ReadFile("testdata/summon_draw_original_4b7d00.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		fixture.Entry != "0x004B7D00" || len(fixture.Trig) != 26 || len(fixture.Rows) != 10 {
		t.Fatal("unexpected original summon drawing reference")
	}
	for _, ref := range fixture.Rows {
		t.Run(ref.Input.Name, func(t *testing.T) {
			in := ref.Input
			anim := summonAnimateDrawData4B7D00{frameCount: in.Frames, frameDelay: in.Delay, animationKind: 2}
			parent := &client.Drawable{
				WorldPosition:       image.Pt(in.X, in.Y),
				AnimationStartFrame: in.Start,
				AnimationFrame:      in.Frame,
				NetCode32:           in.NetCode,
				DrawData:            unsafe.Pointer(&anim),
			}
			child := new(client.Drawable)
			parent.UnionSummon().Child = child
			parent.UnionSummon().Lifetime = in.Life
			now := in.Current
			var lookup, events []string
			var alpha []int
			var sprites [][4]int
			var sparks [][6]int
			hooks := summonEffectDrawHooks4B7D00{
				frame: func() uint32 { return now },
				sparkType: func() uint32 {
					if in.Blue != 0 {
						return uint32(in.Blue)
					}
					lookup = append(lookup, "BlueSpark")
					return 47
				},
				animate: func(dr *client.Drawable) int {
					sprites = append(sprites, [4]int{dr.WorldPosition.X, dr.WorldPosition.Y, int(dr.AnimationFrame), int(anim.animationKind)})
					if in.Edit == "animate" {
						if len(sprites) == 1 {
							dr.WorldPosition = image.Pt(511, 622)
							dr.AnimationFrame = 71
							dr.AnimationStartFrame = in.Current - 1
							parent.UnionSummon().Lifetime = 11
							now = in.Current + 5
						} else {
							now++
						}
					}
					return 1
				},
				enableAlpha: func(enabled bool) {
					if enabled {
						events = append(events, "enable")
						if in.Edit == "enable" {
							now++
						}
					} else {
						events = append(events, "disable")
					}
				},
				setAlpha: func(value byte) {
					events = append(events, "alpha")
					alpha = append(alpha, int(value))
				},
				drawChild: func(dr *client.Drawable) int {
					if dr != child {
						t.Fatal("wrong child passed to the drawable callback")
					}
					events = append(events, "child")
					return 1
				},
				pointSpark: func(typ uint32, pos image.Point) {
					sparks = append(sparks, [6]int{int(typ), 50, 1000, 30, pos.X, pos.Y})
				},
				trig: func(i int) image.Point {
					return image.Pt(fixture.Trig[i][0], fixture.Trig[i][1])
				},
				deleteChild: func(dr *client.Drawable) {
					if dr != child {
						t.Fatal("wrong child freed")
					}
					events = append(events, "free-child")
				},
				deleteSelf: func(dr *client.Drawable) {
					if dr != parent {
						t.Fatal("wrong parent freed")
					}
					events = append(events, "free-parent")
				},
			}
			result := drawSummonEffect4B7D00(parent, hooks)
			if result != ref.Result || !slices.Equal(events, ref.Events) || !slices.Equal(alpha, ref.Alpha) {
				t.Errorf("result/events/alpha = %d/%v/%v, want %d/%v/%v", result, events, alpha, ref.Result, ref.Events, ref.Alpha)
			}
			if !slices.Equal(lookup, ref.Lookup) || !slices.Equal(sparks, ref.Sparks) {
				t.Errorf("spark lookups and bursts = %v/%v, want %v/%v", lookup, sparks, ref.Lookup, ref.Sparks)
			}
			if restored := [4]int{parent.WorldPosition.X, parent.WorldPosition.Y, int(parent.AnimationFrame), int(anim.animationKind)}; restored != ref.Restored ||
				!slices.Equal(sprites, ref.Draws) {
				t.Errorf("restored state and drawing samples differ, restored %v, want %v", restored, ref.Restored)
			}
		})
	}
}
