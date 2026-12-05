package server

import (
	"strings"

	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// weaponRecord represents a 12-byte PE32 table entry at GAME.EXE 0058F128.
type weaponRecord struct {
	ThingID  string // PE32 +0x00. Thing identifier returned by 004159DD.
	TypeInd  int    // PE32 +0x04. Type index returned by 0041586D.
	EquipBit uint32 // PE32 +0x08. Equipment bit returned by 004158AD.
}

type serverWeapons struct {
	table [PlayerWeaponCnt]weaponRecord
	sm    *strman.StringManager
	ready bool
}

func (s *Server) EnableAllWeaponTypes_4537F0() {
	for i := 0; i < PlayerWeaponCnt; i++ {
		if ind := s.Weapons.WeaponTypeIndexForEquipBit_415840(1 << i); ind != 0 {
			s.Types.ByInd(ind).SetAllowed(true)
		}
	}
}

func (s *Server) WeaponTypeByThingID_415A30(thingID string) *ObjectType {
	equipBit := s.Weapons.WeaponEquipBitForThingID_415910(thingID)
	if equipBit == 0 {
		return nil
	}
	typeIndex := s.Weapons.WeaponTypeIndexForEquipBit_415840(equipBit)
	if typeIndex == 0 {
		return nil
	}
	return s.Types.ByInd(typeIndex)
}

func (s *Server) InitializeWeaponTypeTable_4157C0() {
	if s.Weapons.ready {
		return
	}
	s.Weapons.sm = s.Strings()
	s.Weapons.table = weaponTable
	for i := range s.Weapons.table {
		it := &s.Weapons.table[i]
		if noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameHost) {
			it.TypeInd = s.Types.IndByID(it.ThingID)
		} else {
			it.TypeInd = s.Types.ClientTypeByID(it.ThingID)
		}
	}
	s.Weapons.ready = true
}

func (s *serverWeapons) WeaponTypeIndexForEquipBit_415840(bit uint32) int {
	for i := range s.table {
		it := &s.table[i]
		if it.EquipBit == bit {
			return it.TypeInd
		}
	}
	return 0
}

func (s *serverWeapons) WeaponEquipBitForTypeIndex_415880(typeIndex int) uint32 {
	for i := range s.table {
		it := &s.table[i]
		if it.TypeInd == typeIndex {
			return it.EquipBit
		}
	}
	return 0
}

func (s *serverWeapons) WeaponEquipBitForThingID_415910(thingID string) uint32 {
	thingID = strings.ToLower(thingID)
	for i := range s.table {
		it := &s.table[i]
		if strings.ToLower(it.ThingID) == thingID {
			return it.EquipBit
		}
	}
	return 0
}

func (s *serverWeapons) Nox_xxx_weaponInventoryEquipFlags_415820(item *Object) uint32 {
	if item == nil {
		return 0
	}
	return s.WeaponEquipBitForTypeIndex_415880(int(item.TypeInd))
}

func (s *serverWeapons) WeaponThingIDForEquipBit_4159B0(bit uint32) string {
	for i := range s.table {
		it := &s.table[i]
		if it.EquipBit == bit {
			return it.ThingID
		}
	}
	return ""
}

var weaponTable = [PlayerWeaponCnt]weaponRecord{
	{"Bow", 0, 0x4},
	{"CrossBow", 0, 0x8},
	{"Longsword", 0, 0x200},
	{"GreatSword", 0, 0x400},
	{"MorningStar", 0, 0x800},
	{"BattleAxe", 0, 0x1000},
	{"OgreAxe", 0, 0x2000},
	{"Sword", 0, 0x100},
	{"WarHammer", 0, 0x4000},
	{"RoundChakram", 0, 0x40},
	{"FanChakram", 0, 0x80},
	{"Quiver", 0, 0x2},
	{"StaffWooden", 0, 0x8000},
	{"SulphorousFlareWand", 0, 0x10000},
	{"SulphorousShowerWand", 0, 0x20000},
	{"LesserFireballWand", 0, 0x80000},
	{"DemonsBreathWand", 0, 0x80000},
	{"DeathRayWand", 0, 0x400000},
	{"InfinitePainWand", 0, 0x200000},
	{"FireStormWand", 0, 0x100000},
	{"ForceWand", 0, 0x40000},
	{"OblivionHalberd", 0, 0x800000},
	{"OblivionHeart", 0, 0x1000000},
	{"OblivionWierdling", 0, 0x2000000},
	{"OblivionOrb", 0, 0x4000000},
	{"Flag", 0, 0x1},
}
