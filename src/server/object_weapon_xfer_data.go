package server

import "unsafe"

// GAME.EXE 0050E718 prices flagged equipment at one gold in a Quest sale.
const itemResaleMinimumInQuest = 1

// WeaponArmorUpdateData is the exact fixed-width eight-byte record registered
// for WeaponArmorUpdate and DamageRoundoffUpdate. WeaponXfer and ArmorXfer
// transfer ResaleFlags as a DWORD in their current save formats.
type WeaponArmorUpdateData struct {
	DurabilityCarryBits uint32 // PE32 +0x00. GAME.EXE 004E15CE adds the fractional carry and 004E15EF stores the remainder.
	ResaleFlags         uint32 // PE32 +0x04. Set at 004EF7BC for granted gear and tested at 0050E718 in Quest sales.
}

var (
	_ = [1]struct{}{}[8-unsafe.Sizeof(WeaponArmorUpdateData{})]
	_ = [1]struct{}{}[0-unsafe.Offsetof(WeaponArmorUpdateData{}.DurabilityCarryBits)]
	_ = [1]struct{}{}[4-unsafe.Offsetof(WeaponArmorUpdateData{}.ResaleFlags)]
)

func (obj *Object) UpdateDataWeaponArmor() *WeaponArmorUpdateData {
	// Preserve the raw entry pointer and the original nil-fault boundary.
	return (*WeaponArmorUpdateData)(obj.UpdateData)
}
