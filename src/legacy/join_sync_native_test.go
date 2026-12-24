//go:build cgo

package legacy

import (
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestJoinMinimapRevealNativeCEntry4DE380(t *testing.T) {
	s := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(s.Close)
	oldServer := GetServer
	GetServer = func() Server { return &chatLegacyServer528AC0{srv: s} }
	ballID, crownID := memmap.PtrUint32(0x5D4594, 1563284), memmap.PtrUint32(0x5D4594, 1563272)
	oldBall, oldCrown := *ballID, *crownID
	*ballID, *crownID = 221, 223
	t.Cleanup(func() {
		GetServer = oldServer
		*ballID, *crownID = oldBall, oldCrown
	})

	objs, free := alloc.Make([]server.Object{}, 5)
	t.Cleanup(free)
	ball, crown := &objs[0], &objs[1]
	ball.TypeInd, ball.ObjFlags = 221, object.FlagActive
	crown.TypeInd, crown.ObjFlags = 223, object.FlagActive
	objs[2].TypeInd = 221
	objs[3].TypeInd, objs[3].ObjFlags = 224, object.FlagActive
	objs[4].TypeInd, objs[4].ObjFlags = 223, object.FlagActive
	for i := 0; i < 3; i++ {
		objs[i].ObjNext = &objs[i+1]
	}
	s.Objs.SetObjects(&objs[0])
	s.Objs.Pending = &objs[4]
	const index = 7
	t.Cleanup(func() {
		for i := range objs {
			s.Players.UnmarkMinimapObject_417300(index, &objs[i], ^uint32(0))
		}
	})
	s.Players.MarkMinimapObject_417190(index, ball, 2)
	if got := callJoinMinimapRevealC(index); got != 0 {
		t.Fatalf("minimap reveal returned %d, want 0", got)
	}
	player := s.Players.ByIndRaw(index)
	head := player.MinimapTrackHead
	if player.MinimapTrackCount() != 2 || head == nil || head.Object != crown || head.Reasons != 1 ||
		head.Next.Object != ball || head.Next.Reasons != 3 {
		t.Fatal("minimap did not reveal the two active objectives in order")
	}
}

func TestJoinObjectSyncNativeCEntry4DE410(t *testing.T) {
	s := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(func() {
		s.Close()
		s.FreeObjectTypes()
	})
	oldServer := GetServer
	t.Cleanup(func() { GetServer = oldServer })
	GetServer = func() Server { return &chatLegacyServer528AC0{srv: s} }

	const typeName = "MapReadySyncProbe"
	s.FreeObjectTypes()
	if err := s.Types.ReadObjectType(&things.Thing{Name: typeName}); err != nil {
		t.Fatal(err)
	}
	if !s.Objs.InitHigh(8) {
		t.Fatal("could not initialize the object pool")
	}
	var objs [3]*server.Object
	for i, class := range []object.Class{object.ClassImmobile, object.ClassClientPersist, object.ClassMonster} {
		obj := s.NewObjectByTypeID(typeName)
		if obj == nil {
			t.Fatal("could not create the world object")
		}
		obj.ObjClass, obj.SyncAnimFrame, obj.Buffs = class, 1, 0x100000
		if i != 0 {
			objs[i-1].ObjNext = obj
		}
		objs[i] = obj
	}
	s.Objs.SetObjects(objs[0])

	for _, index := range []int32{0, 31} {
		mask := uint32(1) << index
		for _, obj := range objs {
			obj.KnownPlayerMask = 0xffffffff
			obj.PendingSyncMask = 0x01000100
			for p := range obj.RecipientSyncFlags {
				obj.RecipientSyncFlags[p] = 0x76543abc
			}
		}
		callJoinObjectSyncC(index)
		for i, obj := range objs {
			wantKnown, wantSync := uint32(0xffffffff), uint32(0x00810abc)
			if i == 2 {
				wantKnown &^= mask
				wantSync = 0xabc
			}
			if obj.KnownPlayerMask != wantKnown || obj.PendingSyncMask != 0x01000100|mask || obj.RecipientSyncFlags[index] != wantSync {
				t.Fatalf("client %d, object %d masks = %x %x %x", index, i, obj.KnownPlayerMask, obj.PendingSyncMask, obj.RecipientSyncFlags[index])
			}
			for other, value := range obj.RecipientSyncFlags {
				if int32(other) != index && value != 0x76543abc {
					t.Fatalf("sync for client %d modified client %d", index, other)
				}
			}
		}
	}
}
