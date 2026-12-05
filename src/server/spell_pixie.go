package server

import (
	"math"

	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

// PixieUpdateData is the native-pointer form of the original seven-DWORD
// Pixie update record. The original cast at 00540440 preserves the reserved words.
type PixieUpdateData struct {
	Owner                 *Object // PE32 +0x00. GAME.EXE 0054058A records the owner.
	Target                *Object // PE32 +0x04. GAME.EXE 00540587 records the selected target.
	Reserved08            uint32  // PE32 +0x08.
	SpellID               int32   // PE32 +0x0C. GAME.EXE 0054058C records the casting spell.
	Reserved10            uint32  // PE32 +0x10.
	ExpirationFrame       uint32  // PE32 +0x14. GAME.EXE 005405C6 sets the lifetime deadline.
	LastOwnerVisibleFrame uint32  // PE32 +0x18. GAME.EXE 0053CF4C updates it on a clear line of sight.
}

func (obj *Object) UpdateDataPixie() *PixieUpdateData {
	return updateDataAs[PixieUpdateData](obj)
}

// FindPixieTarget_533570 uses the game mode to select a circular search radius.
func (s *Server) FindPixieTarget_533570(pixie *Object) *Object {
	searchRadius := float32(640.0) // GAME.EXE 0053357E sets the Quest radius.
	if !noxflags.HasGame(noxflags.GameModeQuest) {
		searchRadius = 250.0 // GAME.EXE 0053358A sets the standard radius.
	}
	return s.findVisibleEnemyInCircle_533460(pixie, searchRadius, math.MaxFloat32)
}

// Deprecated: Use FindPixieTarget_533570.
func (s *Server) PixieFindTarget(pixie *Object) *Object {
	return s.FindPixieTarget_533570(pixie)
}

func TurnPixieToward_53CF90(pixie *Object, targetDelta types.Pointf, turnStep int) {
	directionVector := pixie.NextFacingDirection.Vec()
	direction := int(pixie.NextFacingDirection)
	if directionVector.X*targetDelta.Y-directionVector.Y*targetDelta.X >= 0.0 {
		direction += turnStep
		for direction >= 256 {
			direction -= 256
		}
	} else {
		direction -= turnStep
		for direction < 0 {
			direction += 256
		}
	}
	pixie.NextFacingDirection = Dir16(direction)
}
