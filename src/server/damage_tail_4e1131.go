package server

import "github.com/opennox/libs/object"

// GAME.EXE 004E1131 (PE32 0x0E1131) starts with the ball release.
// The later class, update data, source and Shield checks use live state.
func (runtime *DefaultDamageWorldRuntime4E0B30) finishWorldDamage_4E1131(
	target, source, weapon *Object,
	damage *int32, typ object.DamageType, currentFrame func() uint32,
	playerTail, casterImpact, adjustFieldGuide bool,
) bool {
	if playerTail {
		// Newly installed live effects may raise damage and attach a ball
		// after the carrier preflight. Preserve the executed hit prefix but
		// stop an unsupported required drop instead of silently omitting it.
		if *damage >= 30 && target.OwnedFirst != nil {
			if runtime.GameBallType == 0 {
				return defaultDamageUnsupported4E0B30(*runtime, "unsupported live GameBall type", target, source, weapon, *damage, typ)
			}
			if playerDamageOwnsType4E17B0(target, runtime.GameBallType) && runtime.GameBallOnDamage == nil {
				return defaultDamageUnsupported4E0B30(*runtime, "unsupported live GameBall drop", target, source, weapon, *damage, typ)
			}
		}
		if runtime.GameBallOnDamage != nil {
			runtime.GameBallOnDamage(source, target, *damage)
		}
		// 004E1136/004E1147 reload class/update after damage sound,
		// Vampirism and GameBall. Neither entry class nor the earlier
		// electric-state address owns the hurt-state decision.
		if target.Class().Has(object.ClassPlayer) && *damage >= 20 {
			if target.UpdateData == nil && !casterImpact {
				return defaultDamageUnsupported4E0B30(*runtime, "unsupported live player hurt update", target, source, weapon, *damage, typ)
			}
			state := target.UpdateDataPlayer().State
			if state != PlayerStateAttack && state != PlayerStateRaiseShield {
				if runtime.PlayerSetState == nil {
					return defaultDamageUnsupported4E0B30(*runtime, "unsupported live player hurt-state service", target, source, weapon, *damage, typ)
				}
				_ = runtime.PlayerSetState(target, PlayerStateRecoil)
			}
		}
	}
	if adjustFieldGuide && runtime.AdjustFieldGuide != nil {
		*damage = runtime.AdjustFieldGuide(source, target, *damage)
	}

	if source != nil {
		monster := source
		if !monster.Class().Has(object.ClassMonster) {
			monster = source.ObjOwner
		}
		if monster != nil && monster.Class().Has(object.ClassMonster) &&
			runtime.IsEnemy != nil && runtime.IsEnemy(target, monster) {
			// The shared original tail reloads the raw update after IsEnemy
			// and reads the live clock only when its cached latch is empty.
			MonsterHitLatch532880(monster, currentFrame)
		}
	}
	if target.HasEnchant(defaultDamageShieldEnchant4E0B30) && typ != object.DamagePoison {
		if typ != object.DamageManaBomb || source != target {
			if runtime.ShieldReduce == nil {
				return defaultDamageUnsupported4E0B30(*runtime, "unsupported live Shield reduction service", target, source, weapon, *damage, typ)
			}
			shieldSource := weapon
			if shieldSource == nil {
				shieldSource = source
			}
			runtime.ShieldReduce(target, damage, typ, shieldSource)
		}
		// 004E11FA also tests raw zero for a self-ManaBomb, even though
		// that gate skips reduction. Do not re-query after Shield depletion.
		if *damage == 0 {
			return false
		}
	}
	if runtime.DamageClear != nil {
		runtime.DamageClear(target, *damage)
	}
	return true
}

// The inline player damage path reaches the same original tail at 004E1131.
// Keep the partial runtime's admission contract and the live callback order.
func (runtime *PlayerDamageRuntime4E17B0) finishPlayerDamage_4E1131(
	target, source, weapon *Object,
	effective *int32, typ object.DamageType, frame uint32,
	latchMonsterHit, playerCharge bool,
) (handled, result bool) {
	// A newly installed live Defend can raise damage above the drop threshold
	// even when admission saw no effect. Do not silently skip the required
	// service or enter its source-less fault after the already-executed prefix.
	if *effective >= 30 && target.OwnedFirst != nil {
		if runtime.GameBallType == 0 {
			return playerDamageUnsupported4E17B0(*runtime, "unsupported live GameBall type", target, source, weapon, *effective, typ)
		}
		if playerDamageOwnsType4E17B0(target, runtime.GameBallType) {
			if runtime.GameBallOnDamage == nil {
				return playerDamageUnsupported4E17B0(*runtime, "unsupported live GameBall drop", target, source, weapon, *effective, typ)
			}
			if source == nil {
				return playerDamageUnsupported4E17B0(*runtime, "unsupported live source-less GameBall drop", target, source, weapon, *effective, typ)
			}
		}
	}
	if runtime.GameBallOnDamage != nil {
		runtime.GameBallOnDamage(source, target, *effective)
	}
	if latchMonsterHit {
		MonsterHitLatch532880(source, func() uint32 { return frame })
	}
	if playerCharge && *effective >= 20 && target.Class().Has(object.ClassPlayer) {
		// DefaultDamage's 004E1136/004E1147 reload class/update/state after
		// Defend, sound, Vampirism and GameBall. Entry state is not a hurt gate.
		if target.UpdateData == nil {
			reason := "unsupported live player charge hurt record"
			return playerDamageUnsupported4E17B0(*runtime, reason, target, source, weapon, *effective, typ)
		}
		state := target.UpdateDataPlayer().State
		if state != PlayerStateAttack && state != PlayerStateRaiseShield {
			if runtime.PlayerSetState == nil {
				reason := "missing live player charge hurt-state service"
				return playerDamageUnsupported4E17B0(*runtime, reason, target, source, weapon, *effective, typ)
			}
			runtime.PlayerSetState(target, PlayerStateRecoil)
		}
	}
	// 004E11BF queries Shield after the GameBall, monster latch and
	// recoil callbacks. The reduction can consume that buff.
	if target.HasEnchant(playerDamageShieldEnchant4E17B0) && typ != object.DamagePoison {
		if typ != object.DamageManaBomb || source != target {
			if runtime.ShieldReduce == nil {
				return playerDamageUnsupported4E17B0(*runtime, "unsupported live Shield reduction service", target, source, weapon, *effective, typ)
			}
			shieldSource := weapon
			if shieldSource == nil {
				shieldSource = source
			}
			runtime.ShieldReduce(target, effective, typ, shieldSource)
		}
		if *effective == 0 {
			return true, false
		}
	}
	runtime.DamageClear(target, *effective)
	return true, true
}
