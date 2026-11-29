package legacy

/*
#include "GAME3_2.h"
#include "cgo_const.h"
#include "script_raise_zombie_516d00.h"

int nox_xxx_playDialogFile_44D900(unsigned char* a1, int a2);
int sub_467B00(int type_id, int amount);
*/
import "C"
import (
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_getObjectByScrName_4DA4F0
func nox_xxx_getObjectByScrName_4DA4F0(name *C.char) *nox_object_t {
	return asObjectC(GetServer().S().Objs.FindByScriptName(GoString(name)))
}

//export sub_4DA5C0
func sub_4DA5C0(obj *nox_object_t, name *C.nox_cgo_const_char) *nox_object_t {
	return asObjectC(asObjectS(obj).FindByScriptName(GoStringP(unsafe.Pointer(name)), true))
}

//export sub_4DA660
func sub_4DA660(obj *nox_object_t, name *C.nox_cgo_const_char) *nox_object_t {
	return asObjectC(asObjectS(obj).FindByScriptName(GoStringP(unsafe.Pointer(name)), false))
}

func Nox_xxx_playerCanCarryItem_513B00(a1 *server.Object, a2 *server.Object) {
	s := GetServer().S()
	glyph := memmap.PtrUint32(0x5D4594, 2386856)
	if *glyph == 0 {
		*glyph = uint32(s.Types.IndByID("Glyph"))
	}
	s.PlayerCanCarryItem513B00(a1, a2, *glyph, server.PlayerCanCarryItemRuntime513B00{
		InventoryCapacity: func(typeID uint16, amount int32) int32 {
			return int32(C.sub_467B00(C.int(typeID), C.int(amount)))
		},
		PickupCount: func() int32 { return int32(legacyWords.dword_5d4594_2386848) },
		ItemCost:    s.ShopItemCostNoMerchant50E3D0,
		RandomPoint: func(radius float32, center, output *types.Pointf) {
			s.RandomReachablePointAroundInto4ED970(radius, center, output)
		},
		Drop:          objectDropDispatchCall4ED790,
		AlreadyWarned: func() bool { return legacyWords.dword_5d4594_2386852 != 0 },
		Warn: func(owner *server.Object) {
			s.NetPriMsgToPlayer(owner, "pickup.c:CarryingTooMuch", 0)
			legacyWords.dword_5d4594_2386852 = 1
		},
	})
}

func Nox_xxx_netSendChat_528AC0(a1 *server.Object, a2 string, a3 uint16) {
	GetServer().S().NetSendChat528AC0(a1, a2, a3)
}
