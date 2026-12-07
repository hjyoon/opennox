package opennox

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicScriptAllegianceUsesActiveHostSlot(t *testing.T) {
	world := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(world.Server.Close)
	world.noxScript.Init(world)
	if !world.Objs.InitHigh(2) {
		t.Fatal("initialize object pool")
	}
	hostUnit := world.Objs.NewObject(&server.ObjectType{})
	creature := world.Objs.NewObject(&server.ObjectType{})
	if hostUnit == nil || creature == nil {
		t.Fatal("allocate host and creature")
	}
	oldGetServer := legacy.GetServer
	legacy.GetServer = func() legacy.Server { return world }
	t.Cleanup(func() { legacy.GetServer = oldGetServer })
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)

	const creatureHandle uint32 = 21
	hostHandle := uint32(0x87654321)
	hostUnit.ObjClass, hostUnit.ScriptIDVal = object.ClassPlayer, int32(hostHandle)
	creature.ObjClass, creature.ScriptIDVal = object.ClassMonster, int32(creatureHandle)
	creature.NetCode, creature.TypeInd = 0x1234, 0x2345
	world.Objs.List = creature
	player := world.Players.ByIndRaw(server.HostPlayerIndex)
	player.Active, player.PlayerUnit = 1, hostUnit
	world.Players.SetHost(player, &server.Object{ScriptIDVal: 99})

	playerUpdate, freePlayerUpdate := alloc.NewHigh(server.PlayerUpdateData{})
	t.Cleanup(freePlayerUpdate)
	playerUpdate.Player = player
	hostUnit.UpdateData = unsafe.Pointer(playerUpdate)
	creatureUpdate, freeCreatureUpdate := alloc.NewHigh(server.MonsterUpdateData{})
	t.Cleanup(freeCreatureUpdate)
	creatureUpdate.CurrentEnemy = hostUnit
	creature.UpdateData = unsafe.Pointer(creatureUpdate)
	t.Cleanup(func() {
		world.Players.UnmarkMinimapObject_417300(server.HostPlayerIndex, creature, 1)
	})

	if got := runClassicMapTargetBuiltin(t, world, "GetHostUnit", "", asm.BuiltinGetHost, 1); got != hostHandle {
		t.Fatalf("GetHost = %#08x, want %#08x", got, hostHandle)
	}
	player.PlayerInd = 19
	runClassicMapTargetBuiltin(t, world, "MissingTarget", "", asm.BuiltinMakeFriendly, 0, 999)
	if player.PlayerInd != server.HostPlayerIndex {
		t.Fatal("MakeFriendly skipped the slot lookup for an unresolved target")
	}
	runClassicMapTargetBuiltin(t, world, "Friendly", "", asm.BuiltinMakeFriendly, 0, creatureHandle)
	if creature.ObjOwner != hostUnit || hostUnit.OwnedFirst != creature || creature.ObjSubClass != 0x100 ||
		creatureUpdate.CurrentEnemy != nil {
		t.Fatal("MakeFriendly did not set migration and link the creature to the active host")
	}
	runClassicMapTargetBuiltin(t, world, "Enemy", "", asm.BuiltinMakeEnemy, 0, creatureHandle)
	if creature.ObjOwner != nil || hostUnit.OwnedFirst != nil || creature.ObjSubClass != 0 {
		t.Fatal("MakeEnemy did not clear migration and unlink the creature")
	}

	var packets [][]byte
	world.NetSendPacketXxx = func(recipient int, packet []byte, related *server.Object, remove, mode int) int {
		if recipient != server.HostPlayerIndex || related != nil || remove != 1 || mode != server.ImportantPacketSequenced {
			t.Fatalf("unexpected creature monitoring packet arguments: %d %p %d %d", recipient, related, remove, mode)
		}
		packets = append(packets, bytes.Clone(packet))
		return 1
	}
	runClassicMapTargetBuiltin(t, world, "BecomePet", "", asm.BuiltinBecomePet, 0, creatureHandle)
	if creature.ObjOwner != hostUnit || creature.ObjSubClass != 0x80 ||
		player.MinimapTrackHead == nil || player.MinimapTrackHead.Object != creature {
		t.Fatal("BecomePet did not set ownership and minimap monitoring for the active host")
	}
	runClassicMapTargetBuiltin(t, world, "ReleasePet", "", asm.BuiltinBecomeEnemy, 0, creatureHandle)
	if creature.ObjOwner != nil || creature.ObjSubClass != 0 || player.MinimapTrackHead != nil {
		t.Fatal("BecomeEnemy did not clear ownership and minimap monitoring")
	}
	if len(packets) != 2 || !bytes.Equal(packets[0], []byte{0xdb, 0x34, 0x12, 0x45, 0x23}) ||
		!bytes.Equal(packets[1], []byte{0xdc, 0x34, 0x12}) {
		t.Fatalf("creature monitoring packets = %x", packets)
	}

	creatureUpdate.StatusFlags = object.MonStatusSummoned
	if got := runClassicMapTargetBuiltin(t, world, "SummonedCreature", "", asm.BuiltinIsSummoned, 1, creatureHandle); got != 1 {
		t.Fatalf("IsSummoned = %d, want 1", got)
	}
	player.Active = 0
	if got := runClassicMapTargetBuiltin(t, world, "InactiveHost", "", asm.BuiltinGetHost, 1); got != 0 {
		t.Fatalf("GetHost with an inactive slot = %#08x, want 0", got)
	}
}
