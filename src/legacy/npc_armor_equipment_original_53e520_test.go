package legacy

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

type npcArmorEvent53E520 struct {
	Action string
	Item   int
	Armor  uint32
}

func TestNPCArmorEquipmentOriginal53E520(t *testing.T) {
	var original struct {
		OriginalSHA256 string
		Cases          []struct {
			Name   string
			Target int
			Relink bool
			Items  []struct {
				Class         object.Class
				Subclass      object.SubClass
				Equipped      bool
				Armor         *uint32
				Effectiveness *uint32
				Material      *uint32
			}
			Result struct {
				Armor       uint32
				UnarmedWord uint32
				Flags       []uint32
				Next        []int
				Events      []npcArmorEvent53E520
			}
		}
	}
	data, err := os.ReadFile("testdata/npc_armor_equipment_original_53e520.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if original.OriginalSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || len(original.Cases) != 8 {
		t.Fatal("incomplete original NPC equipment observations")
	}
	srv := npcReflectLegacyServer4E17B0(t)
	noxflags.SetGame(noxflags.GameHost)
	srv.FreeObjectTypes()
	t.Cleanup(srv.FreeObjectTypes)
	for _, name := range []string{"Apple", "GreatSword"} {
		if err := srv.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatal(err)
		}
	}
	srv.InitializeWeaponTypeTable_4157C0()
	weaponType := uint16(srv.Types.IndByID("GreatSword"))
	if weaponType == 0 || srv.Weapons.WeaponEquipBitForTypeIndex_415880(int(weaponType))&shieldConflictingWeaponMask == 0 {
		t.Fatal("stock shield-conflicting weapon type is missing")
	}

	for _, sample := range original.Cases {
		t.Run(sample.Name, func(t *testing.T) {
			update := &server.MonsterUpdateData{UnarmedAttackAnimationWord: 0x55aa3355}
			owner := &server.Object{ObjClass: object.ClassMonster, UpdateData: unsafe.Pointer(update)}
			items := make([]server.Object, len(sample.Items))
			itemSlots := make(map[*server.Object]int, len(items))
			previousDefs := srv.Modif.ArmorDefinitions_611C6C
			t.Cleanup(func() { srv.Modif.ArmorDefinitions_611C6C = previousDefs })
			var events []npcArmorEvent53E520
			engagement := new(byte)
			server.RegisterNativeModifEngageEffect(fmt.Sprintf("npc armor fixture %p", engagement), unsafe.Pointer(engagement), nil,
				func(_ *server.ModifierEff, unit, item *server.Object) {
					if unit != owner || itemSlots[item] == 0 {
						t.Fatalf("unexpected equipment callback arguments: %p, %p", unit, item)
					}
					action := "disengage"
					if item.ObjFlags.Has(object.FlagEquipped) {
						action = "engage"
					}
					slot := itemSlots[item]
					events = append(events, npcArmorEvent53E520{Action: action, Item: slot, Armor: update.ArmorAbsorptionBits})
					if sample.Relink && action == "disengage" && slot == 2 {
						items[0].InvNextItem = &items[2]
						items[2].InvNextItem = &items[1]
						items[1].InvNextItem = &items[3]
					}
				})
			probe := &server.ModifierEff{Engage: unsafe.Pointer(engagement), Disengage: unsafe.Pointer(engagement)}
			inventoryLink := &owner.InvFirstItem
			definitionLink := &srv.Modif.ArmorDefinitions_611C6C
			*definitionLink = nil
			for i, input := range sample.Items {
				item := &items[i]
				item.ObjClass, item.ObjSubClass = input.Class, input.Subclass
				item.TypeInd, item.InvHolder = uint16(10+i), owner
				if input.Class.HasAny(object.ClassWeapon | object.ClassWand | object.ClassFlag) {
					item.TypeInd = weaponType
				}
				if input.Equipped {
					item.ObjFlags |= object.FlagEquipped
				}
				attributes := &server.ModifierInitData{}
				attributes.Modifiers[2] = probe
				for slot, bits := range []*uint32{input.Effectiveness, input.Material} {
					if bits != nil {
						attributes.Modifiers[slot] = &server.ModifierEff{Defend: server.ModifierEffFnc{
							Callback: modifierDefendScalarIDs[0],
							FloatArg: math.Float32frombits(*bits),
						}}
					}
				}
				item.InitData = unsafe.Pointer(attributes)
				*inventoryLink = item
				inventoryLink = &item.InvNextItem
				itemSlots[item] = i + 1
				if input.Armor != nil {
					definition := &server.Modifier{TypeInd: uint32(item.TypeInd), DamageCoefficientOrArmor: math.Float32frombits(*input.Armor)}
					*definitionLink = definition
					definitionLink = &definition.Next
				}
			}
			if result := npcArmorEquipNative53E520(owner, &items[sample.Target-1]); result != 1 {
				t.Fatalf("NPC armor equip returned %d, original 1", result)
			}
			if update.ArmorAbsorptionBits != sample.Result.Armor || update.UnarmedAttackAnimationWord != sample.Result.UnarmedWord {
				t.Errorf("armor=%08x animation=%08x, original %08x/%08x",
					update.ArmorAbsorptionBits, update.UnarmedAttackAnimationWord, sample.Result.Armor, sample.Result.UnarmedWord)
			}
			for i, item := range items {
				if uint32(item.ObjFlags) != sample.Result.Flags[i] || itemSlots[item.InvNextItem] != sample.Result.Next[i] {
					t.Errorf("item %d flags=%#x next=%d, original %#x/%d",
						i+1, item.ObjFlags, itemSlots[item.InvNextItem], sample.Result.Flags[i], sample.Result.Next[i])
				}
			}
			var expected []npcArmorEvent53E520
			for _, event := range sample.Result.Events {
				if event.Action != "value" {
					expected = append(expected, event)
				}
			}
			if !slices.Equal(events, expected) {
				t.Errorf("equipment callbacks = %+v, original %+v", events, expected)
			}
		})
	}
}
