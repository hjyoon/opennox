package opennox

import (
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
)

func TestUpdateSparkleTrailDrawable4CDBF0HighAddress(t *testing.T) {
	trail := &client.Drawable{
		WorldPosition:     image.Pt(120, 220),
		PreviousPositionX: 100,
		PreviousPositionY: 200,
		Elevation:         11,
		SpriteZOffset:     12,
	}
	spawnedDrawables := make([]client.Drawable, 5)
	if unsafe.Sizeof(uintptr(0)) == 8 &&
		(uintptr(unsafe.Pointer(trail)) <= uintptr(^uint32(0)) ||
			uintptr(unsafe.Pointer(&spawnedDrawables[0])) <= uintptr(^uint32(0))) {
		t.Skip("allocator returned a low address")
	}
	drawMarker := byte(0)
	drawFunc := unsafe.Pointer(&drawMarker)
	spawned, activated, frames := 0, 0, 0
	hooks := projectileSparkRuntime{
		projectileTrailRuntime: projectileTrailRuntime{
			typeID: func(name string) int {
				if name != "BlueSpark" {
					t.Fatalf("type name = %q", name)
				}
				return 37
			},
			spawn: func(typ int, pos image.Point) *client.Drawable {
				if typ != 37 {
					t.Fatalf("type = %d", typ)
				}
				index := spawned
				spawned++
				want := image.Pt(102+4*index, 202+4*index)
				if pos != want {
					t.Fatalf("spark %d position = %v, want %v", spawned, pos, want)
				}
				if index == 2 {
					return nil
				}
				spawnedDrawables[index].WorldPosition = pos
				return &spawnedDrawables[index]
			},
			activate: func(spark *client.Drawable) {
				activated++
				effect := spark.UnionSpark()
				if spark.DrawFuncPtr != drawFunc || spark.LightFlags != 2 ||
					spark.LightColor.R != 255 || spark.LightColor.G != 200 || spark.LightColor.B != 75 ||
					effect.PositionXFixed12 != uint32(spark.WorldPosition.X)<<12 ||
					effect.PositionYFixed12 != uint32(spark.WorldPosition.Y)<<12 ||
					effect.Speed != 0 || effect.StartFrame != 500 || effect.ExpireFrame != 507 ||
					spark.AngleOrIdleState != 0 || spark.Elevation != 11 || spark.SpriteZOffset != 12 || spark.VerticalSpeed != 0 {
					t.Fatalf("spark %d not initialized: %+v, %+v", activated, spark, effect)
				}
			},
		},
		random: func(min, max int) int {
			switch {
			case min == -3 && max == 3:
				return 2
			case min == 2 && max == 10:
				return 7
			default:
				t.Fatalf("unexpected random range (%d, %d)", min, max)
				return 0
			}
		},
		frame: func() uint32 {
			frames++
			return 500
		},
	}
	if got := updateSparkleTrailDrawable4CDBF0(trail, &magicProjectileTypes{}, drawFunc, hooks); got != 1 {
		t.Fatalf("update = %d, want 1", got)
	}
	if spawned != 5 || activated != 4 || frames != 8 {
		t.Fatalf("spawned=%d activated=%d frames=%d", spawned, activated, frames)
	}
}
