package opennox

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func TestObjectsAddPendingOwnerChain4DAC00(t *testing.T) {
	world := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(world.Server.Close)
	if !world.Objs.Init(8) {
		t.Fatal("initialize object allocator")
	}
	t.Cleanup(world.Objs.FreeObjects)
	world.Map.Init()
	t.Cleanup(world.Map.Free)

	objectType := new(server.ObjectType)
	liveOwner := world.Objs.NewObject(objectType)
	destroyedOwner := world.Objs.NewObject(objectType)
	child := world.Objs.NewObject(objectType)
	destroyedChild := world.Objs.NewObject(objectType)
	world.ObjSetOwner(liveOwner, destroyedOwner)
	world.CreateObjectAt(child, destroyedOwner, types.Ptf(150, 150))
	world.CreateObjectAt(destroyedChild, liveOwner, types.Ptf(175, 150))
	destroyedOwner.ObjFlags |= object.FlagDestroyed
	destroyedChild.ObjFlags |= object.FlagDestroyed

	world.ObjectsAddPending()

	if child.Owner() != liveOwner || destroyedOwner.OwnedFirst != nil || liveOwner.OwnedFirst != child {
		t.Fatal("the pending child did not move from the destroyed owner to the live owner")
	}
	if destroyedChild.Owner() != liveOwner || child.OwnedNext != destroyedChild {
		t.Fatal("a destroyed pending child did not retain its live owner and sibling link")
	}
}

func TestObjectsAddPendingUpdatesAndVisibility4DAC00(t *testing.T) {
	const (
		knownRecipients   = uint32(0x12345678)
		syncFlags         = uint32(0x98765ABC)
		visibleRecipients = math.MaxUint32
	)
	updateMarker := unsafe.Pointer(new(byte))
	nan := math.Float32frombits(0x7FC00001)
	tests := []struct {
		name         string
		class        object.Class
		subclass     object.OtherClass
		velocity     types.Pointf
		update       bool
		updatable    bool
		startsHidden bool
		keepsKnown   bool
	}{
		{name: "ordinary stationary object", class: object.ClassSimple},
		{name: "moving object", class: object.ClassSimple, velocity: types.Ptf(-1, 0), updatable: true},
		{name: "unordered velocity", class: object.ClassSimple, velocity: types.Ptf(nan, 0)},
		{name: "unordered x with moving y", class: object.ClassSimple, velocity: types.Ptf(nan, 1), updatable: true},
		{name: "update callback", class: object.ClassSimple, update: true, updatable: true},
		{name: "door with update callback", class: object.ClassDoor, update: true},
		{name: "moving door", class: object.ClassDoor, velocity: types.Ptf(1, 0)},
		{name: "ordinary missile", class: object.ClassMissile, velocity: types.Ptf(1, 0), update: true},
		{name: "static decoration", class: object.ClassImmobile, startsHidden: true},
		{name: "usable immobile object", class: object.ClassImmobile, subclass: object.OtherUseable | 0x100000, keepsKnown: true},
		{name: "visible obelisk", class: object.ClassImmobile, subclass: object.OtherVisibleObelisk, keepsKnown: true},
		{name: "invisible obelisk", class: object.ClassImmobile, subclass: object.OtherInvisibleObelisk, keepsKnown: true},
		{name: "client persistent object", class: object.ClassClientPersist, startsHidden: true},
		{name: "visible client persistent object", class: object.ClassClientPersist | object.ClassVisibleEnable, keepsKnown: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			world := &Server{Server: new(server.Server)}
			pendingObject := &server.Object{
				ObjClass: tt.class, ObjSubClass: object.SubClass(tt.subclass),
				ObjFlags: object.FlagPending, HorizontalVelocity: tt.velocity,
				KnownPlayerMask: knownRecipients,
			}
			pendingObject.RecipientSyncFlags[17] = syncFlags
			if tt.update {
				pendingObject.Update = updateMarker
			}
			world.Objs.Pending = pendingObject
			world.ObjectsAddPending()

			if world.Objs.Pending != nil || pendingObject.ObjFlags.Has(object.FlagPending) {
				t.Fatal("object still pending after publication")
			}
			listHead := world.Objs.First()
			if tt.class.Has(object.ClassMissile) {
				listHead = world.Objs.MissileList
			}
			if listHead != pendingObject {
				t.Fatal("object was not published in its world list")
			}
			if got := world.Objs.UpdatableList == pendingObject && pendingObject.InUpdateList != 0; got != tt.updatable {
				t.Errorf("initial update registration = %t, want %t", got, tt.updatable)
			}

			wantPending, wantKnown, wantFlags := uint32(visibleRecipients), uint32(0), syncFlags
			if tt.startsHidden {
				wantPending, wantKnown, wantFlags = 0, visibleRecipients, syncFlags&0xFFF
			} else if tt.keepsKnown {
				wantKnown = knownRecipients
			}
			if pendingObject.PendingSyncMask != wantPending || pendingObject.KnownPlayerMask != wantKnown ||
				pendingObject.RecipientSyncFlags[17] != wantFlags {
				t.Errorf("sync pending=%#x known=%#x flags=%#x, want %#x/%#x/%#x",
					pendingObject.PendingSyncMask, pendingObject.KnownPlayerMask, pendingObject.RecipientSyncFlags[17],
					wantPending, wantKnown, wantFlags)
			}
		})
	}
}
