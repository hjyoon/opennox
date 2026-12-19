//go:build !server

package opennox

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// In the PE32 trace the original arrow callbacks run against an observed
// drawable pool, object type index and SlaveDraw call. The trace records the
// arguments and both endpoints before and after each service call.
func TestOriginalArrowTrailSpawning(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_ARROW_TRAIL_SPAWNING")
	if path == "" {
		path = "testdata/arrow_trail_spawn_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Kind, Cached, Lookup, Change, SlaveResult, Result, FinalCache int
		Rate                                                          uint32
		Origin, Reference, FinalOrigin, FinalReference, TailAnchor    [2]int32
		Events                                                        [][5]int64
	}
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) < 26 {
		t.Fatalf("invalid original arrow spawn trace %s: %v", path, err)
	}
	names := [...]string{"ArrowTailLink", "WeakArrowTailLink"}
	var calls, spawns, differences, spawnCountDifferences int
	for index, tc := range cases {
		arrow := client.Drawable{
			WorldPosition:    image.Pt(int(tc.Origin[0]), int(tc.Origin[1])),
			EffectReferenceX: uint32(tc.Reference[0]), EffectReferenceY: uint32(tc.Reference[1]),
		}
		var tail client.Drawable
		var view noxrender.Viewport
		var events [][5]int64
		cache := tc.Cached
		rate := tc.Rate
		move := func(x, y int32) {
			arrow.SetPos(image.Pt(int(int32(arrow.Pos().X)+x), int(int32(arrow.Pos().Y)+y)))
		}
		reference := func() [2]int32 { return [2]int32{int32(arrow.EffectReferenceX), int32(arrow.EffectReferenceY)} }
		anchor := func() [2]int32 { return [2]int32{int32(tail.UnionTrail().AnchorX), int32(tail.UnionTrail().AnchorY)} }
		spawned := false
		hooks := arrowDrawHooks4B7920{
			projectileTrailRuntime: projectileTrailRuntime{
				typeID: func(name string) int {
					if name != names[tc.Kind] {
						t.Fatalf("case %d looked up %q, want %q", index, name, names[tc.Kind])
					}
					events = append(events, [5]int64{1, int64(tc.Lookup)})
					if tc.Change == 1 {
						move(12, -11)
					}
					return tc.Lookup
				},
				spawn: func(typ int, pos image.Point) *client.Drawable {
					events = append(events, [5]int64{2, int64(typ), int64(pos.X), int64(pos.Y)})
					spawned = true
					if tc.Change == 2 {
						move(5, 7)
					}
					return &tail
				},
				activate: func(dr *client.Drawable) {
					if dr != &tail {
						t.Fatalf("case %d activated a different drawable", index)
					}
					a, r := anchor(), reference()
					events = append(events, [5]int64{3, int64(a[0]), int64(a[1]), int64(r[0]), int64(r[1])})
					if tc.Change == 2 {
						move(2, 3)
					}
					if tc.Change == 2 || tc.Change == 3 {
						rate += 23
					}
				},
				decay: func(dr *client.Drawable, frames int) {
					if dr != &tail {
						t.Fatalf("case %d scheduled a different drawable", index)
					}
					r := reference()
					events = append(events, [5]int64{4, int64(frames), int64(r[0]), int64(r[1])})
				},
				fps: func() uint32 { return rate },
			},
			slaveDraw: func(gotView *noxrender.Viewport, dr *client.Drawable) int {
				if dr != &arrow || gotView != &view {
					t.Fatalf("case %d passed a different arrow or viewport to SlaveDraw", index)
				}
				r := reference()
				events = append(events, [5]int64{5, int64(r[0]), int64(r[1])})
				return tc.SlaveResult
			},
		}
		result := drawArrow4B7920(&arrow, &view, names[tc.Kind], &cache, hooks)
		origin := [2]int32{int32(arrow.Pos().X), int32(arrow.Pos().Y)}
		wantSpawn := slices.ContainsFunc(tc.Events, func(e [5]int64) bool { return e[0] == 2 })
		if spawned != wantSpawn {
			spawnCountDifferences++
		}
		if !slices.Equal(events, tc.Events) || result != tc.Result || cache != tc.FinalCache ||
			origin != tc.FinalOrigin || reference() != tc.FinalReference || anchor() != tc.TailAnchor {
			differences++
			if differences <= 6 {
				t.Logf("case %d kind=%d change=%d events=%v/%v cache=%d/%d final reference=%v/%v",
					index, tc.Kind, tc.Change, events, tc.Events, cache, tc.FinalCache, reference(), tc.FinalReference)
			}
		}
		calls += len(tc.Events)
		if wantSpawn {
			spawns++
		}
	}
	t.Logf("original arrow cases=%d, callbacks=%d, new tails=%d, differences=%d (%d spawn decisions)",
		len(cases), calls, spawns, differences, spawnCountDifferences)
	if differences != 0 {
		t.Fail()
	}
}
