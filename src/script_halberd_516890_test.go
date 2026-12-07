package opennox

import (
	"fmt"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/server"
)

func TestClassicScriptHalberdUsesActiveHostSlot(t *testing.T) {
	world := scriptNSRoamFlagServer515C80(t)
	world.FreeObjectTypes()
	t.Cleanup(world.FreeObjectTypes)
	if !world.Objs.InitHigh(8) {
		t.Fatal("initialize object pool")
	}

	holder := &server.Object{ObjClass: object.ClassPlayer, CarryCapacity: 16}
	player := world.Players.ByIndRaw(server.HostPlayerIndex)
	player.Active, player.PlayerUnit = 1, holder
	world.Players.SetHost(player, &server.Object{ObjClass: object.ClassPlayer, CarryCapacity: 16})

	var received []string
	pickup := unsafe.Pointer(new(byte))
	server.RegisterObjectPickupResult(fmt.Sprintf("ClassicHalberdTestPickup-%p", pickup), pickup,
		func(owner, item *server.Object, reportPickup, reportEquip int32) int32 {
			if owner != holder || reportPickup != 1 || reportEquip != 1 {
				t.Fatalf("pickup owner = %p, reports = %d/%d, want %p and 1/1", owner, reportPickup, reportEquip, holder)
			}
			received = append(received, world.Types.ByInd(int(item.TypeInd)).ID())
			return 1
		})
	typeIDs := []string{"OblivionHalberd", "OblivionHeart", "OblivionWierdling", "OblivionOrb"}
	for _, typeID := range typeIDs {
		if err := world.Types.ReadObjectType(&things.Thing{Name: typeID, Class: []things.Class{"SIMPLE"}}); err != nil {
			t.Fatal(err)
		}
		world.Types.ByID(typeID).Pickup.Ptr = pickup
	}
	for level, want := range typeIDs {
		player.PlayerInd = 19
		runClassicMapTargetBuiltin(t, world, "SetHalberd", "", asm.BuiltinSetHalberd, 0, uint32(level))
		if player.PlayerInd != server.HostPlayerIndex || len(received) != level+1 || received[level] != want {
			t.Fatalf("level %d set host index %d and created %v, want slot 31 and %s", level, player.PlayerInd, received, want)
		}
	}
}
