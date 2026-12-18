package server

import "github.com/opennox/opennox/v1/internal/questwire"

const networkGauntletDeadFlag51BAD0 = uint32(0x8000)

type networkGauntletHooks51BAD0[O comparable, U, P any] struct {
	loadSubtype                func() uint8
	loadPlayer                 func(U) P
	loadPlayerUnit             func(P) O
	loadFlags                  func(O) uint32
	clearQuestEliminationFrame func(U) // GAME.EXE 0051CE28 clears PlayerUpdateData +0x224.
	respawn                    func(O)
	exit                       func(O)
}

// networkGauntlet51BAD0 preserves GAME.EXE 0051CDFD..0051CE43. The Player
// pointer is cached once, while PlayerUnit is deliberately loaded again after
// QuestEliminationFrame is cleared and immediately before the respawn call.
func networkGauntlet51BAD0[O comparable, U, P any](
	unit O,
	update U,
	hooks networkGauntletHooks51BAD0[O, U, P],
) int32 {
	switch hooks.loadSubtype() {
	case questwire.Continue:
		player := hooks.loadPlayer(update)
		respawnUnit := hooks.loadPlayerUnit(player)
		var zero O
		if respawnUnit == zero {
			return questwire.RequestSize
		}
		if hooks.loadFlags(respawnUnit)&networkGauntletDeadFlag51BAD0 == 0 {
			return questwire.RequestSize
		}
		hooks.clearQuestEliminationFrame(update)
		hooks.respawn(hooks.loadPlayerUnit(player))
	case questwire.SaveAcknowledgement:
		hooks.exit(unit)
	default:
		return -1
	}
	return questwire.RequestSize
}
