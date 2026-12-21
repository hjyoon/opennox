package legacy

/*
#include "GAME2_1.h"
#include "client__gui__guiinv.h"
#include "client__gui__window.h"

*/
import "C"

//export nox_client_invAlterWeapon_4672C0
func nox_client_invAlterWeapon_4672C0() { SwapAlternateEquipment_4672C0() }

//export sub_467980
func sub_467980() C.int { return C.int(resetClientInventory_467980()) }

//export sub_467CD0
func sub_467CD0() C.int {
	return C.int(bool2int(cancelInventoryDrag_467CD0()))
}
