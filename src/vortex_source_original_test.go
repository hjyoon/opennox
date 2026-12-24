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

// The reference runs 004CC950, the RGB555 converter and the Other RNG in
// GAME.EXE. It records the initialized bytes visible at each service call.
func TestOriginalVortexSource(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_VORTEX_SOURCE")
	if path == "" {
		path = "testdata/vortex_source_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Position, FinalPosition     [2]int32
		Colors, FinalColors         [2]uint32
		Type, Resolve, FinalType    int
		RNG, FinalRNG, Change, Fail int
		Events                      [][]int64
	}
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) < 48 {
		t.Fatalf("invalid original VortexSource trace %s: %v", path, err)
	}

	var differences, lookups, colors, rolls, attempts, activations, offscreen int
	for index, tc := range cases {
		source := client.Drawable{WorldPosition: image.Pt(int(tc.Position[0]), int(tc.Position[1]))}
		cache := vortexSourceCache{orbType_74829C: tc.Type, glowColor_748294: tc.Colors[0], pointColor_748298: tc.Colors[1]}
		rng := prand.New(tc.RNG)
		var orb *client.Drawable
		var events [][]int64
		var step int
		move := func(dx, dy int32) {
			pos := source.Pos()
			source.SetPos(image.Pt(int(int32(pos.X)+dx), int(int32(pos.Y)+dy)))
		}
		recordOrb := func(event int64, dr *client.Drawable) {
			if dr != orb {
				t.Fatalf("case %d passed another orb to event %d", index, event)
			}
			pos, effect := dr.Pos(), dr.UnionVortex()
			events = append(events, []int64{event, int64(pos.X), int64(pos.Y),
				int64(effect.GlowColor), int64(effect.PointColor), int64(uint32(effect.CenterX)), int64(uint32(effect.CenterY)),
				int64(dr.UnionEffect().WordAt1C0), int64(dr.InventoryCopyTail), int64(dr.Elevation), int64(source.Elevation)})
		}
		hooks := vortexSourceDrawableHooks4CC950{
			typeID: func(name string) int {
				if name != "WhiteVortexOrb" {
					t.Fatalf("case %d looked up %q", index, name)
				}
				events = append(events, []int64{1, int64(tc.Resolve)})
				lookups++
				return tc.Resolve
			},
			color: func(r, g, b int) uint32 {
				if r != g || r != b || (r != 200 && r != 255) {
					t.Fatalf("case %d packed unexpected color %d/%d/%d", index, r, g, b)
				}
				packed := nox_color_rgb_4344A0(r, g, b)
				events = append(events, []int64{2, int64(r), int64(packed)})
				colors++
				return packed
			},
			random: func(lo, hi int) int {
				value := rng.Int(lo, hi)
				var orbit uint32
				if orb != nil {
					orbit = orb.UnionEffect().WordAt1C0
				}
				events = append(events, []int64{3, int64(lo), int64(hi), int64(value), int64(source.Elevation), int64(orbit)})
				rolls++
				if hi == 255 && tc.Change&1 != 0 {
					move(5, -3)
					cache.glowColor_748294++
					cache.pointColor_748298 += 2
					cache.orbType_74829C += 3
				}
				if hi == 100 && tc.Change&4 != 0 {
					move(-29, 57)
					orb.UnionEffect().WordAt1C0 ^= 0xfa09
				}
				return value
			},
			spawn: func(typ int, pos image.Point) *client.Drawable {
				allocated := tc.Fail&(1<<step) == 0
				events = append(events, []int64{4, int64(typ), int64(pos.X), int64(pos.Y), int64(bool2int(allocated))})
				attempts++
				if tc.Change&2 != 0 {
					move(31, -17)
					source.Elevation = 0x99
				}
				if allocated {
					orb = &client.Drawable{WorldPosition: pos, Elevation: 36, InventoryCopyTail: 0xcafeed01}
					effect := orb.UnionVortex()
					effect.GlowColor, effect.PointColor = 0xaabbccdd, 0x11223344
					orb.UnionEffect().WordAt1C0 = 0x99887766
				}
				return orb
			},
			activate: func(dr *client.Drawable) {
				recordOrb(5, dr)
				activations++
			},
			sightDestroy: func(dr *client.Drawable) {
				recordOrb(6, dr)
				offscreen++
			},
		}
		for step = range 3 {
			orb = nil
			source.Elevation = uint16(17 + step)
			result := updateVortexSourceDrawable4CC950(&source, &cache, hooks)
			events = append(events, []int64{7, int64(result), int64(source.Elevation)})
		}
		pos := [2]int32{int32(source.Pos().X), int32(source.Pos().Y)}
		cachedColors := [2]uint32{cache.glowColor_748294, cache.pointColor_748298}
		if !slices.EqualFunc(events, tc.Events, slices.Equal) || rng.Index() != tc.FinalRNG || cache.orbType_74829C != tc.FinalType ||
			pos != tc.FinalPosition || cachedColors != tc.FinalColors {
			differences++
			if differences <= 6 {
				offset := 0
				for offset < min(len(events), len(tc.Events)) && slices.Equal(events[offset], tc.Events[offset]) {
					offset++
				}
				t.Logf("case %d event %d got %v want %v, type %d/%d, pos %v/%v, colors %v/%v",
					index, offset, events[offset:min(offset+1, len(events))], tc.Events[offset:min(offset+1, len(tc.Events))],
					cache.orbType_74829C, tc.FinalType, pos, tc.FinalPosition, cachedColors, tc.FinalColors)
			}
		}
	}
	t.Logf("original VortexSource cases=%d, lookups=%d, colors=%d, RNG rolls=%d, attempts=%d, activations=%d, offscreen links=%d, differences=%d",
		len(cases), lookups, colors, rolls, attempts, activations, offscreen, differences)
	if differences != 0 {
		t.Fail()
	}
}
