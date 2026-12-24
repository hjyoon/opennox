package legacy

import (
	"fmt"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestVelocityLavaHitsStayWithTheirWorld_548740(t *testing.T) {
	InitBlobData()
	initCollisionRecordsFixture(t)
	first, second := newMapgenTestWallGrid(t), newMapgenTestWallGrid(t)
	var calls []*server.Object
	damageCallback := unsafe.Pointer(new(byte))
	server.RegisterObjectDamageGo(fmt.Sprintf("lava-world-%p", damageCallback), damageCallback,
		func(target, source, weapon *server.Object, damage int32, kind object.DamageType) bool {
			if source != nil || weapon != nil || damage != 2 || kind != object.DamageLava {
				t.Errorf("damage dispatch = (%p, %p, %d, %v), want unowned lava damage of 2", source, weapon, damage, kind)
			}
			calls = append(calls, target)
			return true
		})
	pos := types.Ptf(113, 121)
	newLavaUnit := func(world *server.Server) *server.Object {
		t.Helper()
		world.Map.Init()
		t.Cleanup(world.Map.Free)
		world.Floor.Init()
		cell := &world.Floor.Columns()[2][2]
		cell.LayerFlags = 2
		cell.Lower.TileIndex = 6
		if got := FloorTileAtPointInWorld_411160(world, pos); got != 6 {
			t.Fatalf("fixture floor type = %d, want lava", got)
		}
		if !world.Objs.InitHigh(1) {
			t.Fatal("initialize objects")
		}
		obj := world.Objs.NewObject(&server.ObjectType{})
		if obj == nil || obj.Server() != world {
			t.Fatal("allocate an object in the selected world")
		}
		health, free := alloc.NewHigh(server.HealthData{})
		t.Cleanup(free)
		obj.HealthData = health
		obj.Damage = damageCallback
		obj.Update = obj.CObj() // Enqueue checks presence of the handler.
		obj.ObjFlags, obj.TypeInd, obj.Mass = object.FlagActive, 1, 1
		obj.WorldPosition, obj.NextPosition = pos, pos
		QueueObjectCollision_537610(obj)
		return obj
	}
	a, b := newLavaUnit(first), newLavaUnit(second)
	if a.NetCode != b.NetCode {
		t.Fatal("both worlds must exercise the same bucket")
	}
	run := func(world *server.Server) {
		world.CollisionHits.Reset_5486D0()
		UpdateWorldObjectsVelocity_5118A0(world, 0.2, func() {}, func(*server.Object) {})
	}
	run(first)
	run(second)
	Nox_xxx_allocHitArray_5486D0() // An ABI reset must leave both world hit lists intact.
	first.CollisionHits.Resolve_548740(nil, QueueObjectCollision_537610)
	if !slices.Equal(calls, []*server.Object{a}) {
		t.Errorf("first world dispatched %v, want [%p]", calls, a)
	}
	calls = nil
	second.CollisionHits.Resolve_548740(nil, QueueObjectCollision_537610)
	if !slices.Equal(calls, []*server.Object{b}) {
		t.Errorf("second world dispatched %v, want [%p]", calls, b)
	}
}
