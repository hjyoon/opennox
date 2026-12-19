package opennox

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/prand"

	"github.com/opennox/opennox/v1/client"
)

// The reference runs all five Fireball entries in GAME.EXE, with the original
// direction calculation and Other RNG. It observes the pause, type and pool
// services and checks the order of the calls and the spark payloads.
func TestOriginalFireballSparks(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_FIREBALL_SPARKS")
	if path == "" {
		path = "testdata/fireball_sparks_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Powers, Position, Previous, FinalPrevious [2]int32
		RNG, FinalRNG, Guard, Change              int
		Type, Resolve, FinalType                  int
		Frame, Fail                               uint32
		Events                                    [][]int64
	}
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) < 37 {
		t.Fatalf("invalid original Fireball trace %s: %v", path, err)
	}

	var differences, attempts, activations, rolls int
	for index, tc := range cases {
		ball := client.Drawable{
			WorldPosition:     image.Pt(int(tc.Position[0]), int(tc.Position[1])),
			PreviousPositionX: uint32(tc.Previous[0]),
			PreviousPositionY: uint32(tc.Previous[1]),
		}
		if tc.Guard == 2 {
			ball.FadingFromSight = 0x80000000
		}
		cache, frame := tc.Type, tc.Frame
		rng := prand.New(tc.RNG)
		var events [][]int64
		slot := 0
		movePrevious := func(dx, dy int32) {
			ball.PreviousPositionX += uint32(dx)
			ball.PreviousPositionY += uint32(dy)
		}
		hooks := fireballDrawableHooks4CCEA0{
			paused: func() bool {
				paused := tc.Guard == 1
				events = append(events, []int64{1, int64(bool2int(paused))})
				return paused
			},
			direction: func(vec image.Point) int {
				angle := fireballTrailDirection_4CCFCB(vec)
				events = append(events, []int64{5, int64(vec.X), int64(vec.Y), int64(angle)})
				return angle
			},
		}
		hooks.typeID = func(name string) int {
			if name != "Spark" {
				t.Fatalf("case %d looked up %q", index, name)
			}
			events = append(events, []int64{2, int64(tc.Resolve)})
			return tc.Resolve
		}
		hooks.random = func(lo, hi int) int {
			value := rng.Int(lo, hi)
			events = append(events, []int64{3, int64(lo), int64(hi), int64(value)})
			rolls++
			if lo == 0 && hi == 100 {
				if tc.Change&1 != 0 {
					movePrevious(2, -1)
				}
				if tc.Change&4 != 0 {
					cache++
				}
			}
			if lo == 30 && hi == 45 && tc.Change&2 != 0 {
				frame += 5
			}
			return value
		}
		hooks.frame = func() uint32 { return frame }
		hooks.spawn = func(typ int, pos image.Point) *client.Drawable {
			slot++
			attempts++
			allocated := slot
			if tc.Fail&(1<<(slot-1)) != 0 {
				allocated = 0
			}
			events = append(events, []int64{4, int64(typ), int64(pos.X), int64(pos.Y), int64(allocated)})
			if allocated == 0 {
				return nil
			}
			return &client.Drawable{
				WorldPosition: pos, Elevation: 99, SpriteZOffset: 0x123,
				VerticalSpeed: -7, AngleOrIdleState: 0x77, InventoryCopyTail: 0xab012345,
			}
		}
		hooks.activate = func(dr *client.Drawable) {
			pos, spark := dr.Pos(), dr.UnionSpark()
			events = append(events, []int64{
				6, int64(slot), int64(pos.X), int64(pos.Y), int64(spark.PositionXFixed12), int64(spark.PositionYFixed12),
				int64(spark.Speed), int64(spark.StartFrame), int64(spark.ExpireFrame), int64(dr.InventoryCopyTail),
				int64(dr.Elevation), int64(dr.SpriteZOffset), int64(uint8(dr.VerticalSpeed)), int64(dr.AngleOrIdleState),
			})
			activations++
			if tc.Change&8 != 0 {
				movePrevious(-3, 2)
			}
		}

		for tick, power := range tc.Powers {
			frame = tc.Frame + 4*uint32(tick)
			result := updateFireballDrawable4CCE70(&ball, int(power), &cache, hooks)
			events = append(events, []int64{7, int64(power), int64(result)})
		}
		previous := [2]int32{int32(ball.PreviousPositionX), int32(ball.PreviousPositionY)}
		if !slices.EqualFunc(events, tc.Events, slices.Equal) || rng.Index() != tc.FinalRNG ||
			cache != tc.FinalType || previous != tc.FinalPrevious {
			differences++
			if differences <= 6 {
				offset := 0
				for offset < min(len(events), len(tc.Events)) && slices.Equal(events[offset], tc.Events[offset]) {
					offset++
				}
				t.Logf("case %d event %d got %v want %v, cache %d/%d, RNG %d/%d, previous %v/%v",
					index, offset, events[offset:min(offset+1, len(events))], tc.Events[offset:min(offset+1, len(tc.Events))],
					cache, tc.FinalType, rng.Index(), tc.FinalRNG, previous, tc.FinalPrevious)
			}
		}
	}
	t.Logf("original Fireball cases=%d, RNG rolls=%d, allocation attempts=%d, activations=%d, differences=%d",
		len(cases), rolls, attempts, activations, differences)
	if differences != 0 {
		t.Fail()
	}
}
