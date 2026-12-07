package opennox

import (
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// emitScriptWaypointSound_512AC0 pops both words before resolving the
// published waypoint. The original passes the position at waypoint +0x08
// directly to 00501A30. GAME.EXE PE32 file offset 0x112AC0.
func emitScriptWaypointSound_512AC0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	waypointIndex := script.PopI32()
	soundNameSlot := script.PopU32()
	if waypoint := script.s.WPs.ByInd(int(waypointIndex)); waypoint != nil {
		soundID := sound.ByLegacyName_40AF50(script.GetString(soundNameSlot))
		script.s.Audio.EventPosNative501A30(soundID, waypoint.WorldPosition, 0, 0)
	}
	return 0
}
