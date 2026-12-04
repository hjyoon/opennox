package opennox

import (
	"github.com/opennox/opennox/v1/server"
)

func (s *Server) Nox_script_event_playerLeave(pl *server.Player) {
	s.CallOnPlayerLeave(pl)
	s.CallOnPlayerLeaveLegacy(scrPlayer{pl})
}

// dispatchScriptEventHooks emits Go script hooks before the legacy callback.
// The caller supplies the stimulus and the trigger owns the object callback.
// Polygon entry passes the moving unit as caller with no trigger object.
func (s *noxScript) dispatchScriptEventHooks(event server.ScriptEventType, caller, trigger *server.Object) {
	switch event {
	case server.NoxEventTriggerActivated:
		trigger.CallOnTriggerActivated(scrObject{asObjectS(caller)})
	case server.NoxEventTriggerDeactivated:
		trigger.CallOnTriggerDeactivated()
	case server.NoxEventMonsterDone:
		trigger.CallOnMonsterDone()
	case server.NoxEventMonsterFightStart:
		trigger.CallOnMonsterAttack(scrObject{asObjectS(caller)})
	case server.NoxEventMonsterSeeEnemy:
		trigger.CallOnMonsterSeeEnemy(scrObject{asObjectS(caller)})
	case server.NoxEventMonsterLostEnemy:
		trigger.CallOnMonsterLostEnemy(scrObject{asObjectS(caller)})
	case server.NoxEventPolygonPlayerEnter:
		caller.CallOnPolygonPlayerEnter()
	case server.NoxEventMonsterIdle:
		trigger.CallOnMonsterIdle()
	case server.NoxEventMonsterDead:
		trigger.CallOnMonsterDead()
	}
}
