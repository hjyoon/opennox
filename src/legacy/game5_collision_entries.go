package legacy

/*
#include "defs.h"
*/
import "C"

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/types"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_collSysAddCollision_548630
func nox_xxx_collSysAddCollision_548630(raw *nox_object_t, word C.uintptr_t, normal *C.float2) {
	addGame5Collision(asObjectS(raw), uintptr(word), (*types.Pointf)(unsafe.Pointer(normal)))
}

//export nox_xxx_allocHitArray_5486D0
func nox_xxx_allocHitArray_5486D0() {
	Nox_xxx_allocHitArray_5486D0()
}

//export nox_xxx_collide_548740
func nox_xxx_collide_548740() {
	Nox_xxx_collide_548740()
}

//export sub_548100
func sub_548100(grid *C.int2, raw *nox_object_t) {
	touchSecretWall548100(image.Pt(int(grid.field_0), int(grid.field_4)), asObjectS(raw))
}

//export sub_5481C0
func sub_5481C0(raw *nox_object_t) {
	prepareObjectCollision5481C0(asObjectS(raw))
}

//export sub_548220
func sub_548220(candidateRaw, movingRaw *nox_object_t) {
	dispatchObjectCollision548220(asObjectS(candidateRaw), asObjectS(movingRaw))
}

//export sub_548360
func sub_548360(firstRaw, secondRaw *nox_object_t) C.int {
	return C.int(canObjectsCollide548360(asObjectS(firstRaw), asObjectS(secondRaw)))
}

//export sub_548830
func sub_548830(word C.uintptr_t) {
	game5EnqueueDoor((*server.DoorUpdateData)(alloc.PointerFromNativeWord(uintptr(word))))
}

//export sub_548860
func sub_548860(raw *nox_object_t, delta C.short) {
	data := asObjectS(raw).UpdateDataDoor()
	direction := int32(data.FractionalDir) + int32(delta)
	data.FractionalDir = int16((direction%256 + 256) % 256)
	game5EnqueueDoor(data)
}

//export sub_548B60
func sub_548B60() { Sub_548B60() }

//export nox_xxx_script_forcedialog_548CD0
func nox_xxx_script_forcedialog_548CD0(playerRaw, monsterRaw *nox_object_t) {
	player, monster := asObjectS(playerRaw), asObjectS(monsterRaw)
	if player == nil || monster == nil || player.ObjClass&4 == 0 || monster.ObjClass&2 == 0 || player.Flags()&0x8020 != 0 {
		return
	}
	data := monster.UpdateDataMonster()
	if monster.Field5&0x10 != 0 && data.DialogStartFunc != -1 && data.DialogEndFunc != -1 {
		nox_script_callByIndex_507310(int32(data.DialogStartFunc), unsafe.Pointer(player), unsafe.Pointer(monster))
	}
}

//export sub_54E730
func sub_54E730(firstRaw, secondRaw *nox_object_t) C.int {
	first, second := asObjectS(firstRaw), asObjectS(secondRaw)
	if second.ObjClass&1 != 0 || first.Flags()&0x20 != 0 {
		return 0
	}
	ff, sf := first.Flags(), second.Flags()
	if sf&0x60 != 0 || first.Collide == nil || second.Collide == nil {
		return 0
	}
	if sf&0x80 != 0 {
		return 1
	}
	owner := first.ObjOwner
	if ff&0x11 != 0 && sf&0x4000 != 0 || sf&0x11 != 0 && ff&0x4000 != 0 ||
		(ff|sf)&0x400 != 0 && server.UnitsHaveSameTeam4EC520(second, first) ||
		owner != nil && first.ObjClass&1 != 0 && first.ObjSubClass&2 == 0 && owner.ObjClass&2 != 0 && second.ObjClass&2 != 0 &&
			(!owner.IsEnemyTo(second) || server.UnitsHaveSameTeam4EC520(second, owner)) {
		return 0
	}
	return 1
}

//export sub_54E6F0
func sub_54E6F0(first, second *nox_object_t) C.int {
	if sub_54E730(second, first) == 0 {
		return 0
	}
	return C.int(bool2int(!server.UnitsHaveSameTeam4EC520(asObjectS(first), asObjectS(second)) || noxflags.HasGamePlay(1)))
}

//export sub_550480
func sub_550480(raw *nox_object_t) C.int {
	return C.int(bool2int(isGameBall550480(asObjectS(raw))))
}

//export sub_551BF0
func sub_551BF0() {
	initElevatorCollisionTypes551BF0()
}
