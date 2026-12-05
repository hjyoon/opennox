package opennox

import (
	"image"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

// eachSecretWallInWorldBounds_517F00 scans the live list in map order.
// GAME.EXE PE32 offset 0x117F00.
func eachSecretWallInWorldBounds_517F00(first *server.SecretWall, bounds types.Rectf, visit func(*server.SecretWall)) {
	for secret := first; secret != nil; secret = secret.NextWall() {
		worldX := float64(secret.GridX * common.GridStep)
		worldY := float64(secret.GridY * common.GridStep)
		// The x87 lower tests reject unordered operands. The upper tests at
		// 00517F4B and 00517F63 accept less-than and unordered results.
		if worldX > float64(bounds.Min.X) && !(worldX >= float64(bounds.Max.X)) &&
			worldY > float64(bounds.Min.Y) && !(worldY >= float64(bounds.Max.Y)) {
			visit(secret)
		}
	}
}

// secretWallRecipientBit uses the x86 shift count at 00519685 and 004DF2AA.
func secretWallRecipientBit(slot int) uint32 {
	return uint32(1) << (uint(slot) & 31)
}

// seedSecretWallRecipientState_4DF2A0 records the starting state from the map
// for the player who finished loading. GAME.EXE PE32 offset 0x0DF2A0.
func seedSecretWallRecipientState_4DF2A0(first *server.SecretWall, slot int) {
	recipientBit := secretWallRecipientBit(slot)
	for secret := first; secret != nil; secret = secret.NextWall() {
		if secret.Flags&server.SecretWallFlagDefaultOpen != 0 {
			secret.OpenStateRecipientMask |= recipientBit
		} else {
			secret.OpenStateRecipientMask &^= recipientBit
		}
	}
}

// syncSecretWallOpenState_519660 broadcasts changes detected inside a player's
// view and records the state for that player. GAME.EXE PE32 offset 0x119660.
func (s *Server) syncSecretWallOpenState_519660(secret *server.SecretWall, recipientUnit *server.Object) {
	recipientBit := secretWallRecipientBit(recipientUnit.ControllingPlayer().Index())
	previouslyOpen := secret.OpenStateRecipientMask&recipientBit != 0
	state := secret.State
	open := state != server.SecretWallClosed && state != server.SecretWallOpening
	// At 005196AC an unrecognized state compares the live unit's address
	// with the stored 0/1, then uses the nonzero address to select open.
	if state >= server.SecretWallClosed && state <= server.SecretWallOpening && previouslyOpen == open {
		return
	}
	tile := s.Walls.GetWallAtGrid(image.Pt(int(secret.GridX), int(secret.GridY)))
	if tile == nil {
		return
	}
	tile.BroadcastSecretWallOpenState_4DF120(open, server.SecretWallPacketRuntime4DF120{
		FirstUnit: s.Players.FirstUnit,
		NextUnit:  s.NextPlayerUnit4DA7F0,
		Send:      s.QueueUnsequencedImportantPacket_4E5420,
	})
	if open {
		secret.OpenStateRecipientMask |= recipientBit
	} else {
		secret.OpenStateRecipientMask &^= recipientBit
	}
}
