package server

import (
	"strings"

	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// armorRecord represents a 24-byte PE32 table entry at GAME.EXE 0058F820.
type armorRecord struct {
	ThingID          string    // PE32 +0x00. Thing identifier compared by 00415E0D.
	DisplayNameKey   strman.ID // PE32 +0x04. Localized name key read by 00415BB5.
	TypeInd          int       // PE32 +0x08. Resolved by 00415AE2 or 00415AF8.
	EquipBit         uint32    // PE32 +0x0C. Equipment bit returned by 00415D3D.
	DestroyedThingID string    // PE32 +0x10. Thing identifier of the broken item.
	DestroyedTypeInd int       // PE32 +0x14. Resolved by 00415B03 and read by 00415B4D.
}

type serverArmor struct {
	table [PlayerArmorCnt]armorRecord
	sm    *strman.StringManager
	ready bool
}

func (s *Server) EnableAllArmorTypes_4537F0() {
	for i := 0; i < PlayerArmorCnt; i++ {
		if ind := s.Armor.ArmorTypeIndexForEquipBit_415CD0(1 << i); ind != 0 {
			s.Types.ByInd(ind).SetAllowed(true)
		}
	}
}

func (s *Server) ArmorTypeByThingID_415EC0(thingID string) *ObjectType {
	equipBit := s.Armor.ArmorEquipBitForThingID_415DF0(thingID)
	if equipBit == 0 {
		return nil
	}
	typeIndex := s.Armor.ArmorTypeIndexForEquipBit_415CD0(equipBit)
	if typeIndex == 0 {
		return nil
	}
	return s.Types.ByInd(typeIndex)
}

func (s *Server) InitializeArmorTypeTable_415AB0() {
	if s.Armor.ready {
		return
	}
	s.Armor.sm = s.Strings()
	s.Armor.table = armorTable
	for i := range s.Armor.table {
		it := &s.Armor.table[i]
		if it.DestroyedThingID == "" {
			it.DestroyedThingID = "INVALID"
		}
		if noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameHost) {
			it.TypeInd = s.Types.IndByID(it.ThingID)
			it.DestroyedTypeInd = s.Types.IndByID(it.DestroyedThingID)
		} else {
			it.TypeInd = s.Types.ClientTypeByID(it.ThingID)
			it.DestroyedTypeInd = s.Types.ClientTypeByID(it.DestroyedThingID)
		}
		if it.TypeInd == 0 {
			s.Log.Error("cannot find type ID for armor", "id", it.ThingID)
		}
	}
	s.Armor.ready = true
}

func (s *serverArmor) armorTableIndexForObject_415C90(item *Object) int {
	for i := range s.table {
		it := &s.table[i]
		if it.TypeInd == int(item.TypeInd) {
			return i
		}
	}
	return -1
}

func (s *serverArmor) ArmorTypeIndexForEquipBit_415CD0(bit uint32) int {
	for i := range s.table {
		it := &s.table[i]
		if it.EquipBit == bit {
			return it.TypeInd
		}
	}
	return 0
}

func (s *serverArmor) ArmorEquipBitForTypeIndex_415D10(typeIndex int) uint32 {
	for i := range s.table {
		it := &s.table[i]
		if it.TypeInd == typeIndex {
			return it.EquipBit
		}
	}
	return 0
}

func (s *serverArmor) Nox_xxx_unitArmorInventoryEquipFlags_415C70(item *Object) uint32 {
	tableIndex := s.armorTableIndexForObject_415C90(item)
	if tableIndex < 0 {
		return 0
	}
	return s.table[tableIndex].EquipBit
}

func (s *serverArmor) ArmorEquipBitForThingID_415DF0(thingID string) uint32 {
	thingID = strings.ToLower(thingID)
	for i := range s.table {
		it := &s.table[i]
		if strings.ToLower(it.ThingID) == thingID {
			return it.EquipBit
		}
	}
	return 0
}

func (s *serverArmor) ArmorThingIDForEquipBit_415E40(bit uint32) string {
	for i := range s.table {
		it := &s.table[i]
		if it.EquipBit == bit {
			return it.ThingID
		}
	}
	return ""
}

func (s *serverArmor) ArmorDisplayName_415B60(item *Object) string {
	for i := range s.table {
		it := &s.table[i]
		if it.TypeInd == int(item.TypeInd) {
			return s.sm.GetStringInFile(it.DisplayNameKey, "ArmrLook.c")
		}
	}
	return s.sm.GetStringInFile("result:ERROR", "ArmrLook.c")
}

var armorTable = [PlayerArmorCnt]armorRecord{
	{"LeatherArmor", "LeatherArmorName", 0, 0x8000, "LeatherArmorDestroyed", 0},
	{"ChainTunic", "ChainTunicName", 0, 0x10000, "", 0},
	{"Breastplate", "SteelBreastplateName", 0, 0x20000, "BreastplateDestroyed", 0},
	{"LeatherHelm", "LeatherHelmetName", 0, 0x200000, "LeatherHelmDestroyed", 0},
	{"SteelHelm", "SteelHelmetName", 0, 0x400000, "SteelHelmDestroyed", 0},
	{"SteelShield", "SteelShieldName", 0, 0x2000000, "SteelShieldDestroyed", 0},
	{"WoodenShield", "WoodenShieldName", 0, 0x1000000, "WoodenShieldDestroyed", 0},
	{"StreetShirt", "StreetShirtName", 0, 0x400, "", 0},
	{"StreetPants", "StreetPantsName", 0, 0x4, "", 0},
	{"StreetSneakers", "StreetSneakersName", 0, 0x1, "", 0},
	{"LeatherBoots", "LeatherBootsName", 0, 0x40, "", 0},
	{"LeatherArmoredBoots", "LeatherArmoredBootsName", 0, 0x80, "", 0},
	{"PlateBoots", "PlateBootsName", 0, 0x100, "", 0},
	{"MedievalPants", "MedievalPantsName", 0, 0x8, "", 0},
	{"LeatherLeggings", "LeatherLeggingsName", 0, 0x10, "", 0},
	{"ChainLeggings", "ChainLeggingsName", 0, 0x20, "", 0},
	{"PlateLeggings", "PlateLeggingsName", 0, 0x200, "", 0},
	{"MedievalShirt", "MedievalShirtName", 0, 0x800, "", 0},
	{"WizardRobe", "WizardRobeName", 0, 0x4000, "", 0},
	{"LeatherArmbands", "LeatherArmbandsName", 0, 0x1000, "", 0},
	{"PlateArms", "PlateArmsName", 0, 0x2000, "", 0},
	{"MedievalCloak", "MedievalCloakName", 0, 0x2, "", 0},
	{"ChainCoif", "ChainCoifName", 0, 0x40000, "", 0},
	{"WizardHelm", "WizardHelmName", 0, 0x80000, "", 0},
	{"ConjurerHelm", "ConjurerHelmName", 0, 0x100000, "", 0},
	{"OrnateHelm", "OrnateHelmName", 0, 0x800000, "", 0},
}
