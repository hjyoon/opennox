package server

import (
	"math"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/unit/ai"
)

const homeFacingDistance_583518 = 10.0 // GAME.EXE binary32 at PE32 file offset 0x183518.

// ScriptMonsterGoHome512A00 replaces an eligible monster's action stack with
// REPORT, FACE_LOCATION and MOVE_TO_HOME. GAME.EXE PE32 file offset 0x112A00.
func (s *Server) ScriptMonsterGoHome512A00(unit *Object) {
	if unit == nil || !unit.Class().Has(object.ClassMonster) || unit.Flags().Has(object.FlagDead) {
		return
	}
	update := unit.UpdateDataMonster()
	unit.ClearActionStack()
	if report := unit.MonsterPushAction(ai.ACTION_REPORT); report != nil {
		report.Args[0] = uintptr(ai.ACTION_MOVE_TO_HOME)
	}
	if face := unit.MonsterPushAction(ai.ACTION_FACE_LOCATION); face != nil {
		// The PE32 scale of eight wraps the byte offset at 32 bits.
		componentIndex := int32(update.HomeDirection<<3) >> 2
		cosine := directionVectorComponent_5B6658(componentIndex)
		face.Args[0] = homeFacingCoordinate_512A65(cosine, unit.WorldPosition.X)
		sine := directionVectorComponent_5B6658(componentIndex + 1)
		face.Args[1] = homeFacingCoordinate_512A65(sine, unit.WorldPosition.Y)
	}
	if home := unit.MonsterPushAction(ai.ACTION_MOVE_TO_HOME); home != nil {
		home.Args[0] = uintptr(math.Float32bits(update.HomePosition.X))
		home.Args[1] = uintptr(math.Float32bits(update.HomePosition.Y))
		home.Args[2] = 0
	}
}

// homeFacingCoordinate_512A65 applies the gameplay x87 PC53 addition and
// binary32 store toward zero. GAME.EXE PE32 file offset 0x112A65.
func homeFacingCoordinate_512A65(directionComponent, worldCoordinate float32) uintptr {
	scaled := objectForceMul53_52DF80(float64(directionComponent), homeFacingDistance_583518)
	facingCoordinate := objectForceAdd53_52DF80(scaled, objectForceMemory32_52DF80(worldCoordinate))
	return uintptr(math.Float32bits(experienceSpill32TowardZero(facingCoordinate)))
}
