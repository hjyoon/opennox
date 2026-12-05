package legacy

/*
#include "GAME1_2.h"
#include "GAME2_3.h"
#include "GAME3_1.h"
#include "GAME3_3.h"
#include "client__video__draw_common.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export nox_xxx_clientReportSecondaryWeapon_4BF010
func nox_xxx_clientReportSecondaryWeapon_4BF010(drawable *C.nox_drawable) C.int {
	return C.int(reportInventorySecondary(asDrawable(drawable)))
}

//export nox_client_getPlayerDollState_4BF7E0
func nox_client_getPlayerDollState_4BF7E0(state *C.nox_player_doll_state_t) C.int {
	if state == nil {
		return 0
	}
	*state = C.nox_player_doll_state_t{}
	player := LocalClientPlayer_853BB0()
	if player == nil {
		return 0
	}
	state.armor_mask, state.weapon_mask = C.uint32_t(player.ArmorEquip), C.uint32_t(player.WeaponEquip)
	state.color_skin = C.uint32_t(player.Colors.Skin)
	state.color_hair = C.uint32_t(player.Colors.Hair)
	state.color_mustache = C.uint32_t(player.Colors.Mustache)
	state.color_goatee = C.uint32_t(player.Colors.Goatee)
	state.color_beard = C.uint32_t(player.Colors.Beard)
	state.color_unknown = C.uint32_t(player.Colors.ThirdMaterial)
	state.variant = C.uint8_t(player.Info().FemaleFlag())
	return 1
}

//export nox_client_getPlayerDollImage_4BF9F0
func nox_client_getPlayerDollImage_4BF9F0(offset C.uintptr_t, layer C.int) *C.nox_video_bag_image_t {
	return (*C.nox_video_bag_image_t)(*memmap.PtrPtr(0x973A20, uintptr(offset)+4*uintptr(layer)))
}

//export sub_4BF7E0
func sub_4BF7E0(origin *C.uint32_t) C.short {
	pos := (*[2]uint32)(unsafe.Pointer(origin))
	return C.short(drawInventoryPlayerDoll(int32(pos[0]), int32(pos[1])))
}

//export sub_4BF9F0
func sub_4BF9F0(mask, thingType, x, y C.int, offset C.uintptr_t, layer, cloak C.int) C.short {
	return C.short(drawInventoryDollEquipment(int32(thingType), int32(x), int32(y), uintptr(offset), int32(layer), cloak != 0))
}

//export sub_4BFAD0
func sub_4BFAD0() C.int { return C.int(LoadPlayerDollTextures_4BFAD0()) }
