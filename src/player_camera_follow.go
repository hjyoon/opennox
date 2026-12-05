package opennox

import "github.com/opennox/opennox/v1/server"

// togglePlayerCameraTarget_4E6060 switches the target at PE32 offset 0xE6060.
// Selecting the current target unlocks the camera.
func togglePlayerCameraTarget_4E6060(playerUnit, target *server.Object) {
	playerUpdate := (*server.PlayerUpdateData)(playerUnit.UpdateData)
	observer := playerUpdate.Player
	if observer.CameraFollowTarget == target {
		playerCameraUnlock_4E6040(playerUnit)
		return
	}
	observer.CameraFollowTarget = target
}
