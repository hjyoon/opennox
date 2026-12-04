package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func EnableServerRuleFlags_409E70(value int) {
	enableServerRuleFlags_409E70(int32(value))
}

func WeaponEquipBitForTitle_415960(name string) uint32 {
	return titleToMask415960(titleWeapon415960, unsafe.Pointer(alloc.InternCString16(name)))
}

func ArmorEquipBitForTitle_415DA0(name string) uint32 {
	return titleToMask415960(titleArmor415960, unsafe.Pointer(alloc.InternCString16(name)))
}
