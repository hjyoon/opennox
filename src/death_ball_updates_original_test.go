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

// The reference runs both DeathBall spark entries, the charge callback and
// the traveling-orb initializer in GAME.EXE. It observes the type lookup and
// pool services and uses the original Other RNG for every roll.
func TestOriginalDeathBallUpdates(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_DEATH_BALL_UPDATES")
	if path == "" {
		path = "testdata/death_ball_updates_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Kind, Change, RNG, FinalRNG, Result int
		Frame, Fail                         uint32
		Types, FinalTypes                   [2]int
		Position, FinalPosition             [2]int32
		Events                              [][]int64
	}
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) < 24 {
		t.Fatalf("invalid original DeathBall update trace %s: %v", path, err)
	}

	var attempts, activations, differences, positionDifferences, activationDifferences int
	for index, tc := range cases {
		source := client.Drawable{WorldPosition: image.Pt(int(tc.Position[0]), int(tc.Position[1]))}
		frame, cache := tc.Frame, tc.Types
		rng := prand.New(tc.RNG)
		slot := 0
		var events [][]int64
		move := func(dx, dy int32) {
			source.SetPos(image.Pt(int(int32(source.Pos().X)+dx), int(int32(source.Pos().Y)+dy)))
		}
		hooks := projectileSparkRuntime{
			projectileTrailRuntime: projectileTrailRuntime{
				typeID: func(name string) int {
					expected, id := "DeathBallSpark", 51
					if tc.Kind == 2 {
						expected, id = "CharmOrb", 50
					}
					if name != expected {
						t.Fatalf("case %d looked up %q, want %q", index, name, expected)
					}
					events = append(events, []int64{1, int64(id)})
					if tc.Change == 4 {
						move(11, -17)
					}
					return id
				},
				spawn: func(typ int, pos image.Point) *client.Drawable {
					slot++
					allocated := slot
					if tc.Fail&(1<<(slot-1)) != 0 {
						allocated = 0
					}
					events = append(events, []int64{3, int64(typ), int64(pos.X), int64(pos.Y), int64(allocated)})
					if tc.Change == 3 {
						move(3, -5)
					}
					if allocated == 0 {
						return nil
					}
					drawable := &client.Drawable{
						WorldPosition: pos, Elevation: 99, SpriteZOffset: 0x1234, VerticalSpeed: -7, AngleOrIdleState: 0x77,
					}
					effect := drawable.UnionEffect()
					effect.WordAt1B0, effect.WordAt1B4, effect.WordAt1B8 = 0x12345678, 0x99887766, 0x44556677
					effect.WordAt1BC, effect.WordAt1C0 = 0x8899aabb, 0xcafebabe
					return drawable
				},
				activate: func(dr *client.Drawable) {
					pos, effect := dr.Pos(), dr.UnionEffect()
					events = append(events, []int64{
						4, int64(slot), int64(pos.X), int64(pos.Y), int64(effect.WordAt1B0), int64(effect.WordAt1B4),
						int64(effect.WordAt1B8), int64(effect.WordAt1BC), int64(effect.WordAt1C0),
						int64(dr.Elevation), int64(dr.SpriteZOffset), int64(uint8(dr.VerticalSpeed)), int64(dr.AngleOrIdleState),
					})
					if tc.Change == 1 {
						move(29, -14)
					}
				},
			},
			random: func(lo, hi int) int {
				value := rng.Int(lo, hi)
				events = append(events, []int64{2, int64(lo), int64(hi), int64(value)})
				if tc.Change == 2 {
					if lo == 10 && hi == 40 {
						frame += 5
					} else if lo == 2 && hi == 8 && tc.Kind == 2 {
						move(-6, 7)
					}
				}
				return value
			},
			frame: func() uint32 { return frame },
		}
		var result int
		if tc.Kind == 2 {
			result = updateDeathBallCharge4CE0C0(&source, &cache[1], hooks)
		} else {
			result = updateDeathBallSparks4CDF80(&source, 3-tc.Kind*2, &cache[0], hooks)
		}
		eventKind := func(events [][]int64, kind int64) [][]int64 {
			var found [][]int64
			for _, event := range events {
				if event[0] == kind {
					found = append(found, event)
				}
			}
			return found
		}
		wantSpawns, wantActivations := eventKind(tc.Events, 3), eventKind(tc.Events, 4)
		attempts += len(wantSpawns)
		activations += len(wantActivations)
		if !slices.EqualFunc(eventKind(events, 3), wantSpawns, func(a, b []int64) bool { return slices.Equal(a[2:], b[2:]) }) {
			positionDifferences++
		}
		if !slices.EqualFunc(eventKind(events, 4), wantActivations, slices.Equal) {
			activationDifferences++
		}
		finalPosition := [2]int32{int32(source.Pos().X), int32(source.Pos().Y)}
		if !slices.EqualFunc(events, tc.Events, slices.Equal) || rng.Index() != tc.FinalRNG ||
			cache != tc.FinalTypes || finalPosition != tc.FinalPosition || result != tc.Result {
			differences++
			if differences <= 6 {
				offset := 0
				for offset < min(len(events), len(tc.Events)) && slices.Equal(events[offset], tc.Events[offset]) {
					offset++
				}
				t.Logf("case %d kind=%d change=%d event %d got %v want %v cache=%v/%v",
					index, tc.Kind, tc.Change, offset, events[offset:min(offset+1, len(events))],
					tc.Events[offset:min(offset+1, len(tc.Events))], cache, tc.FinalTypes)
			}
		}
	}
	t.Logf("original DeathBall cases=%d, allocation attempts=%d, activations=%d, differences=%d (%d spawn position traces, %d activation traces)",
		len(cases), attempts, activations, differences, positionDifferences, activationDifferences)
	if differences != 0 {
		t.Fail()
	}
}
