package porttest_test

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

type monsterSightScanLegacyHost struct {
	legacy.Server
	world *server.Server
}

func (host *monsterSightScanLegacyHost) S() *server.Server {
	return host.world
}

func TestMonsterSightIdleScanTiming5281F0(t *testing.T) {
	world := new(server.Server)
	world.Map.Init()
	t.Cleanup(world.Map.Free)
	world.SetTickRate(30)

	oldGetServer, oldFlags := legacy.GetServer, noxflags.GetGame()
	legacy.GetServer = func() legacy.Server { return &monsterSightScanLegacyHost{world: world} }
	noxflags.ResetGame()
	t.Cleanup(func() {
		legacy.GetServer = oldGetServer
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})

	// Distance stores and scan delays measured in GAME.EXE 005281F0.
	cases := []struct {
		name             string
		observer, target types.Pointf
		wantDistanceBits uint32
		wantDelay        uint32
	}{
		{"just below the 60-tick boundary", types.Ptf(math.Nextafter32(63, 64), 256), types.Ptf(563, 256), 0x43f9ffff, 59},
		{"exactly at the 60-tick boundary", types.Ptf(63, 256), types.Ptf(563, 256), 0x43fa0000, 60},
		{"distance store rounds toward zero", types.Ptf(299.99993896484375, 300), types.Ptf(800, 300), 0x43fa0001, 60},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			world.SetFrame(100)
			update := new(server.MonsterUpdateData)
			observer := &server.Object{
				TypeInd: 20, ObjClass: object.ClassMonster,
				WorldPosition: tc.observer, PreviousPosition: tc.observer,
				UpdateData: unsafe.Pointer(update),
			}
			target := &server.Object{
				TypeInd: 21, ObjClass: object.ClassPlayer, ObjFlags: object.FlagActive,
				WorldPosition: tc.target, NextPosition: tc.target,
				UpdateData: unsafe.Pointer(&server.PlayerUpdateData{Player: new(server.Player)}),
			}
			target.Shape.Kind = server.ShapeKindCircle
			target.Shape.Circle.Radius, target.Shape.Circle.RadiusSquared = 4, 16
			world.Map.AddObjectToIndex(target)
			t.Cleanup(func() { world.Map.RemoveObjectFromIndex(target) })

			legacy.UpdateMonsterSight_5281F0(observer)
			if update.NearestEnemyDistanceBits != tc.wantDistanceBits || update.NextEnemyScanFrame != world.Frame()+tc.wantDelay {
				t.Fatalf("distance bits = %#08x, next scan = %d, want bits %#08x and scan %d",
					update.NearestEnemyDistanceBits, update.NextEnemyScanFrame, tc.wantDistanceBits, world.Frame()+tc.wantDelay)
			}
		})
	}
}
