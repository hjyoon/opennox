package legacy

import (
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func setPlayerWaypoint(player *server.Object, x, y float32) {
	if player == nil || player.UpdateData == nil {
		return
	}
	update := (*server.PlayerUpdateData)(player.UpdateData)
	if update.Player == nil || update.Player.StatusFlags&3 != 0 || int(update.CustomWaypointWrite) >= len(update.CustomWaypoints) {
		return
	}
	i := update.CustomWaypointWrite
	hooks := game4WaypointServices()
	pos := types.Pointf{X: x, Y: y}
	if wp := update.CustomWaypoints[i]; wp != nil {
		hooks.move(wp, pos)
	} else {
		wp = hooks.newObject("PlayerWaypoint")
		update.CustomWaypoints[i] = wp
		hooks.create(update.CustomWaypoints[i], player, pos)
	}
}

func HasCurrentPlayerWaypoint_4F9A80(player *server.Object) int {
	if player == nil || player.UpdateData == nil {
		return 0
	}
	update := (*server.PlayerUpdateData)(player.UpdateData)
	if int(update.CustomWaypointRead) < len(update.CustomWaypoints) && update.CustomWaypoints[update.CustomWaypointRead] != nil {
		return 1
	}
	return 0
}

func AdvancePlayerTowardWaypoint_4F9AB0(player *server.Object) int {
	if player == nil || player.UpdateData == nil {
		return 0
	}
	update := (*server.PlayerUpdateData)(player.UpdateData)
	if int(update.CustomWaypointRead) >= len(update.CustomWaypoints) {
		return 0
	}
	wp := update.CustomWaypoints[update.CustomWaypointRead]
	if wp == nil {
		return 0
	}
	hooks := game4WaypointServices()
	// GAME.EXE stores both deltas for the direction lookup and retains the
	// unrounded Y delta on the x87 stack for the first multiplication.
	dx := addFloat64TowardZero(float64(wp.WorldPosition.X), -float64(player.WorldPosition.X))
	dy := addFloat64TowardZero(float64(wp.WorldPosition.Y), -float64(player.WorldPosition.Y))
	d := types.Pointf{X: storeFloat32TowardZero(dx), Y: storeFloat32TowardZero(dy)}
	xSquared := float64(d.X) * float64(d.X)
	ySquared := mulFloat64TowardZero(dy, float64(d.Y))
	if addFloat64TowardZero(xSquared, ySquared) >= 100 {
		player.NextFacingDirection = server.DirFromVec(d)
		if hooks.buffed(player) {
			player.NextFacingDirection = hooks.confused(player)
		}
		i := 8 * int(int16(player.NextFacingDirection))
		// Two binary32 inputs have an exact binary64 product. The original
		// keeps this precision through the addition and stores toward zero.
		fx := float64(memmap.Float32(0x587000, uintptr(194136+i))) * float64(player.MovementSpeed)
		player.MovementForce.X = storeFloat32TowardZero(addFloat64TowardZero(fx, float64(player.MovementForce.X)))
		fy := float64(memmap.Float32(0x587000, uintptr(194140+i))) * float64(player.MovementSpeed)
		player.MovementForce.Y = storeFloat32TowardZero(addFloat64TowardZero(fy, float64(player.MovementForce.Y)))
		return 1
	}
	hooks.delete(wp)
	// The callback may change the read cursor; the original reloads it here.
	if int(update.CustomWaypointRead) < len(update.CustomWaypoints) {
		update.CustomWaypoints[update.CustomWaypointRead] = nil
	}
	return 0
}
