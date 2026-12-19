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

// The reference calls GAME.EXE 004CD8D0 repeatedly with the same type cache.
// It executes the original Other RNG and observes lookup and pool services.
func TestOriginalTeleportWake(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_TELEPORT_WAKE")
	if path == "" {
		path = "testdata/teleport_wake_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Position, FinalPosition     [2]int32
		Type, Resolve, FinalType    int
		Change, Fail, RNG, FinalRNG int
		Frame, FinalFrame           uint32
		Events                      [][]int64
	}
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) < 12 {
		t.Fatalf("invalid original TeleportWake trace %s: %v", path, err)
	}

	var differences, lookups, rolls, attempts, activations int
	for index, tc := range cases {
		wake := client.Drawable{WorldPosition: image.Pt(int(tc.Position[0]), int(tc.Position[1]))}
		cache, frame := tc.Type, tc.Frame
		rng := prand.New(tc.RNG)
		var events [][]int64
		step, jitter := 0, 0
		move := func(dx, dy int32) {
			pos := wake.Pos()
			wake.SetPos(image.Pt(int(int32(pos.X)+dx), int(int32(pos.Y)+dy)))
		}
		runtime := projectileSparkRuntime{
			projectileTrailRuntime: projectileTrailRuntime{
				typeID: func(name string) int {
					if name != "BlueSpark" {
						t.Fatalf("case %d looked up %q", index, name)
					}
					events = append(events, []int64{1, int64(tc.Resolve)})
					lookups++
					if tc.Change&1 != 0 {
						move(15, -7)
					}
					return tc.Resolve
				},
				spawn: func(typ int, pos image.Point) *client.Drawable {
					attempts++
					ok := tc.Fail&(1<<step) == 0
					events = append(events, []int64{3, int64(typ), int64(pos.X), int64(pos.Y), int64(bool2int(ok))})
					if !ok {
						return nil
					}
					if tc.Change&8 != 0 {
						pos = image.Pt(int(int32(pos.X)+4), int(int32(pos.Y)-6))
					}
					return &client.Drawable{
						WorldPosition: pos, Elevation: 99, SpriteZOffset: 0x1234,
						VerticalSpeed: -7, AngleOrIdleState: 0x77, InventoryCopyTail: 0xcafed007,
					}
				},
				activate: func(dr *client.Drawable) {
					pos, spark := dr.Pos(), dr.UnionSpark()
					events = append(events, []int64{
						4, int64(pos.X), int64(pos.Y), int64(spark.PositionXFixed12), int64(spark.PositionYFixed12),
						int64(spark.Speed), int64(spark.StartFrame), int64(spark.ExpireFrame), int64(dr.InventoryCopyTail),
						int64(dr.Elevation), int64(dr.SpriteZOffset), int64(uint8(dr.VerticalSpeed)), int64(dr.AngleOrIdleState),
					})
					activations++
				},
			},
			random: func(lo, hi int) int {
				value := rng.Int(lo, hi)
				events = append(events, []int64{2, int64(lo), int64(hi), int64(value)})
				rolls++
				if lo == -5 && hi == 5 && tc.Change&2 != 0 {
					if jitter == 0 {
						move(3, -4)
					} else {
						move(-17, 9)
						cache += 11
					}
					jitter++
				}
				if lo == 10 && hi == 32 && tc.Change&4 != 0 {
					frame += 7
				}
				return value
			},
			frame: func() uint32 { return frame },
		}
		for step = range 3 {
			jitter = 0
			frame = tc.Frame + uint32(step)*3
			result := updateTeleportWakeDrawable4CD8D0(&wake, &cache, runtime)
			events = append(events, []int64{5, int64(result)})
		}
		pos := [2]int32{int32(wake.Pos().X), int32(wake.Pos().Y)}
		if !slices.EqualFunc(events, tc.Events, slices.Equal) || cache != tc.FinalType ||
			pos != tc.FinalPosition || frame != tc.FinalFrame || rng.Index() != tc.FinalRNG {
			differences++
			if differences <= 6 {
				offset := 0
				for offset < min(len(events), len(tc.Events)) && slices.Equal(events[offset], tc.Events[offset]) {
					offset++
				}
				t.Logf("case %d event %d got %v want %v, type %d/%d, frame %d/%d, RNG %d/%d",
					index, offset, events[offset:min(offset+1, len(events))], tc.Events[offset:min(offset+1, len(tc.Events))],
					cache, tc.FinalType, frame, tc.FinalFrame, rng.Index(), tc.FinalRNG)
			}
		}
	}
	t.Logf("original TeleportWake cases=%d lookups=%d RNG rolls=%d attempts=%d activations=%d differences=%d",
		len(cases), lookups, rolls, attempts, activations, differences)
	if differences != 0 {
		t.Fail()
	}
}
