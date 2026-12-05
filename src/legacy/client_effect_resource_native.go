package legacy

/*
#include "GAME2_3.h"

*/
import "C"

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func reflectiveShieldSlot(direction int) **nox_drawable {
	return (**nox_drawable)(unsafe.Pointer(shieldDrawableSlot(direction)))
}

//export nox_xxx_loadReflSheild_499360
func nox_xxx_loadReflSheild_499360() C.int { return C.int(LoadReflectiveShieldDrawables_499360()) }

//export sub_499450
func sub_499450() C.int { return C.int(releaseReflectiveShieldDrawables_499450()) }

//export nox_xxx_drawShield_499810
func nox_xxx_drawShield_499810(view *nox_draw_viewport_t, drawable *nox_drawable) C.int {
	Nox_xxx_drawShield_499810(asViewport(view), asDrawable(drawable))
	return 0
}

//export nox_xxx_bookRewardCli_499CF0
func nox_xxx_bookRewardCli_499CF0(kind C.uintptr_t, id, extra C.int) {
	notifyBookReward(uintptr(kind), int32(id), int32(extra))
}

//export sub_499F60
func sub_499F60(typeID, x, y C.int, z C.short, radius, interval, mode, fade, extra C.char, lifetime C.int) {
	spawnBubbleParticle(int32(typeID), int32(x), int32(y), int16(z), byte(radius), byte(interval),
		byte(mode), byte(fade), byte(extra), int32(lifetime))
}

//export nox_xxx_fxDrawTurnUndead_499880
func nox_xxx_fxDrawTurnUndead_499880(point *C.short) *C.uint32_t {
	coords := (*[2]C.short)(unsafe.Pointer(point))
	pos := image.Pt(int(coords[0]), int(coords[1]))
	typeID := g2ServerWord(1217508)
	if *typeID == 0 {
		*typeID = uint32(nox_xxx_getTTByNameSpriteMB_44CFC0(internCStr("UndeadKiller")))
	}
	var last *nox_drawable
	for direction := 0; direction < 256; direction += 6 {
		last = nox_xxx_spriteLoadAdd_45A360_drawable(int32(*typeID), int32(pos.X), int32(pos.Y))
		if last != nil {
			cosine, sine := server.SinCosDir(byte(direction))
			asDrawable(last).SetTurnUndeadEffect(byte(direction), pos, cosine, sine, gameFrame(), Get_nox_xxx_sprite_4CA540())
			nox_xxx_spriteToList_49BC80_drawable(last)
			nox_xxx_spriteToSightDestroyList_49BAB0_drawable(last)
		}
	}
	return (*C.uint32_t)(unsafe.Pointer(last))
}
