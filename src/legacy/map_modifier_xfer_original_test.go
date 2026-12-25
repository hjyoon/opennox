package legacy

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type originalEquipmentDurabilityCase struct {
	RestoreSoloMapPending int32
	UseSoloSaveMap        int32
	AnyPlayerSaveLoading  int32
	DefinitionDurability  *uint32
	Calls                 []string
}

// The original entrypoints transfer modifiers, equipment or flag fields, and
// the inventory count. The fixture supplies definition and game mode services
// as well as the inventory loader's result.
func TestOriginalMapModifierTransfers(t *testing.T) {
	testOriginalMapObjectTransfers(t, "NOX_ORIGINAL_MAP_MODIFIER_XFER", "testdata/map_modifier_xfer_original.json", 68)
}

func runOriginalMapModifierXferCase(t *testing.T, cf *cryptfile.CryptFile, obj *server.Object, tc originalMapObjectXferCase, transferInventory func(uint16, *server.Object, int32) int32) (int32, []uint32) {
	t.Helper()
	noxflags.SetGame(tc.Flags)
	const typeName = "MapModifierFixture"
	types := &obj.Server().Types
	if types.ByID(typeName) == nil {
		if err := types.ReadObjectType(&things.Thing{Name: typeName}); err != nil {
			t.Fatal(err)
		}
	}
	obj.TypeInd = uint16(types.IndByID(typeName))
	names := [...]string{"FixtureQuality", "FixtureMaterial", "FixtureColor", "FixtureWear"}
	ids := make(map[string]int32, len(names))
	effects := make(map[int32]*server.ModifierEff, len(names))
	for i, name := range names {
		ptr, freeName := alloc.CStringHigh(name)
		t.Cleanup(freeName)
		effect := new(server.ModifierEff)
		// The original and native effect records both start with the name pointer.
		*(**byte)(effect.C()) = ptr
		id := int32(i + 17)
		ids[name], effects[id] = id, effect
	}
	initData := &server.ModifierInitData{}
	for i, name := range tc.Slots {
		initData.Modifiers[i] = effects[ids[name]]
	}
	obj.InitData = unsafe.Pointer(initData)

	var lookups, applied []string
	var tail uint32
	modifierIDByName := func(name string) int32 {
		lookups = append(lookups, name)
		if id, ok := ids[name]; ok {
			return id
		}
		return -1
	}
	modifierByID := func(id int32) *server.ModifierEff { return effects[id] }
	applyModifiers := func(gotObj *server.Object, attrs *server.ModifierInitData) {
		if gotObj != obj {
			t.Fatal("applied modifiers to a different object")
		}
		for _, effect := range attrs.Modifiers {
			name := ""
			if effect != nil {
				name = effect.Name()
			}
			applied = append(applied, name)
		}
		tail = attrs.TrailingWord
	}
	health := &server.HealthData{Cur: 73, Baseline: 90, Max: 100}
	update := &server.WeaponArmorUpdateData{DurabilityCarryBits: 0x42540000, ResaleFlags: 0xa1b2c3d4}
	setupEquipment := func(class object.Class) {
		obj.ObjClass = class
		obj.HealthData = health
		obj.UpdateData = unsafe.Pointer(update)
	}
	mode := tc.Durability
	if mode == nil {
		mode = &originalEquipmentDurabilityCase{RestoreSoloMapPending: 1}
	}
	var durabilityCalls []string
	restoreSolo := func() int32 {
		durabilityCalls = append(durabilityCalls, "restore-solo-map-pending")
		return mode.RestoreSoloMapPending
	}
	useSoloSave := func() int32 {
		durabilityCalls = append(durabilityCalls, "use-solo-save-map")
		return mode.UseSoloSaveMap
	}
	questMode := func() bool {
		durabilityCalls = append(durabilityCalls, "quest-mode")
		return noxflags.HasGame(noxflags.GameModeQuest)
	}
	anyPlayerSaveLoading := func() int32 {
		durabilityCalls = append(durabilityCalls, "any-player-save-loading")
		return mode.AnyPlayerSaveLoading
	}
	definition := func(index uint16) *server.Modifier {
		if index != obj.TypeInd {
			t.Fatalf("equipment type = %d, want %d", index, obj.TypeInd)
		}
		durabilityCalls = append(durabilityCalls, "definition")
		if mode.DefinitionDurability == nil {
			return nil
		}
		return &server.Modifier{Durability: *mode.DefinitionDurability}
	}
	setHP := func(target *server.Object, value uint16) {
		if target != obj {
			t.Fatal("applied durability to a different object")
		}
		durabilityCalls = append(durabilityCalls, fmt.Sprintf("set-hp:%d", value))
		target.HealthData.Cur = value
	}
	equipmentFields := func() []uint32 {
		return []uint32{uint32(health.Cur), uint32(health.Baseline), uint32(health.Max), update.ResaleFlags}
	}
	configureEquipment := func(deps *mapEquipmentNativeDeps) {
		deps.modifierIDByName = modifierIDByName
		deps.modifierByID = modifierByID
		deps.applyModifiers = applyModifiers
		deps.restoreSoloMapPending = restoreSolo
		deps.useSoloSaveMap = useSoloSave
		deps.questMode = questMode
		deps.anyPlayerSaveLoading = anyPlayerSaveLoading
		deps.definitionByType = definition
		deps.unitSetHP = setHP
		deps.transferInventory = transferInventory
	}

	var result int32
	var fields []uint32
	switch tc.Kind {
	case "weapon":
		setupEquipment(object.ClassWeapon)
		deps := weaponXferRuntimeDeps4F64A0(obj)
		configureEquipment(&deps)
		result = weaponXferNative4F64A0(cf, obj, deps)
		fields = equipmentFields()
	case "armor":
		setupEquipment(object.ClassArmor)
		deps := armorXferRuntimeDeps4F6860(obj)
		configureEquipment(&deps)
		result = armorXferNative4F6860(cf, obj, deps)
		fields = equipmentFields()
	case "ammo":
		obj.ObjClass = object.ClassWeapon
		use := &server.AmmoUseData{CapacityOrReloadCount: 18, RemainingCharges: 52, InfiniteAmmo: 86}
		obj.UseData.Ptr = unsafe.Pointer(use)
		deps := ammoXferRuntimeDeps4F6B20(obj)
		deps.modifierIDByName, deps.modifierByID, deps.applyModifiers = modifierIDByName, modifierByID, applyModifiers
		deps.transferInventory = transferInventory
		result = ammoXferNative4F6B20(cf, obj, deps)
		fields = []uint32{uint32(use.CapacityOrReloadCount), uint32(use.RemainingCharges), uint32(use.InfiniteAmmo)}
	case "team":
		obj.ObjClass = object.ClassFlag
		flag := &server.FlagUpdateData4EA490{}
		flag.Home.X, flag.Home.Y = math.Float32frombits(0x42540000), math.Float32frombits(0xa1b2c3d4)
		obj.UpdateData = unsafe.Pointer(flag)
		deps := teamXferRuntimeDeps4F6D20(obj)
		deps.modifierIDByName, deps.modifierByID, deps.applyModifiers = modifierIDByName, modifierByID, applyModifiers
		deps.transferInventory = transferInventory
		result = teamXferNative4F6D20(cf, obj, deps)
		fields = []uint32{math.Float32bits(flag.Home.X), math.Float32bits(flag.Home.Y)}
	}

	if !slices.Equal(lookups, tc.Lookups) || !slices.Equal(applied, tc.Applied) {
		t.Errorf("modifier lookups/applied = %q/%q, want %q/%q", lookups, applied, tc.Lookups, tc.Applied)
	}
	if tc.AppliedTail != nil && tail != *tc.AppliedTail {
		t.Errorf("applied modifier suffix = %#x, want %#x", tail, *tc.AppliedTail)
	}
	if tc.Durability != nil && !slices.Equal(durabilityCalls, mode.Calls) {
		t.Errorf("durability calls = %q, want %q", durabilityCalls, mode.Calls)
	}
	return result, fields
}
