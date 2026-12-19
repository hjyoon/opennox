package opennox

import (
	"image"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
)

func TestUpdateMagicMissileDrawable4CD9E0HighAddress(t *testing.T) {
	missile := &client.Drawable{
		WorldPosition:     image.Pt(130, 240),
		PreviousPositionX: 100,
		PreviousPositionY: 200,
	}
	missileEffect := missile.UnionTrail()
	missileEffect.AnchorX = 110
	missileEffect.AnchorY = 220
	spawnedDrawables := make([]client.Drawable, 3)
	if unsafe.Sizeof(uintptr(0)) == 8 &&
		(uintptr(unsafe.Pointer(missile)) <= uintptr(^uint32(0)) ||
			uintptr(unsafe.Pointer(&spawnedDrawables[0])) <= uintptr(^uint32(0))) {
		t.Skip("allocator returned a low address")
	}

	typeNames := make([]string, 0, 3)
	typeIDs := map[string]int{
		"Spark":                31,
		"Puff":                 32,
		"MagicMissileTailLink": 33,
	}
	randomValues := []int{25, 50, 77, 6, 4, 75, 20}
	randomRanges := [][2]int{
		{0, 100}, {0, 100}, {0, 255}, {3, 10}, {0, 6},
		{0, 100}, {0, 100},
	}
	randomIndex := 0
	spawned := 0
	activated := make([]*client.Drawable, 0, 2)
	frames := 0
	decayed := false
	hooks := projectileSparkRuntime{
		projectileTrailRuntime: projectileTrailRuntime{
			typeID: func(name string) int {
				typeNames = append(typeNames, name)
				return typeIDs[name]
			},
			spawn: func(typ int, pos image.Point) *client.Drawable {
				index := spawned
				spawned++
				switch index {
				case 0:
					if typ != 31 || pos != image.Pt(107, 220) {
						t.Fatalf("first spark spawn = %d/%v", typ, pos)
					}
					spawnedDrawables[index].WorldPosition = pos
					return &spawnedDrawables[index]
				case 1:
					if typ != 31 || pos != image.Pt(122, 208) {
						t.Fatalf("second spark spawn = %d/%v", typ, pos)
					}
					return nil
				case 2:
					if typ != 33 || pos != image.Pt(110, 220) {
						t.Fatalf("tail spawn = %d/%v", typ, pos)
					}
					spawnedDrawables[index].WorldPosition = pos
					return &spawnedDrawables[index]
				default:
					t.Fatalf("unexpected spawn %d/%v", typ, pos)
					return nil
				}
			},
			activate: func(dr *client.Drawable) {
				activated = append(activated, dr)
			},
			decay: func(dr *client.Drawable, lifetime int) {
				if dr != &spawnedDrawables[2] || lifetime != 10 {
					t.Fatalf("decay = %p/%d", dr, lifetime)
				}
				decayed = true
			},
			fps: func() uint32 { return 30 },
		},
		random: func(min, max int) int {
			if randomIndex >= len(randomValues) {
				t.Fatalf("unexpected random call (%d, %d)", min, max)
			}
			if got := [2]int{min, max}; got != randomRanges[randomIndex] {
				t.Fatalf("random range %d = %v, want %v", randomIndex, got, randomRanges[randomIndex])
			}
			value := randomValues[randomIndex]
			randomIndex++
			return value
		},
		frame: func() uint32 {
			frames++
			return 500
		},
	}

	if got := updateMagicMissileDrawable4CD9E0(missile, &magicProjectileTypes{}, func() int32 { return 2 }, hooks); got != 1 {
		t.Fatalf("update = %d, want 1", got)
	}
	if want := []string{"Spark", "Puff", "MagicMissileTailLink"}; !reflect.DeepEqual(typeNames, want) {
		t.Fatalf("type names = %v, want %v", typeNames, want)
	}
	if spawned != 3 || randomIndex != len(randomValues) || frames != 2 || !decayed {
		t.Fatalf("spawned=%d random=%d frames=%d decayed=%t", spawned, randomIndex, frames, decayed)
	}
	if want := []*client.Drawable{&spawnedDrawables[0], &spawnedDrawables[2]}; !reflect.DeepEqual(activated, want) {
		t.Fatalf("activated = %p, want %p", activated, want)
	}

	spark := &spawnedDrawables[0]
	sparkEffect := spark.UnionSpark()
	if sparkEffect.PositionXFixed12 != uint32(107)<<12 || sparkEffect.PositionYFixed12 != uint32(220)<<12 ||
		sparkEffect.Speed != 0 || sparkEffect.StartFrame != 500 || sparkEffect.ExpireFrame != 506 ||
		spark.AngleOrIdleState != 77 || spark.Elevation != 20 || spark.VerticalSpeed != 4 {
		t.Fatalf("spark not initialized: %+v, %+v", spark, sparkEffect)
	}
	tailEffect := spawnedDrawables[2].UnionTrail()
	if tailEffect.AnchorX != 130 || tailEffect.AnchorY != 240 ||
		missileEffect.AnchorX != 130 || missileEffect.AnchorY != 240 {
		t.Fatalf("tail/missile positions = %+v/%+v", tailEffect, missileEffect)
	}
}

func TestUpdateMagicMissileDrawable4CD9E0TailSpawnFailure(t *testing.T) {
	missile := &client.Drawable{WorldPosition: image.Pt(30, 40)}
	effect := missile.UnionTrail()
	effect.AnchorX = 10
	effect.AnchorY = 20
	activated, decayed := false, false
	got := updateMagicMissileDrawable4CD9E0(missile, &magicProjectileTypes{}, func() int32 { return 0 }, projectileSparkRuntime{
		projectileTrailRuntime: projectileTrailRuntime{
			typeID: func(string) int { return 1 },
			spawn: func(typ int, pos image.Point) *client.Drawable {
				if pos != image.Pt(10, 20) {
					t.Fatalf("tail position = %v", pos)
				}
				return nil
			},
			activate: func(*client.Drawable) { activated = true },
			decay:    func(*client.Drawable, int) { decayed = true },
		},
	})
	if got != 1 || activated || decayed || effect.AnchorX != 10 || effect.AnchorY != 20 {
		t.Fatalf("got=%d activated=%t decayed=%t effect=%+v", got, activated, decayed, effect)
	}
}

func TestUpdateMagicMissileDrawable4CD9E0TailThreshold(t *testing.T) {
	missile := &client.Drawable{WorldPosition: image.Pt(11, 13)}
	effect := missile.UnionTrail()
	effect.AnchorX = 1
	effect.AnchorY = 3
	spawned := false
	got := updateMagicMissileDrawable4CD9E0(missile, &magicProjectileTypes{}, func() int32 { return 0 }, projectileSparkRuntime{
		projectileTrailRuntime: projectileTrailRuntime{
			typeID: func(string) int { return 1 },
			spawn: func(int, image.Point) *client.Drawable {
				spawned = true
				return nil
			},
		},
	})
	if got != 1 || spawned {
		t.Fatalf("got=%d spawned=%t", got, spawned)
	}
}
