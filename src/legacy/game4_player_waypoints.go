package legacy

/*
#include "GAME4.h"
#include "GAME4_1.h"
*/
import "C"

import (
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

//export sub_4F7950
func sub_4F7950(unit *C.nox_object_t) { Sub_4F7950(asObjectS(unit)) }

//export nox_xxx_playerSetCustomWP_4F79A0
func nox_xxx_playerSetCustomWP_4F79A0(unit *C.nox_object_t, x, y C.float) {
	o := asObjectS(unit)
	if o == nil || o.UpdateData == nil {
		return
	}
	u := (*server.PlayerUpdateData)(o.UpdateData)
	if u.Player == nil || u.Player.Field3680&3 != 0 || int(u.CustomWaypointWrite) >= len(u.CustomWaypoints) {
		return
	}
	i := u.CustomWaypointWrite
	r := game4WaypointServices()
	pos := types.Pointf{X: float32(x), Y: float32(y)}
	if wp := u.CustomWaypoints[i]; wp != nil {
		r.move(wp, pos)
	} else {
		wp = r.newObject("PlayerWaypoint")
		u.CustomWaypoints[i] = wp
		r.create(u.CustomWaypoints[i], o, pos)
	}
}

//export sub_4F9A80
func sub_4F9A80(unit *C.nox_object_t) C.int {
	o := asObjectS(unit)
	if o == nil || o.UpdateData == nil {
		return 0
	}
	u := (*server.PlayerUpdateData)(o.UpdateData)
	if int(u.CustomWaypointRead) < len(u.CustomWaypoints) && u.CustomWaypoints[u.CustomWaypointRead] != nil {
		return 1
	}
	return 0
}

//export sub_4F9AB0
func sub_4F9AB0(unit *C.nox_object_t) C.int {
	o := asObjectS(unit)
	if o == nil || o.UpdateData == nil {
		return 0
	}
	u := (*server.PlayerUpdateData)(o.UpdateData)
	if int(u.CustomWaypointRead) >= len(u.CustomWaypoints) {
		return 0
	}
	wp := u.CustomWaypoints[u.CustomWaypointRead]
	if wp == nil {
		return 0
	}
	r := game4WaypointServices()
	// GAME.EXE stores both deltas for the direction lookup and retains the
	// unrounded Y delta on the x87 stack for the first multiplication.
	dx := addFloat64TowardZero(float64(wp.PosVec.X), -float64(o.PosVec.X))
	dy := addFloat64TowardZero(float64(wp.PosVec.Y), -float64(o.PosVec.Y))
	d := types.Pointf{X: storeFloat32TowardZero(dx), Y: storeFloat32TowardZero(dy)}
	xSquared := float64(d.X) * float64(d.X)
	ySquared := mulFloat64TowardZero(dy, float64(d.Y))
	if addFloat64TowardZero(xSquared, ySquared) >= 100 {
		o.Direction2 = server.DirFromVec(d)
		if r.buffed(o) {
			o.Direction2 = r.confused(o)
		}
		i := 8 * int(int16(o.Direction2))
		// Two binary32 inputs have an exact binary64 product. The original
		// keeps this precision through the addition and stores toward zero.
		fx := float64(memmap.Float32(0x587000, uintptr(194136+i))) * float64(o.SpeedCur)
		o.ForceVec.X = storeFloat32TowardZero(addFloat64TowardZero(fx, float64(o.ForceVec.X)))
		fy := float64(memmap.Float32(0x587000, uintptr(194140+i))) * float64(o.SpeedCur)
		o.ForceVec.Y = storeFloat32TowardZero(addFloat64TowardZero(fy, float64(o.ForceVec.Y)))
		return 1
	}
	r.delete(wp)
	// The callback may change the read cursor; the original reloads it here.
	if int(u.CustomWaypointRead) < len(u.CustomWaypoints) {
		u.CustomWaypoints[u.CustomWaypointRead] = nil
	}
	return 0
}

//export nox_xxx_playerCanMove_4F9BC0
func nox_xxx_playerCanMove_4F9BC0(unit *C.nox_object_t) C.int {
	return C.int(server.PlayerCanMove4F9BC0(asObjectS(unit)))
}

//export nox_xxx_playerCanAttack_4F9C40
func nox_xxx_playerCanAttack_4F9C40(unit *C.nox_object_t) C.int {
	return C.int(server.PlayerCanAttack4F9C40(asObjectS(unit)))
}

//export sub_4FA280
func sub_4FA280(mask C.int) C.int {
	for bit := uint(2); bit < 27; bit++ {
		if uint32(mask)&(1<<bit) != 0 {
			return C.int(int32(memmap.Uint32(0x587000, uintptr(215824+4*bit))))
		}
	}
	return 0
}
