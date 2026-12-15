package legacy

/*
#include "defs.h"
*/
import "C"

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

//export nox_xxx_collSysAddCollision_548630
func nox_xxx_collSysAddCollision_548630(raw *nox_object_t, word C.uintptr_t, normal *C.float2) {
	addCollisionFromABI_548630(asObjectS(raw), uintptr(word), (*types.Pointf)(unsafe.Pointer(normal)))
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
	return C.int(canObjectsCollide_548360(asObjectS(firstRaw), asObjectS(secondRaw)))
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
func sub_548B60() { UpdateQueuedDoors_548B60() }

//export nox_xxx_script_forcedialog_548CD0
func nox_xxx_script_forcedialog_548CD0(playerRaw, monsterRaw *nox_object_t) {
	GetServer().S().NoxScriptVM.StartNPCDialog_548CD0(asObjectS(playerRaw), asObjectS(monsterRaw))
}

//export sub_54E730
func sub_54E730(first, second *nox_object_t) C.int {
	return C.int(bool2int(canCollide54E730(asObjectS(first), asObjectS(second))))
}

//export sub_54E6F0
func sub_54E6F0(first, second *nox_object_t) C.int {
	return C.int(bool2int(canCollideExcludedTeam54E6F0(asObjectS(first), asObjectS(second))))
}

//export sub_550480
func sub_550480(raw *nox_object_t) C.int {
	return C.int(bool2int(isGameBall_550480(asObjectS(raw))))
}

//export sub_551BF0
func sub_551BF0() {
	initElevatorCollisionTypes_551BF0()
}
