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

// GAME.EXE runs the charge and orb initializer with cold and warm caches.
// The reference exercises live source, type and frame reads between services.
func TestOriginalManaBombCache(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_MANA_BOMB_CACHE")
	if path == "" {
		path = "testdata/mana_bomb_cache_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Kind, Radius, Change, RNG, FinalRNG int
		Frame, Age, Fail, FinalFrame        uint32
		Position, FinalPosition             [2]int32
		Types, Resolve, FinalTypes          [2]int
		Route                               [4]uint16
		Direction                           uint16
		Reverse, Fade                       byte
		Events                              [][]int64
	}
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) < 14 {
		t.Fatalf("invalid original Mana Bomb cache trace %s: %v", path, err)
	}

	var differences, lookups, rolls, attempts, activations int
	for index, tc := range cases {
		source := client.Drawable{WorldPosition: image.Pt(int(tc.Position[0]), int(tc.Position[1]))}
		types := manaBombProjectileTypes{orb_7482A0: tc.Types[0], violetSpark_7482A4: tc.Types[1]}
		frame := tc.Frame
		rng := prand.New(tc.RNG)
		route := tc.Route
		var current *client.Drawable
		var events [][]int64
		attempt := 0
		move := func(dx, dy int32) {
			pos := source.Pos()
			source.SetPos(image.Pt(int(int32(pos.X)+dx), int(int32(pos.Y)+dy)))
		}
		hooks := manaBombDrawableHooks4CCAC0{
			radius: func() int {
				events = append(events, []int64{1, int64(tc.Radius)})
				return tc.Radius
			},
		}
		hooks.typeID = func(name string) int {
			typeIndex := slices.Index([]string{"ManaBombOrb", "VioletSpark"}, name)
			if typeIndex < 0 {
				t.Fatalf("case %d looked up %q", index, name)
			}
			id := tc.Resolve[typeIndex]
			events = append(events, []int64{2, int64(typeIndex), int64(id), int64(types.orb_7482A0), int64(types.violetSpark_7482A4)})
			lookups++
			return id
		}
		hooks.random = func(lo, hi int) int {
			value := rng.Int(lo, hi)
			events = append(events, []int64{3, int64(lo), int64(hi), int64(value)})
			rolls++
			if lo == 0 && hi == 255 && tc.Change&1 != 0 {
				move(7, -5)
				types.violetSpark_7482A4++
			}
			if lo == 10 && hi == 30 && tc.Change&4 != 0 {
				frame += 2
			}
			if lo == 3 && hi == 10 && tc.Change&4 != 0 {
				current.UnionManaBombOrb().RadiusAndFade ^= 0x55000000
			}
			return value
		}
		hooks.frame = func() uint32 { return frame }
		hooks.spawn = func(typ int, pos image.Point) *client.Drawable {
			attempt++
			attempts++
			ok := tc.Fail&(1<<(attempt-1)) == 0
			events = append(events, []int64{4, int64(typ), int64(pos.X), int64(pos.Y), int64(bool2int(ok))})
			if tc.Change&2 != 0 {
				switch {
				case tc.Kind == 1:
					route = [4]uint16{25, 72, 900, 1230}
				case attempt > 20:
					types.orb_7482A0 += 7
					move(-13, 29)
				default:
					pos = image.Pt(int(int32(pos.X)+2), int(int32(pos.Y)-3))
				}
			}
			if !ok {
				current = nil
				return nil
			}
			current = &client.Drawable{
				WorldPosition: pos, Elevation: 99, SpriteZOffset: 0x123, VerticalSpeed: -7,
				AngleOrIdleState: 0x77, InventoryCopyTail: 0xb38765fe, EffectDirectionWord: 0x73deac12,
			}
			effect := current.UnionEffect()
			effect.WordAt1B0, effect.WordAt1B4, effect.WordAt1B8 = 0x12345678, 0x99887766, 0x44556677
			effect.WordAt1BC, effect.WordAt1C0 = 0x8899aabb, 0xcafebabe
			return current
		}
		hooks.activate = func(dr *client.Drawable) {
			if dr != current {
				t.Fatalf("case %d activated another drawable", index)
			}
			activations++
			pos, effect := dr.Pos(), dr.UnionEffect()
			var callback int64
			if dr.ClientUpdateFuncPtr == legacy.Get_sub_4CA720() {
				callback = 0x4ca720
			}
			events = append(events, []int64{
				5, int64(pos.X), int64(pos.Y), int64(effect.WordAt1B0), int64(effect.WordAt1B4),
				int64(effect.WordAt1B8), int64(effect.WordAt1BC), int64(effect.WordAt1C0), int64(dr.InventoryCopyTail),
				int64(dr.Elevation), int64(dr.SpriteZOffset), int64(uint8(dr.VerticalSpeed)), int64(dr.AngleOrIdleState),
				callback, int64(dr.EffectDirectionWord),
			})
		}
		switch tc.Kind {
		case 0:
			for tick := range 2 {
				attempt = 0
				frame = tc.Frame + 2*uint32(tick)
				source.LastActivationFrame = frame - tc.Age
				result := updateManaBombCharge4CCAC0(&source, &types, hooks)
				events = append(events, []int64{6, int64(result)})
			}
		case 1:
			spawnManaBombOrb_499520(2, &route, tc.Direction, tc.Reverse, tc.Fade, hooks.projectileSparkRuntime)
		default:
			t.Fatalf("case %d has unknown kind %d", index, tc.Kind)
		}
		pos := [2]int32{int32(source.Pos().X), int32(source.Pos().Y)}
		cache := [2]int{types.orb_7482A0, types.violetSpark_7482A4}
		if !slices.EqualFunc(events, tc.Events, slices.Equal) || cache != tc.FinalTypes ||
			pos != tc.FinalPosition || frame != tc.FinalFrame || rng.Index() != tc.FinalRNG {
			differences++
			if differences <= 6 {
				offset := 0
				for offset < min(len(events), len(tc.Events)) && slices.Equal(events[offset], tc.Events[offset]) {
					offset++
				}
				t.Logf("case %d event %d got %v want %v, cache %v/%v, frame %d/%d, RNG %d/%d",
					index, offset, events[offset:min(offset+1, len(events))], tc.Events[offset:min(offset+1, len(tc.Events))],
					cache, tc.FinalTypes, frame, tc.FinalFrame, rng.Index(), tc.FinalRNG)
			}
		}
	}
	t.Logf("original Mana Bomb cases=%d lookups=%d RNG rolls=%d attempts=%d activations=%d differences=%d",
		len(cases), lookups, rolls, attempts, activations, differences)
	if differences != 0 {
		t.Fail()
	}
}
