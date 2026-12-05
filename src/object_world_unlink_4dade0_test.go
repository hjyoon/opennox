package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestObjectDeleteLastDetachesWorldObject4DADE0(t *testing.T) {
	world := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(world.Server.Close)
	if !world.Objs.Init(8) {
		t.Fatal("initialize object allocator")
	}
	t.Cleanup(world.Objs.FreeObjects)
	world.Map.Init()
	t.Cleanup(world.Map.Free)

	previousGetServer, previousGameFlags := legacy.GetServer, noxflags.GetGame()
	legacy.GetServer = func() legacy.Server { return world }
	noxflags.UnsetGame(previousGameFlags)
	noxflags.SetGame(noxflags.GameMapCleanup)
	t.Cleanup(func() {
		legacy.GetServer = previousGetServer
		noxflags.UnsetGame(noxflags.GetGame())
		noxflags.SetGame(previousGameFlags)
	})

	objectType := new(server.ObjectType)
	previousObject := world.Objs.NewObject(objectType)
	detachedObject := world.Objs.NewObject(objectType)
	nextObject := world.Objs.NewObject(objectType)
	position := types.Ptf(170, 255)
	world.CreateObjectAt(previousObject, nil, position)
	world.CreateObjectAt(detachedObject, previousObject, position)
	world.CreateObjectAt(nextObject, detachedObject, position)
	// Publication adds moving objects to the update list and collision handlers
	// to the collision queue. This marker is never invoked as a callback.
	detachedObject.HorizontalVelocity.X = 1
	detachedObject.Collide = unsafe.Pointer(new(byte))
	world.ObjectsAddPending()
	t.Cleanup(func() { legacy.RemoveUnitCollision_511810(detachedObject) })
	if detachedObject.InUpdateList == 0 || detachedObject.CollisionQueueFlags&1 == 0 {
		t.Fatal("fixture did not register the object for updates and collision")
	}

	legacy.AddObjectShadow_4DA9A0(detachedObject)
	t.Cleanup(func() { legacy.RemoveObjectShadow_4DA9F0(detachedObject) })
	detachedObject.ShadowNextPE32 = 0x11223344
	detachedObject.ShadowPrevPE32 = 0x55667788

	world.ObjectDeleteLast(detachedObject)

	if detachedObject.Flags().HasAny(object.FlagActive|object.FlagShadow|object.FlagPartitioned) ||
		world.Objs.UpdatableList != nil || detachedObject.InUpdateList != 0 || detachedObject.CollisionQueueFlags&1 != 0 {
		t.Fatalf("object is still active, indexed, shadowed, updatable or queued for collision: %#x", uint32(detachedObject.Flags()))
	}
	if previousObject.ObjNext != nextObject || nextObject.ObjPrev != previousObject ||
		detachedObject.ObjPrev != previousObject || detachedObject.ObjNext != nextObject {
		t.Fatal("world links were not spliced around the object while retaining its stored links")
	}
	if previousObject.OwnedFirst != nil || detachedObject.Owner() != nil ||
		detachedObject.OwnedFirst != nil || nextObject.Owner() != nil {
		t.Fatal("the detached object still has an owner or an owned object")
	}
	if detachedObject.ShadowNextPE32 != 0x11223344 || detachedObject.ShadowPrevPE32 != 0x55667788 {
		t.Errorf("unlink changed the departing object's PE32 shadow links: %#x/%#x", detachedObject.ShadowNextPE32, detachedObject.ShadowPrevPE32)
	}
	for _, bucket := range world.Map.DebugIndex() {
		for _, node := range append(bucket.List, bucket.Parts...) {
			if node.Obj == detachedObject {
				t.Fatal("map index still contains the detached object")
			}
		}
	}
}
