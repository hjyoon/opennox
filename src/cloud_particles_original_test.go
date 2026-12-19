package opennox

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/prand"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy"
)

type originalCloudStep struct {
	Entry         int
	Frame         uint32
	Count, Radius int32
}

// The reference traces 004CE1D0, 004CE360, 004CE200 and 004CE340 in GAME.EXE.
// The native Other RNG runs for ordinary rolls. A bounded distance override
// exercises the low DWORD of the signed product with the direction.
func TestOriginalCloudParticles(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_CLOUD_PARTICLES")
	if path == "" {
		path = "testdata/cloud_particles_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Position, FinalPosition [2]int32
		Types, Resolve          [2]int
		FinalTypes              [2]int
		Move, RNG, FinalRNG     int
		Fail                    uint32
		Steps                   []originalCloudStep
		Events                  [][]int64
	}
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) < 23 {
		t.Fatalf("invalid original cloud trace %s: %v", path, err)
	}

	rise := legacy.Get_sub_4CE340()
	var differences, allocated, allocations, rolls, lookups, rises int
	for index, tc := range cases {
		source := client.Drawable{WorldPosition: image.Pt(int(tc.Position[0]), int(tc.Position[1]))}
		types := cloudParticleTypes{greenPuff_7482DC: tc.Types[0], greenSmoke_7482E0: tc.Types[1]}
		rng := prand.New(tc.RNG)
		var current originalCloudStep
		var events [][]int64
		var completed []*client.Drawable
		slots := make(map[*client.Drawable]int)
		slot := 0
		move := func(dx, dy int32) {
			pos := source.Pos()
			source.SetPos(image.Pt(int(int32(pos.X)+dx), int(int32(pos.Y)+dy)))
		}
		recordParticle := func(event int64, dr *client.Drawable, suffix ...int64) {
			hasRiseUpdate := int64(0)
			if dr.SecondaryClientUpdateFuncPtr == rise {
				hasRiseUpdate = 1
			}
			events = append(events, append([]int64{event, int64(slots[dr]), int64(dr.Elevation),
				int64(dr.UnionCloudParticle().RiseStepWord), hasRiseUpdate}, suffix...))
		}
		hooks := cloudDrawableHooks4CE200{
			frame: func() uint32 { return current.Frame },
			typeID: func(name string) int {
				typeIndex := slices.Index([]string{"GreenPuff", "GreenSmoke"}, name)
				if typeIndex < 0 {
					t.Fatalf("case %d looked up %q", index, name)
				}
				id := tc.Resolve[typeIndex]
				events = append(events, []int64{1, int64(typeIndex), int64(id), int64(types.greenPuff_7482DC), int64(types.greenSmoke_7482E0)})
				lookups++
				return id
			},
			random: func(lo, hi int) int {
				value := rng.Int(lo, hi)
				if lo == 0 && int32(hi) == current.Radius {
					if tc.Move&1 != 0 {
						move(-17, 25)
					}
					if hi > 0x60000000 {
						value = 0x60110015
					}
				}
				if lo == 0 && hi == 10 && tc.Move&2 != 0 {
					move(31, -7)
					types.greenPuff_7482DC++
					types.greenSmoke_7482E0 += 7
				}
				events = append(events, []int64{2, int64(lo), int64(hi), int64(value)})
				rolls++
				return value
			},
			spawn: func(typ int, pos image.Point) *client.Drawable {
				slot++
				allocations++
				allocatedSlot := slot
				if tc.Fail&(1<<(slot-1)) != 0 {
					allocatedSlot = 0
				}
				events = append(events, []int64{3, int64(typ), int64(pos.X), int64(pos.Y), int64(allocatedSlot)})
				if allocatedSlot == 0 {
					return nil
				}
				drawable := &client.Drawable{Elevation: 99, SpriteZOffset: 0x123}
				drawable.UnionCloudParticle().RiseStepWord = 0xaabbccdd
				slots[drawable] = slot
				allocated++
				return drawable
			},
			activate: func(dr *client.Drawable) {
				recordParticle(4, dr)
				if tc.Move&4 != 0 {
					move(17, 5)
				}
			},
			riseUpdate: rise,
			decay:      func(dr *client.Drawable, lifetime int) { recordParticle(5, dr, int64(lifetime)) },
			updateList: func(dr *client.Drawable) { recordParticle(6, dr) },
			sightDestroy: func(dr *client.Drawable) {
				recordParticle(7, dr)
				completed = append(completed, dr)
			},
		}
		for _, current = range tc.Steps {
			completed = completed[:0]
			var result int
			switch current.Entry {
			case 0, 1:
				result = updateCloudDrawable4CE1D0(&source, current.Radius, &types, hooks)
			case 2:
				spawnCloudParticles4CE200(&source, current.Count, current.Radius, &types, hooks)
			default:
				t.Fatalf("case %d: unknown cloud entry %d", index, current.Entry)
			}
			events = append(events, []int64{8, int64(current.Entry), int64(result)})
			for _, dr := range completed {
				dr.Elevation = 65534
				for range 2 {
					result := updateCloudParticleRise4CE340(dr)
					recordParticle(9, dr, int64(result))
					rises++
				}
			}
		}
		finalTypes := [2]int{types.greenPuff_7482DC, types.greenSmoke_7482E0}
		finalPosition := [2]int32{int32(source.Pos().X), int32(source.Pos().Y)}
		if !slices.EqualFunc(events, tc.Events, slices.Equal) || rng.Index() != tc.FinalRNG ||
			finalTypes != tc.FinalTypes || finalPosition != tc.FinalPosition {
			differences++
			if differences <= 6 {
				offset := 0
				for offset < min(len(events), len(tc.Events)) && slices.Equal(events[offset], tc.Events[offset]) {
					offset++
				}
				t.Logf("case %d event %d got %v want %v, types %v/%v, RNG %d/%d, position %v/%v",
					index, offset, events[offset:min(offset+1, len(events))], tc.Events[offset:min(offset+1, len(tc.Events))],
					finalTypes, tc.FinalTypes, rng.Index(), tc.FinalRNG, finalPosition, tc.FinalPosition)
			}
		}
	}
	t.Logf("original cloud cases=%d, type lookups=%d, RNG rolls=%d, allocations=%d/%d, rises=%d, differences=%d",
		len(cases), lookups, rolls, allocated, allocations, rises, differences)
	if differences != 0 {
		t.Fail()
	}
}
