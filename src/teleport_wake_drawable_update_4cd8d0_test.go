package opennox

import (
	"image"
	"reflect"
	"testing"

	"github.com/opennox/opennox/v1/client"
)

func TestUpdateTeleportWakeDrawable4CD8D0(t *testing.T) {
	wake := &client.Drawable{WorldPosition: image.Pt(100, 200)}
	spark := &client.Drawable{WorldPosition: image.Pt(95, 195), Elevation: 20, VerticalSpeed: 9}
	var bounds [][2]int
	activated := false
	runtime := projectileSparkRuntime{
		projectileTrailRuntime: projectileTrailRuntime{
			typeID: func(name string) int {
				if name != "BlueSpark" {
					t.Fatalf("lookup = %q", name)
				}
				return 17
			},
			spawn: func(typ int, pos image.Point) *client.Drawable {
				if typ != 17 || pos != spark.WorldPosition {
					t.Fatalf("spawn = %d/%v", typ, pos)
				}
				return spark
			},
			activate: func(dr *client.Drawable) {
				activated = dr == spark
			},
		},
		random: func(min, max int) int {
			bounds = append(bounds, [2]int{min, max})
			return min
		},
		frame: func() uint32 { return 100 },
	}
	got := updateTeleportWakeDrawable4CD8D0(wake, new(int), runtime)
	wantBounds := [][2]int{{-5, 5}, {-5, 5}, {0, 255}, {1, 100}, {10, 32}, {3, 8}}
	if got != 1 || !activated || !reflect.DeepEqual(bounds, wantBounds) {
		t.Fatalf("result/activated/bounds = %d/%t/%v", got, activated, bounds)
	}
	effect := spark.UnionSpark()
	if effect.PositionXFixed12 != uint32(spark.WorldPosition.X)<<12 || effect.PositionYFixed12 != uint32(spark.WorldPosition.Y)<<12 ||
		effect.Speed != 1 || effect.StartFrame != 100 || effect.ExpireFrame != 110 ||
		spark.AngleOrIdleState != 0 || spark.Elevation != 0 || spark.VerticalSpeed != 3 {
		t.Fatalf("spark = %+v, effect = %+v", spark, effect)
	}
}

func TestUpdateTeleportWakeDrawable4CD8D0SpawnFailure(t *testing.T) {
	got := updateTeleportWakeDrawable4CD8D0(&client.Drawable{}, new(int), projectileSparkRuntime{
		projectileTrailRuntime: projectileTrailRuntime{
			typeID: func(string) int { return 17 },
			spawn:  func(int, image.Point) *client.Drawable { return nil },
		},
		random: func(min, max int) int { return min },
	})
	if got != 1 {
		t.Fatalf("result = %d", got)
	}
}
