package opennox

import (
	"fmt"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"
	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/asm"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestClassicScriptPickupChecksCarryForGoldAndPreservesResult(t *testing.T) {
	world := scriptNSRoamFlagServer515C80(t)
	world.FreeObjectTypes()
	t.Cleanup(world.FreeObjectTypes)
	worth := 7
	for _, name := range []string{"Gold", "QuestGoldPile", "QuestGoldChest", "Glyph", "ScriptPickupSpare"} {
		if err := world.Types.ReadObjectType(&things.Thing{
			Name: name, Class: []things.Class{"SIMPLE"}, Price: &worth,
		}); err != nil {
			t.Fatal(err)
		}
	}
	legacy.ClearScriptObjectCache_511E20()
	t.Cleanup(legacy.ClearScriptObjectCache_511E20)
	if got := runClassicMapTargetBuiltin(t, world, "Missing", "", asm.BuiltinPickup, 1, 999, 998); got != 0 {
		t.Fatalf("missing handles returned %#x, want zero", got)
	}
	if got := world.noxScript.pickupTypes; got != (scriptPickupTypeIndices{1, 2, 3}) {
		t.Fatalf("pickup type indices after missing handles = %+v, want 1, 2 and 3", got)
	}

	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameModeCoop)
	world.SetFrame(183)
	world.Rand.Logic.Reset(5)
	if world.Walls.InitHigh() == 0 {
		t.Fatal("initialize empty wall grid")
	}
	t.Cleanup(world.Walls.Free)
	if !world.Objs.InitHigh(3) {
		t.Fatal("initialize object pool")
	}
	pickupFrame := memmap.PtrUint32(0x5D4594, legacy.CoopPickupFrameOffset_81B130)
	glyphType := memmap.PtrUint32(0x5D4594, 0x81B13C-0x5D4594)
	previousFrame, previousGlyph := *pickupFrame, *glyphType
	previousCount, previousWarning := legacy.CoopPickupCount_81B134(), legacy.CoopCarryLimitWarned_81B138()
	t.Cleanup(func() {
		*pickupFrame, *glyphType = previousFrame, previousGlyph
		legacy.SetCoopPickupCount_81B134(previousCount)
		legacy.SetCoopCarryLimitWarned_81B138(int(previousWarning))
	})
	*pickupFrame, *glyphType = world.Frame(), 0
	legacy.SetCoopPickupCount_81B134(80)
	legacy.SetCoopCarryLimitWarned_81B138(1)

	holder := world.Objs.NewObject(&server.ObjectType{})
	incoming := world.Objs.NewObject(world.Types.ByID("Gold"))
	spare := world.Objs.NewObject(world.Types.ByID("ScriptPickupSpare"))
	if holder == nil || incoming == nil || spare == nil {
		t.Fatal("allocate pickup test objects")
	}
	holder.ObjClass, holder.CarryCapacity = object.ClassPlayer, 16
	holder.TypeInd, holder.ScriptIDVal, incoming.ScriptIDVal = spare.TypeInd, 21, 22
	holder.WorldPosition = types.Ptf(1200.25, 1550.625)
	holder.ObjNext, holder.InvFirstItem, spare.InvHolder = incoming, spare, holder
	world.Objs.List = holder
	incoming.ScriptPickup.Func = -1

	dropKey, pickupKey := new(byte), new(byte)
	spare.Drop.Ptr, incoming.Pickup.Ptr = unsafe.Pointer(dropKey), unsafe.Pointer(pickupKey)
	drops, pickups := 0, 0
	server.RegisterObjectDrop(fmt.Sprintf("classic-script-carry-%p", dropKey), unsafe.Pointer(dropKey),
		func(gotHolder, item *server.Object, point *types.Pointf) int32 {
			if gotHolder != holder || item != spare || point == nil {
				t.Fatalf("carry drop = %p, %p, %p", gotHolder, item, point)
			}
			drops++
			return 1
		})
	server.RegisterObjectPickupResult(fmt.Sprintf("classic-script-pickup-%p", pickupKey), unsafe.Pointer(pickupKey),
		func(gotHolder, item *server.Object, reportPickup, reportEquip int32) int32 {
			if gotHolder != holder || item != incoming || reportPickup != 1 || reportEquip != 1 {
				t.Fatalf("pickup = %p, %p, %d, %d", gotHolder, item, reportPickup, reportEquip)
			}
			if drops != 1 {
				t.Errorf("carry checks dropped %d items before placement, want one", drops)
			}
			pickups++
			item.TypeInd = spare.TypeInd
			return -2
		})

	got := runClassicMapTargetBuiltin(t, world, "Pickup", "", asm.BuiltinPickup, 1, 21, 22)
	if count := legacy.CoopPickupCount_81B134(); count != 80 || got != 0xfffffffe || pickups != 1 {
		t.Errorf("Pickup returned %#x, count %d, calls %d, want 0xfffffffe, 80 and one call", got, count, pickups)
	}
}
