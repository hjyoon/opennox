package opennox

import (
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestDoorSwingPassConsumesItsWorld_548B60(t *testing.T) {
	legacy.InitBlobData()
	previous := noxServer
	t.Cleanup(func() { noxServer = previous })
	newDoor := func(data server.DoorUpdateData) (*Server, *server.Object) {
		t.Helper()
		world := server.NewHigh(nil, nil, nil)
		t.Cleanup(world.Close)
		world.FreeObjectTypes()
		t.Cleanup(world.FreeObjectTypes)
		if !world.Objs.InitHigh(1) {
			t.Fatal("initialize door pool")
		}
		if err := world.Types.ReadObjectType(&things.Thing{
			Name: "DoorSwingProbe", Class: []things.Class{"DOOR"},
			OnUpdate: &things.ProcFunc{Name: "DoorUpdate"},
		}); err != nil {
			t.Fatal(err)
		}
		door := world.Objs.NewObject(world.Types.ByID("DoorSwingProbe"))
		if door == nil || door.UpdateDataDoor() == nil || door.Update == nil {
			t.Fatal("allocate a door and its registered update data")
		}
		door.ObjFlags = object.FlagActive | object.FlagEnabled
		*door.UpdateDataDoor() = data
		world.SetTickRate(30)
		world.SetFrame(120)
		return &Server{Server: world}, door
	}
	first, a := newDoor(server.DoorUpdateData{TargetDirection: 2, SyncedDirection: 4, CurrentDirection: 4, FractionalDir: 34, AngularVelocity: 2})
	second, b := newDoor(server.DoorUpdateData{TargetDirection: 1, SyncedDirection: 2, CurrentDirection: 2, FractionalDir: 18, AngularVelocity: -2})
	t.Cleanup(legacy.UpdateQueuedDoors_548B60)
	noxServer = first

	for _, door := range []*server.Object{a, b} {
		handler := door.Update
		door.Update = nil // Exercise door swings without registering an object movement pass.
		server.CallObjectUpdate(handler, door)
		if data := door.UpdateDataDoor(); data.Queued != 1 {
			t.Fatalf("door update did not queue %p", door)
		}
	}
	first.resolveQueuedObjectCollisions_511850()
	if data := a.UpdateDataDoor(); data.Queued != 0 || data.FractionalDir != 36 {
		t.Errorf("first door did not swing: %+v", *data)
	}
	if data := b.UpdateDataDoor(); data.Queued != 1 || data.FractionalDir != 16 || data.AngularVelocity != -2 {
		t.Errorf("first world applied the second door's swing: %+v", *data)
	}
	second.resolveQueuedObjectCollisions_511850()
	if data := b.UpdateDataDoor(); data.Queued != 0 || data.FractionalDir != 13 {
		t.Errorf("second door did not swing in its own world: %+v", *data)
	}
}
