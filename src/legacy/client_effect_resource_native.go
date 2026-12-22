package legacy

/*
#include "GAME2_3.h"

*/
import "C"

import (
	"image"
	"unsafe"
)

//export nox_xxx_loadReflSheild_499360
func nox_xxx_loadReflSheild_499360() C.int { return C.int(LoadReflectiveShieldDrawables_499360()) }

//export sub_499450
func sub_499450() C.int { return C.int(releaseReflectiveShieldDrawables_499450()) }

//export nox_xxx_drawShield_499810
func nox_xxx_drawShield_499810(view *nox_draw_viewport_t, drawable *nox_drawable) C.int {
	DrawReflectiveShield_499810(asViewport(view), asDrawable(drawable))
	return 0
}

//export nox_xxx_bookRewardCli_499CF0
func nox_xxx_bookRewardCli_499CF0(kind C.uintptr_t, id, extra C.int) {
	notifyBookReward_499CF0(bookRewardKind(kind), int32(id), int32(extra))
}

//export sub_499F60
func sub_499F60(typeID, x, y C.int, z C.short, radius, interval, mode, fade, extra C.char, lifetime C.int) {
	spawnBubbleParticle(int32(typeID), int32(x), int32(y), int16(z), byte(radius), byte(interval),
		byte(mode), byte(fade), byte(extra), int32(lifetime))
}

//export nox_xxx_fxDrawTurnUndead_499880
func nox_xxx_fxDrawTurnUndead_499880(point *C.short) *C.uint32_t {
	coords := (*[2]C.short)(unsafe.Pointer(point))
	front := GetClient()
	cli := front.Cli()
	drawable := SpawnTurnUndeadEffect_499880(func() image.Point {
		return image.Pt(int(coords[0]), int(coords[1]))
	}, TurnUndeadEffectHooks499880{
		Lookup:       cli.Things.IndByID,
		Spawn:        front.LoadAndLinkDrawable_45A360,
		Frame:        gameFrame,
		Activate:     cli.Objs.LinkUpdatingDrawable_49BC80,
		SightDestroy: cli.Objs.LinkOffscreenCleanupDrawable_49BAB0,
	})
	return (*C.uint32_t)(drawable.C())
}
