package opennox

import (
	"encoding/binary"
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/prand"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// The reference runs the three original ray updates, their common Charm
// helper, the Other RNG and the full-width network code selectors.
func TestOriginalRayOrbs(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_RAY_ORBS")
	if path == "" {
		path = "testdata/ray_orbs_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Kind, Network, Type, Resolve, FinalType int
		Change, Fail, Missing, RNG, FinalRNG    int
		Viewport                                [10]int32
		Source, Target                          [2]int32
		Codes                                   [2]uint32
		Elevation                               uint16
		Events                                  [][]int64
	}
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) < 18 {
		t.Fatalf("invalid original ray orb trace %s: %v", path, err)
	}

	names := [...]string{"CharmOrb", "HealOrb", "DrainManaOrb"}
	var differences, lookups, rolls, resolutions, attempts, successes int
	for index, tc := range cases {
		ray := client.Drawable{Elevation: tc.Elevation}
		state := ray.UnionRay()
		source := client.Drawable{WorldPosition: image.Pt(int(tc.Source[0]), int(tc.Source[1]))}
		target := client.Drawable{WorldPosition: image.Pt(int(tc.Target[0]), int(tc.Target[1]))}
		objects := [...]*client.Drawable{&source, &target}
		state.UsesNetCodes = byte(tc.Network)
		endpoint := func(x, y uint16) uint32 { return uint32(x) | uint32(y)<<16 }
		if tc.Network != 0 {
			binary.LittleEndian.PutUint32(state.SourceEndpoint[:], tc.Codes[0])
			binary.LittleEndian.PutUint32(state.TargetEndpoint[:], tc.Codes[1])
		} else {
			binary.LittleEndian.PutUint32(state.SourceEndpoint[:], endpoint(uint16(tc.Source[0]), uint16(tc.Source[1])))
			binary.LittleEndian.PutUint32(state.TargetEndpoint[:], endpoint(uint16(tc.Target[0]), uint16(tc.Target[1])))
		}
		v := tc.Viewport
		vp := &noxrender.Viewport{
			Screen: image.Rectangle{Min: image.Pt(int(v[0]), int(v[1])), Max: image.Pt(int(v[2]), int(v[3]))},
			World:  image.Rectangle{Min: image.Pt(int(v[4]), int(v[5])), Max: image.Pt(int(v[6]), int(v[7]))},
			Size:   image.Pt(int(v[8]), int(v[9])),
		}
		cache := tc.Type
		rng := prand.New(tc.RNG)
		var events [][]int64
		var allocated []*client.Drawable
		var active *client.Drawable
		attempt, jitter := 0, 0
		moveEndpoints := func(dx, dy int32) {
			if tc.Network != 0 {
				source.SetPos(image.Pt(int(int32(source.Pos().X)+dx), int(int32(source.Pos().Y)+dy)))
				target.SetPos(image.Pt(int(int32(target.Pos().X)-2*dx), int(int32(target.Pos().Y)-2*dy)))
			} else {
				sx, sy := binary.LittleEndian.Uint16(state.SourceEndpoint[:]), binary.LittleEndian.Uint16(state.SourceEndpoint[2:])
				tx, ty := binary.LittleEndian.Uint16(state.TargetEndpoint[:]), binary.LittleEndian.Uint16(state.TargetEndpoint[2:])
				binary.LittleEndian.PutUint32(state.SourceEndpoint[:], endpoint(sx+uint16(dx), sy+uint16(dy)))
				binary.LittleEndian.PutUint32(state.TargetEndpoint[:], endpoint(tx-2*uint16(dx), ty-2*uint16(dy)))
			}
		}
		payload := func(dr *client.Drawable) []int64 {
			effect := dr.UnionEffect()
			return []int64{int64(effect.WordAt1B0), int64(effect.WordAt1B4), int64(effect.WordAt1B8),
				int64(effect.WordAt1BC), int64(effect.WordAt1C0), int64(dr.InventoryCopyTail)}
		}
		runtime := rayOrbRuntime{
			typeID: func(name string) int {
				if name != names[tc.Kind] {
					t.Fatalf("case %d looked up %q, want %q", index, name, names[tc.Kind])
				}
				events = append(events, []int64{1, int64(tc.Resolve)})
				lookups++
				return tc.Resolve
			},
			random: func(lo, hi int) int {
				value := rng.Int(lo, hi)
				event := []int64{2, int64(lo), int64(hi), int64(value)}
				if lo == 6 && hi == 12 || lo == 3 && hi == 10 {
					event = append(event, payload(active)...)
				}
				events = append(events, event)
				rolls++
				if lo == 0 && hi == 100 {
					jitter = 0
					if tc.Change&2 != 0 {
						cache += 3
					}
				}
				if lo == -20 && hi == 20 {
					if tc.Change&1 != 0 {
						if jitter == 0 {
							moveEndpoints(7, -9)
						} else {
							moveEndpoints(-23, 17)
						}
					}
					if tc.Change&2 != 0 {
						cache += 5
					}
					jitter++
				}
				if lo == 3 && hi == 10 && tc.Change&4 != 0 {
					active.UnionGlowOrb().RadiusAndFade ^= 0x15af1800
				}
				return value
			},
			byCode: func(code uint32) *client.Drawable {
				i := slices.Index(tc.Codes[:], code)
				if i < 0 {
					t.Fatalf("case %d used code %#x; want one of %x", index, code, tc.Codes)
				}
				found := tc.Missing&(1<<i) == 0
				events = append(events, []int64{3, int64(code), int64(bool2int(found))})
				resolutions++
				if !found {
					return nil
				}
				return objects[i]
			},
			spawn: func(typ int, pos image.Point) *client.Drawable {
				attempt++
				attempts++
				ok := tc.Fail&(1<<(attempt-1)) == 0
				events = append(events, []int64{4, int64(typ), int64(pos.X), int64(pos.Y), int64(bool2int(ok))})
				if !ok {
					active = nil
					return nil
				}
				active = &client.Drawable{WorldPosition: pos, InventoryCopyTail: 0xa25f77c9}
				effect := active.UnionEffect()
				effect.WordAt1B0, effect.WordAt1B4, effect.WordAt1B8 = 0x12345678, 0x99887766, 0x44556677
				effect.WordAt1BC, effect.WordAt1C0 = 0x8899aabb, 0xcafebabe
				allocated = append(allocated, active)
				successes++
				return active
			},
		}
		for range 2 {
			allocated = allocated[:0]
			var result int
			switch tc.Kind {
			case 0:
				result = updateCharmRay4CD400(vp, &ray, &cache, runtime)
			case 1, 2:
				result = updateDrainHealRay4CD450(vp, &ray, names[tc.Kind], &cache, runtime)
			default:
				t.Fatalf("case %d has unknown ray kind %d", index, tc.Kind)
			}
			events = append(events, []int64{5, int64(result)})
			for _, dr := range allocated {
				pos := dr.Pos()
				events = append(events, append([]int64{6, int64(pos.X), int64(pos.Y)}, payload(dr)...))
			}
		}
		if !slices.EqualFunc(events, tc.Events, slices.Equal) || cache != tc.FinalType || rng.Index() != tc.FinalRNG {
			differences++
			if differences <= 6 {
				offset := 0
				for offset < min(len(events), len(tc.Events)) && slices.Equal(events[offset], tc.Events[offset]) {
					offset++
				}
				t.Logf("case %d kind %d event %d got %v want %v, type %d/%d, RNG %d/%d",
					index, tc.Kind, offset, events[offset:min(offset+1, len(events))], tc.Events[offset:min(offset+1, len(tc.Events))],
					cache, tc.FinalType, rng.Index(), tc.FinalRNG)
			}
		}
	}
	t.Logf("original ray orb cases=%d lookups=%d RNG rolls=%d netcode resolutions=%d attempts=%d successful=%d differences=%d",
		len(cases), lookups, rolls, resolutions, attempts, successes, differences)
	if differences != 0 {
		t.Fail()
	}
}
