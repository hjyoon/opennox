package server

import (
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
	const initialDistanceScore = 10_000_000 // GAME.EXE 005335A6.
	return s.findVisibleEnemyInCircle_533460(pixie, searchRadius, initialDistanceScore)
}

// Deprecated: Use FindPixieTarget_533570.
func (s *Server) PixieFindTarget(pixie *Object) *Object {
	return s.FindPixieTarget_533570(pixie)
}

func TurnPixieToward_53CF90(pixie *Object, targetDelta types.Pointf, turnStep int) {
	directionVector := pixie.NextFacingDirection.Vec()
	// GAME.EXE 0053CFAE compares the x87 cross product before a DWORD store.
	cross := float64(directionVector.X)*float64(targetDelta.Y) - float64(directionVector.Y)*float64(targetDelta.X)
	direction := int16(pixie.NextFacingDirection) // GAME.EXE 0053CFCF and 0053CFED store a signed WORD.
	if cross >= 0 {
		direction += int16(turnStep)
		if direction >= 256 {
			direction &= 0xff
		}
	} else {
		direction -= int16(turnStep)
		if direction < 0 {
			direction &= 0xff
		}
	}
	pixie.NextFacingDirection = Dir16(direction)
}
