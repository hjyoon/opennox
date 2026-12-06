package server

import "github.com/opennox/libs/types"

// MonsterGoPatrol515680 applies the script guard request at GAME.EXE
// 00515680. The facing point determines the monster's direction at the origin.
func (*Server) MonsterGoPatrol515680(unit *Object, origin, facingPoint types.Pointf, sightRange float32) bool {
	return guardMonsterFromScriptRequest_515680(unit, &MonsterPatrolRequest515680{
		Origin: origin, FacingPoint: facingPoint, SightRange: sightRange,
	})
}
