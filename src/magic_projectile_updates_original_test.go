package opennox

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/prand"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

type originalMagicProjectileUpdate struct {
	Kind, Change                            int
	Origin, Previous, Anchor                [2]int32
	FinalOrigin, FinalPrevious, FinalAnchor [2]int32
	Elevation, SpriteZ                      int16
	RNG, FinalRNG                           int
	Rate, Frame                             uint32
	Types, FinalTypes                       [6]int
	Count, NewCount                         int32
	FailSparks                              uint32
	Events                                  [][]int64
}

// GAME.EXE runs the Magic, MagicMissile and SparkleTrail update entries with
// observed type lookup and drawable services. The original Other RNG executes.
// Selected service callbacks change state mid-update to test which fields are
// read again, and which values the update saved before entering the loop.
func TestOriginalMagicProjectileUpdates(t *testing.T) {
	path := os.Getenv("NOX_ORIGINAL_MAGIC_PROJECTILE_UPDATES")
	if path == "" {
		path = "testdata/magic_projectile_updates_original.json"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []originalMagicProjectileUpdate
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) < 30 {
		t.Fatalf("invalid original magic projectile update trace %s: %v", path, err)
	}

	var sentinel byte
	callbacks := [...]unsafe.Pointer{
		unsafe.Pointer(&sentinel), legacy.Get_nox_thing_magic_sparkle_draw(), legacy.Get_nox_thing_pixie_dust_draw(),
	}
	drawKinds := map[unsafe.Pointer]int64{callbacks[0]: 1, callbacks[1]: 2, callbacks[2]: 3}
	typeIDs := map[string]int{"Spark": 41, "Puff": 42, "MagicMissileTailLink": 43, "BlueSpark": 44, "MagicTailLink": 45}
	var differences, rngDifferences, spawnDifferences, activations, decays int
	for index, tc := range cases {
		source := client.Drawable{
			WorldPosition:     image.Pt(int(tc.Origin[0]), int(tc.Origin[1])),
			PreviousPositionX: uint32(tc.Previous[0]), PreviousPositionY: uint32(tc.Previous[1]),
			Elevation: uint16(tc.Elevation), SpriteZOffset: uint16(tc.SpriteZ),
		}
		anchor := source.UnionTrail()
		anchor.AnchorX, anchor.AnchorY = uint32(tc.Anchor[0]), uint32(tc.Anchor[1])
		origin := func() [2]int32 { return [2]int32{int32(source.Pos().X), int32(source.Pos().Y)} }
		previous := func() [2]int32 {
			return [2]int32{int32(source.PreviousPositionX), int32(source.PreviousPositionY)}
		}
		moveOrigin := func(dx, dy int32) {
			x, y := int32(source.Pos().X)+dx, int32(source.Pos().Y)+dy
			source.SetPos(image.Pt(int(x), int(y)))
		}
		movePrevious := func(dx, dy int32) {
			source.PreviousPositionX += uint32(dx)
			source.PreviousPositionY += uint32(dy)
		}
		frame, rate, count := tc.Frame, tc.Rate, tc.Count
		rng := prand.New(tc.RNG)
		cache := magicProjectileTypes{
			missileSpark_7482BC: tc.Types[0], missilePuff_7482C0: tc.Types[1], missileTail_7482C4: tc.Types[2],
			sparkleTrail_7482C8: tc.Types[3], magicTail_7482CC: tc.Types[4], magicSpark_7482D0: tc.Types[5],
		}
		var attempt, sparkAttempt, tailAttempt int
		var events [][]int64
		allocations := make(map[*client.Drawable]int)
		typeID := func(name string) int {
			typ, ok := typeIDs[name]
			if !ok {
				t.Fatalf("case %d resolved unexpected type %q", index, name)
			}
			events = append(events, []int64{1, int64(typ)})
			if tc.Change == 5 && (name == "Spark" || name == "BlueSpark") {
				movePrevious(6, -11)
			}
			return typ
		}
		random := func(lo, hi int) int {
			value := rng.Int(lo, hi)
			events = append(events, []int64{2, int64(lo), int64(hi), int64(value)})
			if tc.Change == 2 {
				switch lo {
				case -8, -3:
					movePrevious(4, -7)
				case 0:
					if hi == 100 {
						movePrevious(4, -7)
					}
				case 2, 3, 10:
					frame += 3
				}
			}
			return value
		}
		spawn := func(typ int, pos image.Point) *client.Drawable {
			attempt++
			isTail := tc.Kind == 0 && (typ == 45 || typ == tc.Types[4]) ||
				tc.Kind == 1 && (typ == 43 || typ == tc.Types[2])
			if isTail {
				tailAttempt = attempt
			} else {
				sparkAttempt++
			}
			if tc.Change == 3 && isTail {
				moveOrigin(5, 7)
			}
			if tc.Change == 4 && !isTail && sparkAttempt == 1 {
				count = tc.NewCount
			}
			slot := attempt
			if !isTail && tc.FailSparks&(1<<(sparkAttempt-1)) != 0 {
				slot = 0
			}
			events = append(events, []int64{3, int64(typ), int64(pos.X), int64(pos.Y), int64(slot)})
			if slot == 0 {
				return nil
			}
			dr := &client.Drawable{
				WorldPosition: pos, Elevation: 99, SpriteZOffset: 0x1234, VerticalSpeed: -7, AngleOrIdleState: 0x77,
				DrawFuncPtr: callbacks[0], LightFlags: 0x80, LightColor: noxrender.RGB{R: 9, G: 19, B: 29},
			}
			spark := dr.UnionSpark()
			spark.Speed, spark.StartFrame, spark.ExpireFrame = 0x44556677, 0x8899aabb, 0xcafebabe
			allocations[dr] = slot
			return dr
		}
		activate := func(dr *client.Drawable) {
			slot := allocations[dr]
			if slot == 0 {
				t.Fatalf("case %d activated a drawable other than an allocated spark or tail", index)
			}
			pos, spark := dr.Pos(), dr.UnionSpark()
			events = append(events, []int64{
				4, int64(slot), int64(pos.X), int64(pos.Y),
				int64(spark.PositionXFixed12), int64(spark.PositionYFixed12), int64(spark.Speed),
				int64(spark.StartFrame), int64(spark.ExpireFrame), int64(dr.Elevation), int64(dr.SpriteZOffset),
				int64(uint8(dr.VerticalSpeed)), int64(dr.AngleOrIdleState), drawKinds[dr.DrawFuncPtr], int64(dr.LightFlags),
				int64(dr.LightColor.R), int64(dr.LightColor.G), int64(dr.LightColor.B),
				int64(int32(anchor.AnchorX)), int64(int32(anchor.AnchorY)),
			})
			if tc.Change == 1 && slot != tailAttempt && sparkAttempt == 1 {
				count = tc.NewCount
				movePrevious(-9, 13)
			}
			if tc.Change == 3 && slot == tailAttempt {
				moveOrigin(2, 3)
				rate += 23
			}
		}
		decay := func(dr *client.Drawable, lifetime int) {
			if allocations[dr] != tailAttempt || tailAttempt == 0 {
				t.Fatalf("case %d scheduled expiry for a drawable other than the tail", index)
			}
			events = append(events, []int64{5, int64(tailAttempt), int64(lifetime),
				int64(int32(anchor.AnchorX)), int64(int32(anchor.AnchorY))})
		}
		runtime := projectileSparkRuntime{
			projectileTrailRuntime: projectileTrailRuntime{
				typeID: typeID, spawn: spawn, activate: activate, decay: decay, fps: func() uint32 { return rate },
			},
			random: random,
			frame:  func() uint32 { return frame },
		}
		var result int
		switch tc.Kind {
		case 0:
			result = updateMagicDrawable4CDD80(&source, &cache, callbacks[1], runtime)
		case 1:
			result = updateMagicMissileDrawable4CD9E0(&source, &cache, func() int32 { return count }, runtime)
		case 2:
			result = updateSparkleTrailDrawable4CDBF0(&source, &cache, callbacks[2], runtime)
		default:
			t.Fatalf("unknown original update kind %d", tc.Kind)
		}
		rngOK := rng.Index() == tc.FinalRNG
		if !rngOK {
			rngDifferences++
		}
		expectedSpawns := make([][]int64, 0)
		actualSpawns := make([][]int64, 0)
		for _, event := range tc.Events {
			switch event[0] {
			case 3:
				expectedSpawns = append(expectedSpawns, event)
			case 4:
				activations++
			case 5:
				decays++
			}
		}
		for _, event := range events {
			if event[0] == 3 {
				actualSpawns = append(actualSpawns, event)
			}
		}
		spawnsOK := slices.EqualFunc(actualSpawns, expectedSpawns, slices.Equal)
		if !spawnsOK {
			spawnDifferences++
		}
		finalAnchor := [2]int32{int32(anchor.AnchorX), int32(anchor.AnchorY)}
		finalTypes := [6]int{cache.missileSpark_7482BC, cache.missilePuff_7482C0, cache.missileTail_7482C4,
			cache.sparkleTrail_7482C8, cache.magicTail_7482CC, cache.magicSpark_7482D0}
		if !slices.EqualFunc(events, tc.Events, slices.Equal) || !rngOK || finalTypes != tc.FinalTypes ||
			origin() != tc.FinalOrigin || previous() != tc.FinalPrevious || finalAnchor != tc.FinalAnchor || result != 1 {
			differences++
			if differences <= 6 {
				offset := 0
				for offset < min(len(events), len(tc.Events)) && slices.Equal(events[offset], tc.Events[offset]) {
					offset++
				}
				t.Logf("case %d kind=%d change=%d event %d actual=%v expected=%v RNG=%d/%d types=%v/%v",
					index, tc.Kind, tc.Change, offset, events[offset:min(offset+1, len(events))],
					tc.Events[offset:min(offset+1, len(tc.Events))], rng.Index(), tc.FinalRNG, finalTypes, tc.FinalTypes)
			}
		}
	}
	t.Logf("original magic updates=%d, activations=%d, expiries=%d, differences=%d (%d spawn traces, %d final RNG indices)",
		len(cases), activations, decays, differences, spawnDifferences, rngDifferences)
	if differences != 0 {
		t.Fail()
	}
}
