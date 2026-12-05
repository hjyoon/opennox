package legacy

/*
#include "GAME3_2.h"
#include "GAME3_3.h"
*/
import "C"

//export nox_xxx_netReportCharges_4D82B0
func nox_xxx_netReportCharges_4D82B0(recipient C.int, item *nox_object_t, current, maximum C.char) C.int {
	return C.int(reportEquipmentCharges4D82B0(int32(recipient), asObjectS(item), byte(current), byte(maximum)))
}

//export sub_4D82F0
func sub_4D82F0(recipient C.int, item *nox_object_t) C.intptr_t {
	return C.intptr_t(reportEquipmentAppearance_4D82F0(int32(recipient), asObjectS(item)))
}

//export nox_xxx_netReportDequip_4D84C0
func nox_xxx_netReportDequip_4D84C0(recipient C.int, item C.nox_equipment_report_object_t) C.intptr_t {
	return C.intptr_t(reportEquipmentDequip4D84C0(int32(recipient), asObjectS((*nox_object_t)(item))))
}

//export nox_xxx_netReportEquip_4D8540
func nox_xxx_netReportEquip_4D8540(recipient C.int, item *nox_object_t, notifyAll C.int) C.intptr_t {
	return C.intptr_t(reportEquipmentEquip4D8540(int32(recipient), asObjectS(item), int32(notifyAll)))
}

//export nox_xxx_netReportDequip_4D8590
func nox_xxx_netReportDequip_4D8590(recipient C.int, item C.nox_equipment_report_object_t) C.int {
	return C.int(reportInventoryDequip4D8590(int32(recipient), asObjectS((*nox_object_t)(item))))
}

//export nox_xxx_netSendReportNPC_4D93A0
func nox_xxx_netSendReportNPC_4D93A0(recipient C.int, npc *nox_object_t) C.intptr_t {
	return C.intptr_t(reportNPCEquipment4D93A0(int32(recipient), asObjectS(npc)))
}
