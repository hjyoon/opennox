package legacy

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

// Exercise the order observed at GAME.EXE 0052B9B4, including following the
// current inventory link after a real equip call re-enters the game services.
func TestNPCMapPostambleOriginal52ADE0(t *testing.T) {
	const savedFrame = 79
	for _, tc := range []struct {
		name         string
		read, host   bool
		missingType  bool
		bowFirst     bool
		changeLink   bool
		wantArmor    []uint16
		wantWeapon   uint32
		wantEquipped [5]bool
	}{
		{name: "write", host: true, wantEquipped: [5]bool{true, false, true, true, true}},
		{name: "read on client", read: true, wantEquipped: [5]bool{true, false, true, true, true}},
		{name: "read on host", read: true, host: true, wantArmor: []uint16{0, 2, 3, 4}, wantEquipped: [5]bool{true, false, true, true, true}},
		{name: "read on host changes next link", read: true, host: true, changeLink: true, wantArmor: []uint16{0, 2, 4}, wantEquipped: [5]bool{true, false, true, true, true}},
		{name: "read on host with bow first", read: true, host: true, bowFirst: true, wantArmor: []uint16{2, 3, 4}, wantWeapon: 4, wantEquipped: [5]bool{false, true, true, true, true}},
		{name: "read stops at unknown inventory type", read: true, host: true, missingType: true, wantEquipped: [5]bool{true, true, true, true, true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			owner, update := newMonsterActionDataTestObject(t)
			world := owner.Server()
			owner.ObjSubClass = object.SubClass(object.MonsterNPC)
			oldGame, oldGetServer := noxflags.GetGame(), GetServer
			oldArmor, oldWeapon := objectNPCArmorEquipFlags, objectNPCWeaponEquipFlags
			t.Cleanup(func() {
				noxflags.ResetGame()
				noxflags.SetGame(oldGame)
				GetServer = oldGetServer
				objectNPCArmorEquipFlags, objectNPCWeaponEquipFlags = oldArmor, oldWeapon
			})
			noxflags.ResetGame()
			if tc.host {
				noxflags.SetGame(noxflags.GameHost)
			}
			GetServer = func() Server { return &playerAttackLegacyServer538960{srv: world} }
			items := [5]server.Object{
				{ObjClass: object.ClassArmor, ObjSubClass: object.SubClass(object.ArmorShield)},
				{ObjClass: object.ClassWeapon, ObjSubClass: object.SubClass(object.WeaponBow)},
				{ObjClass: object.ClassArmor, ObjSubClass: object.SubClass(object.ArmorPants)},
				{ObjClass: object.ClassArmor, ObjSubClass: object.SubClass(object.ArmorBack)},
				{ObjClass: object.ClassArmor, ObjSubClass: object.SubClass(object.ArmorBoots)},
			}
			var modifiers [len(items)]server.ModifierInitData
			for i := range items {
				items[i].TypeInd, items[i].InvHolder = uint16(i), owner
				items[i].InitData = unsafe.Pointer(&modifiers[i])
				items[i].ObjFlags = object.FlagEquipped
				if i+1 < len(items) {
					items[i].InvNextItem = &items[i+1]
				}
			}
			owner.InvFirstItem = &items[0]
			if tc.bowFirst {
				owner.InvFirstItem = &items[1]
				items[1].InvNextItem = &items[0]
				items[0].InvNextItem = &items[2]
			}
			var armorVisits []uint16
			objectNPCArmorEquipFlags = func(item *server.Object) uint32 {
				if owner.StateFrame != 0 || owner.TakeMonsterActionRefs() != nil || update.WeaponEquipFlags != tc.wantWeapon {
					t.Error("equipment replay ran out of order")
				}
				armorVisits = append(armorVisits, item.TypeInd)
				if tc.changeLink && item == &items[2] {
					item.InvNextItem = &items[4]
				}
				return 0
			}
			objectNPCWeaponEquipFlags = func(*server.Object) uint32 { return 4 }

			path := filepath.Join(t.TempDir(), "npc-inventory.bin")
			mode := cryptfile.WriteOnly
			if tc.read {
				mode = cryptfile.ReadOnly
				var payload []byte
				if tc.missingType {
					const name = "UnknownNPCInventoryItem"
					payload = append([]byte{byte(len(name))}, name...)
					owner.StateFrame = 1
				}
				if err := os.WriteFile(path, payload, 0o600); err != nil {
					t.Fatal(err)
				}
			} else {
				owner.StateFrame = 5
			}
			cf, err := cryptfile.OpenFile(path, mode, -1)
			if err != nil {
				t.Fatal(err)
			}
			defer cf.Close()
			refs := &server.MonsterActionRefs{Current: 19}
			err = finishNPCMapTransfer52ADE0(cf, owner, 59, refs, savedFrame)
			if (err != nil) != tc.missingType {
				t.Fatalf("inventory result = %v, want failure %t", err, tc.missingType)
			}
			var wantRefs *server.MonsterActionRefs
			if tc.read && !tc.missingType {
				wantRefs = refs
			}
			if got := owner.TakeMonsterActionRefs(); got != wantRefs {
				t.Errorf("unexpected action references after inventory replay: %v", got)
			}
			wantFrame := uint32(savedFrame)
			if tc.missingType {
				wantFrame = 1
			}
			if owner.StateFrame != wantFrame || !slices.Equal(armorVisits, tc.wantArmor) || update.WeaponEquipFlags != tc.wantWeapon {
				t.Errorf("frame = %d, armor visits = %v, weapon flags = %d, want %d/%v/%d", owner.StateFrame, armorVisits, update.WeaponEquipFlags, wantFrame, tc.wantArmor, tc.wantWeapon)
			}
			for i, equipped := range tc.wantEquipped {
				if items[i].ObjFlags.Has(object.FlagEquipped) != equipped {
					t.Errorf("item %d equipped flag = %v, want %t", i, items[i].ObjFlags, equipped)
				}
			}
		})
	}
}
