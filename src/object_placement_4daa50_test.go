package opennox

import (
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func TestCreateObjectAtKeepsOwnerWithNilOwnerPointer4DAA50(t *testing.T) {
	gameFlags := noxflags.GetGame()
	noxflags.UnsetGame(gameFlags)
	t.Cleanup(func() { noxflags.SetGame(gameFlags) })
	world := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(world.Server.Close)
	if !world.Objs.Init(8) {
		t.Fatal("initialize object allocator")
	}
	t.Cleanup(world.Objs.FreeObjects)
	world.SetFrame(12345)

	objectType := new(server.ObjectType)
	currentOwner := world.Objs.NewObject(objectType)
	placedObject := world.Objs.NewObject(objectType)
	previousPendingHead := world.Objs.NewObject(objectType)
	world.ObjSetOwner(currentOwner, placedObject)
	world.Objs.Pending = previousPendingHead
	placedObject.ObjFlags = object.FlagEquipped | object.FlagPartitioned | object.FlagShadow | object.FlagEnabled | object.FlagStill
	placedObject.HorizontalVelocity = types.Ptf(2, -3)
	placedObject.MovementForce = types.Ptf(4, -5)

	position := types.Ptf(153.5, 277.25)
	var nilOwner *server.Object
	world.CreateObjectAt(placedObject, nilOwner, position)

	if placedObject.Owner() != currentOwner || currentOwner.OwnedFirst != placedObject {
		t.Fatal("a nil owner pointer disturbed the existing ownership links")
	}
	if world.Objs.Pending != placedObject || placedObject.ObjPrev != nil ||
		placedObject.ObjNext != previousPendingHead || previousPendingHead.ObjPrev != placedObject {
		t.Fatal("placement did not link the object at the head of the pending list")
	}
	if placedObject.PreviousPosition != position || placedObject.WorldPosition != position ||
		placedObject.NextPosition != position || placedObject.ReferencePos != position {
		t.Fatal("placement positions differ from the requested position")
	}
	if placedObject.HorizontalVelocity != (types.Pointf{}) || placedObject.MovementForce != (types.Pointf{}) ||
		placedObject.LifetimeStartFrame != 12345 || placedObject.StateFrame != 12345 {
		t.Fatal("placement did not reset velocity, force and frame state")
	}
	wantFlags := object.FlagPartitioned | object.FlagShadow | object.FlagEnabled | object.FlagActive | object.FlagPending
	if placedObject.ObjFlags != wantFlags {
		t.Fatalf("placement flags = %#x, want %#x", uint32(placedObject.ObjFlags), uint32(wantFlags))
	}
}
