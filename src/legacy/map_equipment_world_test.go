package legacy

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	crypt "github.com/opennox/noxcrypt"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func TestMapEquipmentTransferResolvesModifiersInItsWorld(t *testing.T) {
	data := t.TempDir()
	oldData := datapath.Data()
	datapath.SetData(data)
	t.Cleanup(func() { datapath.SetData(oldData) })
	newWorld := func(filename, extra string) *server.Server {
		t.Helper()
		world := server.New(nil, nil, strman.New())
		t.Cleanup(world.Close)
		world.FreeObjectTypes()
		t.Cleanup(world.FreeObjectTypes)
		if err := world.Types.ReadObjectType(&things.Thing{Name: "EquipmentFixture"}); err != nil {
			t.Fatal(err)
		}
		if !world.Objs.Init(1) {
			t.Fatal("allocate equipment")
		}
		plain := []byte("MATERIAL\n" + extra + "FixtureWear\nEND\nFixtureMaterial\nEND\n" +
			"FixtureColor\nEND\nFixtureQuality\nEND\nEND\n")
		wire := cryptFileWire236(t, plain, crypt.ModifierBin, false)
		if err := os.WriteFile(filepath.Join(data, filename), wire, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := world.Modif.LoadModifierDefinitions_412930(filename); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(world.Modif.FreeModifierDefinitions_413060)
		return world
	}
	active := newWorld("active.bin", "ActiveOnly\nEND\n")
	owner := newWorld("owner.bin", "")
	oldRestore := RestoreSoloMapPending_4DB240
	RestoreSoloMapPending_4DB240 = func() bool { return true }
	t.Cleanup(func() { RestoreSoloMapPending_4DB240 = oldRestore })
	fixture, err := os.ReadFile("testdata/map_modifier_xfer_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var records []originalMapObjectXferCase
	if err := json.Unmarshal(fixture, &records); err != nil {
		t.Fatal(err)
	}
	transfers := map[string]struct {
		class object.Class
		run   func(*cryptfile.CryptFile, *server.Object) int32
	}{
		"weapon": {object.ClassWeapon, Nox_xxx_XFerWeaponNative4F64A0},
		"armor":  {object.ClassArmor, Nox_xxx_XFerArmorNative4F6860},
		"ammo":   {object.ClassWeapon, Nox_xxx_XFerAmmoNative4F6B20},
		"team":   {object.ClassFlag, Nox_xxx_XFerTeamNative4F6D20},
	}
	for _, record := range records {
		if record.Name != "round-trip-2" {
			continue
		}
		tc, ok := transfers[record.Kind]
		if !ok {
			continue
		}
		delete(transfers, record.Kind)
		t.Run(record.Kind, func(t *testing.T) {
			input, err := hex.DecodeString(record.Input)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "equipment.dat")
			if err := os.WriteFile(path, input, 0o600); err != nil {
				t.Fatal(err)
			}
			file := cryptFileGlobal236(t, path, cryptfile.ReadOnly, -1)
			setObjectMapRuntimeGlobals4F4530(t, file, mapObjectXferGameFrame)
			GetServer = func() Server { return &objectMapLegacyServer4F4530{srv: active} }
			obj := owner.NewObjectByTypeID("EquipmentFixture")
			if obj == nil {
				t.Fatal("allocate equipment")
			}
			defer owner.Objs.FreeObject(obj)
			obj.ObjClass = tc.class
			obj.InitData = unsafe.Pointer(new(server.ModifierInitData))
			obj.UseData.Ptr = unsafe.Pointer(new(server.AmmoUseData))
			obj.HealthData = &server.HealthData{Cur: 73, Baseline: 90, Max: 100}
			if record.Kind == "team" {
				obj.UpdateData = unsafe.Pointer(new(server.FlagUpdateData4EA490))
			} else {
				obj.UpdateData = unsafe.Pointer(new(server.WeaponArmorUpdateData))
			}
			if result := tc.run(file, obj); result != 1 {
				t.Fatalf("transfer result = %d", result)
			}
			for slot, name := range record.Applied {
				id := owner.Modif.ModifierEffectIndexByName_413290(name)
				want := owner.Modif.ModifierEffectByIndex_413330(id)
				got := obj.InitDataModifier().Modifiers[slot]
				if want == nil || got != want {
					t.Errorf("slot %d (%s) = %p, want owning modifier %p", slot, name, got, want)
				}
			}
		})
	}
	if len(transfers) != 0 {
		t.Fatalf("missing original records for %v", transfers)
	}
}

var transferInventoryWorldXfer struct {
	register sync.Once
	token    byte
}

func TestMapInventoryTransferAllocatesItemsInItsWorld(t *testing.T) {
	xfer := unsafe.Pointer(&transferInventoryWorldXfer.token)
	transferInventoryWorldXfer.register.Do(func() {
		server.RegisterObjectXferGo("TransferInventoryWorldXfer", xfer, func(*server.Object, unsafe.Pointer) int32 { return 1 })
	})
	newWorld := func(names ...string) *server.Server {
		t.Helper()
		world := server.New(nil, nil, strman.New())
		t.Cleanup(world.Close)
		world.FreeObjectTypes()
		t.Cleanup(world.FreeObjectTypes)
		for _, name := range names {
			if err := world.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
				t.Fatal(err)
			}
			world.Types.ByID(name).Xfer = xfer
		}
		if !world.Objs.Init(2) {
			t.Fatal("allocate inventory")
		}
		return world
	}
	active := newWorld("SharedItem")
	owner := newWorld("ItemHolder", "SharedItem")
	const itemName = "SharedItem"
	typeIndex := owner.Types.IndByID(itemName)
	for _, version := range []struct {
		name, wire string
		modern     bool
	}{{"name", string([]byte{byte(len(itemName))}) + itemName, false}, {"code", "\x25\x00", true}} {
		t.Run(version.name, func(t *testing.T) {
			holder := owner.NewObjectByTypeID("ItemHolder")
			if holder == nil {
				t.Fatal("allocate holder")
			}
			defer owner.Objs.FreeObject(holder)
			path := filepath.Join(t.TempDir(), "inventory.dat")
			if err := os.WriteFile(path, append([]byte(version.wire), 0, 0, 0, 0), 0o600); err != nil {
				t.Fatal(err)
			}
			file := cryptFileGlobal236(t, path, cryptfile.ReadOnly, -1)
			setObjectMapRuntimeGlobals4F4530(t, file, mapObjectXferGameFrame)
			GetServer = func() Server { return &objectMapLegacyServer4F4530{srv: active} }
			previousLookup := MapObjectTypeIndexForCode_42C2B0
			MapObjectTypeIndexForCode_42C2B0 = func(code uint16) int {
				if !version.modern || code != 0x25 {
					t.Fatalf("unexpected type code %d for %s", code, version.name)
				}
				return typeIndex
			}
			t.Cleanup(func() { MapObjectTypeIndexForCode_42C2B0 = previousLookup })
			if version.modern {
				if err := monsterXferInventory4F3E30(file, holder, 60, 1); err != nil {
					t.Fatal(err)
				}
			} else if got := transferMapObjectInventory(file, 59, holder, 1); got != 1 {
				t.Fatalf("inventory transfer = %d", got)
			}
			item := holder.FirstItem()
			if item == nil || item.Server() != owner || item.TypeInd != uint16(typeIndex) || item.InvHolder != holder {
				t.Fatal("the restored inventory item does not belong to the holder's world")
			}
			holder.InvFirstItem = nil
			owner.Objs.FreeObject(item)
		})
	}
}
