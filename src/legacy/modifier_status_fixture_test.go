package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
)

func modifierStatusPlayerUpdates(t *testing.T) (*server.PlayerUpdateData, *server.PlayerUpdateData) {
	t.Helper()
	player := selfWeaponElectricNativeAlloc(t, server.Player{PlayerInd: 254})
	livePlayer := selfWeaponElectricNativeAlloc(t, server.Player{PlayerInd: 130})
	update := selfWeaponElectricNativeAlloc(t, server.PlayerUpdateData{Player: player})
	liveUpdate := selfWeaponElectricNativeAlloc(t, server.PlayerUpdateData{Player: livePlayer})
	return update, liveUpdate
}
