package opennox

import (
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 004E1E3B..004E1E49 copies the raw damage-type DWORD into
// the player marker. An unowned Flame is its own terminal attacker, so
// DefaultDamage snapshots the Flame's previous position.
func e2ePlayerFlameMetadata(player, flame *server.Object) bool {
	if player == nil || flame == nil || !player.Class().Has(object.ClassPlayer) || player.UpdateData == nil {
		return false
	}
	update := player.UpdateDataPlayer()
	return update.LastHitKind == 2 && update.LastHitCode == uint32(object.DamageFlame) &&
		player.DamageSource == flame && player.DamageType == uint32(object.DamageFlame) && player.DamageOrigin == flame.PreviousPosition
}
