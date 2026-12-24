package legacy

import (
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func TestWorldVelocityPassConsumesItsCollisionQueue_5118A0(t *testing.T) {
	InitBlobData()
	first, second := newMapgenTestWallGrid(t), newMapgenTestWallGrid(t)
	makeQueuedObject := func(world *server.Server) *server.Object {
		t.Helper()
		if !world.Objs.InitHigh(2) {
			t.Fatal("initialize objects")
		}
		obj := world.Objs.NewObject(&server.ObjectType{})
		if obj == nil || obj.Server() != world {
			t.Fatal("allocate a unit in the selected world")
		}
		obj.ObjFlags = object.FlagActive
		obj.Update = obj.CObj() // Only its presence is tested by the enqueue gate.
		return obj
	}
	a, b := makeQueuedObject(first), makeQueuedObject(second)
	first.Types.Free()
	second.Types.Free()
	t.Cleanup(first.Types.Free)
	t.Cleanup(second.Types.Free)
	for _, definition := range []struct {
		world *server.Server
		name  string
	}{{first, "Spike"}, {second, "QueueProbe"}, {second, "Spike"}} {
		if err := definition.world.Types.ReadObjectType(&things.Thing{Name: definition.name}); err != nil {
			t.Fatal(err)
		}
	}
	a.TypeInd = uint16(first.Types.IndByID("Spike"))
	a.ObjFlags |= 8 // GAME.EXE 00537643 checks the world's Spike and PeriodicSpike types.
	if a.TypeInd == 0 || uint16(second.Types.IndByID("Spike")) == a.TypeInd {
		t.Fatal("the two type tables need different Spike indices")
	}
	oldRuntime := objectsVelocityRuntime5118A0
	oldQueue, oldPresence := pendingCollisionQueue537580, pendingCollisionPresence
	pendingCollisionQueue537580 = server.PendingCollisionQueue537580{}
	pendingCollisionSync537580()
	t.Cleanup(func() {
		objectsVelocityRuntime5118A0 = oldRuntime
		pendingCollisionQueue537580, pendingCollisionPresence = oldQueue, oldPresence
	})
	cache := [10]uint32{0xffff}
	var visited []*server.Object
	objectsVelocityRuntime5118A0 = func(world *server.Server) server.ObjectsVelocityRuntime5118A0 {
		r := defaultObjectsVelocityRuntime5118A0(world)
		r.Cache = &cache
		r.Prepare = func(obj *server.Object) { visited = append(visited, obj) }
		r.Buff = func(*server.Object, int32) int32 { return 0 }
		r.Trace = func(*types.Rectf, byte) int32 { return 0 }
		return r
	}
	noSprings, noMove := func() {}, func(*server.Object) {}
	QueueObjectCollision_537610(a)
	QueueObjectCollision_537610(b)
	UpdateWorldObjectsVelocity_5118A0(first, 0.2, noSprings, noMove)
	if len(visited) != 1 || visited[0] != a {
		t.Errorf("the first world visited %d objects, want only its own object", len(visited))
	}
	visited = nil
	UpdateWorldObjectsVelocity_5118A0(second, 0.2, noSprings, noMove)
	if len(visited) != 1 || visited[0] != b {
		t.Errorf("the second world visited %d objects, want only its own object", len(visited))
	}
	if got := first.PendingCollisions.Pop(); got != a || !first.PendingCollisions.Empty() || second.PendingCollisions.Head() != b {
		t.Error("draining the first world changed the other world's pending queue")
	}
	if a.CollisionQueueFlags&1 != 0 || a.CollisionNextPE32 != 0xffffffff {
		t.Error("the original removed-object flag and link were not applied")
	}
	RemoveUnitCollision_511810(b)
	if !second.PendingCollisions.Empty() || b.CollisionQueueFlags&1 != 0 || b.CollisionNextPE32 != 0xffffffff {
		t.Error("removing an object did not update its owning world's queue")
	}
}
