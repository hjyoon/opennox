package legacy

import (
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func setPlayerWaypoint(o *server.Object, x, y float32) {
	if o == nil || o.UpdateData == nil {
		return
	}
	u := (*server.PlayerUpdateData)(o.UpdateData)
	if u.Player == nil || u.Player.StatusFlags&3 != 0 || int(u.CustomWaypointWrite) >= len(u.CustomWaypoints) {
		return
	}
	i := u.CustomWaypointWrite
	r := game4WaypointServices()
	pos := types.Pointf{X: x, Y: y}
	if wp := u.CustomWaypoints[i]; wp != nil {
		r.move(wp, pos)
	} else {
		wp = r.newObject("PlayerWaypoint")
		u.CustomWaypoints[i] = wp
		r.create(u.CustomWaypoints[i], o, pos)
	}
}

func Sub_4F9A80(o *server.Object) int {
	if o == nil || o.UpdateData == nil {
		return 0
	}
	u := (*server.PlayerUpdateData)(o.UpdateData)
	if int(u.CustomWaypointRead) < len(u.CustomWaypoints) && u.CustomWaypoints[u.CustomWaypointRead] != nil {
		return 1
	}
	return 0
}

func Sub_4F9AB0(o *server.Object) int {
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
