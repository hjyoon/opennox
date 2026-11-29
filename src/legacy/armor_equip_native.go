package legacy

/*
#include "GAME4_3.h"
*/
import "C"

//export nox_xxx_recalculateArmorVal_53E300
func nox_xxx_recalculateArmorVal_53E300(owner *nox_object_t) C.int {
	recalculateEquipmentArmor53E300(asObjectS(owner))
	return 0
}

//export sub_53E3A0
func sub_53E3A0(owner, item *nox_object_t) C.int {
	return C.int(npcArmorDequip53E3A0(asObjectS(owner), asObjectS(item), recalculateEquipmentArmor53E300))
}

//export sub_53E430
func sub_53E430(owner, item *nox_object_t, report, broadcast C.int) C.int {
	return C.int(playerArmorDequip53E430(asObjectS(owner), asObjectS(item), int32(report), int32(broadcast)))
}

//export nox_xxx_NPCEquipArmor_53E520
func nox_xxx_NPCEquipArmor_53E520(owner, item *nox_object_t) C.int {
	return C.int(npcArmorEquip53E520(asObjectS(owner), asObjectS(item), recalculateEquipmentArmor53E300, dequipShieldConflictingWeapons53E600))
}

//export sub_53E600
func sub_53E600(owner *nox_object_t) {
	dequipShieldConflictingWeapons53E600(asObjectS(owner))
}

//export nox_xxx_playerEquipArmor_53E650
func nox_xxx_playerEquipArmor_53E650(owner, item *nox_object_t, report, playSound C.int) C.int {
	return C.int(playerArmorEquip53E650(asObjectS(owner), asObjectS(item), int32(report), playSound != 0))
}
