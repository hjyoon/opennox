package opennox

import "github.com/opennox/opennox/v1/server"

// playerCameraUnlock_4E6040 clears the live target at PE32 offset 0xE6040.
func playerCameraUnlock_4E6040(playerUnit *server.Object) {
	playerUpdate := (*server.PlayerUpdateData)(playerUnit.UpdateData)
	playerUpdate.Player.CameraFollowTarget = nil
}
