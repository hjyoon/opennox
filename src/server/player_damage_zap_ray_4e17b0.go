package server

import (
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/unit/ai"
)

// GAME.EXE 004E18C4 (PE32 0x0E18C4) starts the cached hit marker/defense
// prefix. The type-16 jump-table entry at 004E1E83 (PE32 0x0E1E83) keeps
// raw damage for the shared Quest and DefaultDamage tail.
func playerDamagePlayerZapRay_4E18C4(
	target, source, weapon *Object,
	damage int32, typ object.DamageType,
	update *PlayerUpdateData,
	player *Player,
	runtime PlayerDamageRuntime4E17B0,
) (handled, result bool) {
	armorFlags := player.ArmorEquip
	// 004E18C4 clears the entry update base before ObserveClear and
	// Reflect. A callback can replace the live update without moving
	// this cached marker or the entry equipment mask.
	update.LastHitKind = 0
	if player.ObserveTarget() != nil {
		if runtime.ObserveClear == nil {
			return playerDamageUnsupported4E17B0(runtime, "missing player ZAP_RAY observe service", target, source, weapon, damage, typ)
		}
		runtime.ObserveClear(target)
	}
	if !target.Class().Has(object.ClassPlayer) || target.UpdateData == nil {
		return playerDamageUnsupported4E17B0(runtime, "unsupported live player ZAP_RAY observe record", target, source, weapon, damage, typ)
	}
	// Reflect selects the live attack class before the direction callback.
	// It uses current WorldPosition, not the later PreviousPosition snapshot.
	if target.HasEnchant(playerDamageReflectEnchant4E17B0) {
		reflectMissile := weapon.Class().Has(object.ClassMissile)
		if runtime.BlockDirection == nil {
			return playerDamageUnsupported4E17B0(runtime, "missing player ZAP_RAY Reflect direction service", target, source, weapon, damage, typ)
		}
		if runtime.BlockDirection(target, weapon.WorldPosition) {
			if reflectMissile {
				if runtime.ProjectileReflect == nil {
					return playerDamageUnsupported4E17B0(runtime, "missing player ZAP_RAY Reflect missile service", target, source, weapon, damage, typ)
				}
				runtime.ProjectileReflect(weapon, target)
				// 004E193C reloads subclass after reflection.
				if uint32(weapon.SubClass())&0x40 == 0 {
					if runtime.ClearOwner == nil {
						return playerDamageUnsupported4E17B0(runtime, "missing player ZAP_RAY Reflect clear-owner", target, source, weapon, damage, typ)
					}
					runtime.ClearOwner(weapon)
					if runtime.SetOwner == nil {
						return playerDamageUnsupported4E17B0(runtime, "missing player ZAP_RAY Reflect set-owner", target, source, weapon, damage, typ)
					}
					runtime.SetOwner(target, weapon)
				}
				// 004E1956 reloads class/subclass after owner callbacks.
				if weapon.Class().Has(object.ClassMissile) && uint32(weapon.SubClass())&2 != 0 {
					if runtime.ChangeOwner == nil {
						return playerDamageUnsupported4E17B0(runtime, "missing player ZAP_RAY Reflect change-owner", target, source, weapon, damage, typ)
					}
					runtime.ChangeOwner(weapon, target)
				}
			}
			if runtime.PointFX == nil {
				return playerDamageUnsupported4E17B0(runtime, "missing player ZAP_RAY Reflect FX service", target, source, weapon, damage, typ)
			}
			runtime.PointFX(132, target.WorldPosition)
			if runtime.Audio == nil {
				return playerDamageUnsupported4E17B0(runtime, "missing player ZAP_RAY Reflect audio service", target, source, weapon, damage, typ)
			}
			runtime.Audio(122, target)
			return true, false
		}
	}
	attackPos := weapon.PreviousPosition
	if runtime.BlockSourceExcluded == nil {
		return playerDamageUnsupported4E17B0(runtime, "missing player ZAP_RAY exclusion service", target, source, weapon, damage, typ)
	}
	excluded := runtime.BlockSourceExcluded(weapon)
	if source != weapon && target.Class().Has(object.ClassPlayer) {
		// 004E1AA2 attributes the live weapon type after exclusions,
		// while retaining the cached entry update address.
		update.LastHitKind, update.LastHitCode = 1, uint32(weapon.TypeInd)
	}
	if !excluded {
		if runtime.BlockDirection == nil {
			return playerDamageUnsupported4E17B0(runtime, "missing player ZAP_RAY block direction service", target, source, weapon, damage, typ)
		}
		if runtime.BlockDirection(target, attackPos) {
			if !target.Class().Has(object.ClassPlayer) || target.UpdateData == nil {
				return playerDamageUnsupported4E17B0(runtime, "unsupported live player ZAP_RAY block record", target, source, weapon, damage, typ)
			}
			// 004E1B56 uses cached equipment and post-facing cached
			// stance. Type 16 skips the later melee berserker block.
			if update.State == PlayerStateShieldRaised && armorFlags&0x3000000 != 0 {
				if runtime.Audio == nil {
					return playerDamageUnsupported4E17B0(runtime, "missing player ZAP_RAY shield audio service", target, source, weapon, damage, typ)
				}
				runtime.Audio(878, target)
				// Reload after audio and reflection, as 004E1BA7/1BBE do.
				if weapon.Class().Has(object.ClassMissile) && uint32(weapon.SubClass())&0x70 == 0 {
					if runtime.ProjectileReflect == nil {
						return playerDamageUnsupported4E17B0(runtime, "missing player ZAP_RAY shield reflection service", target, source, weapon, damage, typ)
					}
					runtime.ProjectileReflect(weapon, target)
					if weapon.Class().Has(object.ClassMissile) && uint32(weapon.SubClass())&2 == 0 {
						if runtime.ClearOwner == nil || runtime.SetOwner == nil {
							return playerDamageUnsupported4E17B0(runtime, "missing player ZAP_RAY shield owner service", target, source, weapon, damage, typ)
						}
						runtime.ClearOwner(weapon)
						runtime.SetOwner(target, weapon)
					}
				}
				if runtime.BlockDamagePercent == nil {
					return playerDamageUnsupported4E17B0(runtime, "missing player ZAP_RAY shield balance service", target, source, weapon, damage, typ)
				}
				amount := playerDamageBlockAmount4E17B0(runtime.BlockDamagePercent(), damage)
				// 004E1BFD selects live inventory after sound/reflection/
				// balance; nil/no-health wear is a successful no-op.
				shield := playerDamageShieldItem4E17B0(target)
				if shield != nil && (runtime.CanDamageBlockItem == nil || !runtime.CanDamageBlockItem(shield)) {
					return playerDamageUnsupported4E17B0(runtime, "player ZAP_RAY shield durability callback", target, source, weapon, damage, typ)
				}
				if runtime.DamageBlockItem == nil {
					return playerDamageUnsupported4E17B0(runtime, "missing player ZAP_RAY shield wear service", target, source, weapon, damage, typ)
				}
				if !runtime.DamageBlockItem(shield, target, source, weapon, amount, typ) && runtime.Unsupported != nil {
					runtime.Unsupported("player ZAP_RAY shield durability failed", target, source, weapon, damage, typ)
				}
				if shield != nil && shield.Flags().Has(object.FlagDestroyed) {
					if runtime.PlayerSetState == nil || !target.Class().Has(object.ClassPlayer) || target.UpdateData == nil {
						return playerDamageUnsupported4E17B0(runtime, "unsupported live player ZAP_RAY broken-shield state", target, source, weapon, damage, typ)
					}
					runtime.PlayerSetState(target, PlayerStateIdle)
				}
				return true, false
			}
		}
	}
	if !target.Class().Has(object.ClassPlayer) || target.UpdateData == nil ||
		!weapon.Class().Has(object.ClassSimple) || !weapon.Class().Has(object.ClassImmobile) ||
		weapon.Class().HasAny(object.MaskUnits|object.ClassWeapon|object.ClassWand) {
		return playerDamageUnsupported4E17B0(runtime, "unsupported live player ZAP_RAY tail record", target, source, weapon, damage, typ)
	}
	// Type 16 skips GreatSword and armor/carry even when an observer
	// callback introduced the missile class. Raw zero
	// stays zero; the later Quest minimum applies only to positive input.
	if update.LastHitKind == 0 {
		update.LastHitKind, update.LastHitCode = 2, uint32(typ)
	}
	if runtime.GodMode != nil && runtime.GodMode() && target.Class().Has(object.ClassPlayer) {
		return true, true
	}
	effective := damage
	if runtime.QuestMode != nil && runtime.QuestMode() {
		if runtime.QuestDamageScale == nil {
			return playerDamageUnsupported4E17B0(runtime, "missing live player ZAP_RAY quest damage service", target, source, weapon, damage, typ)
		}
		effective = scalePlayerDamageForQuest_4E2052(damage, runtime.QuestDamageScale())
	}
	if runtime.DefaultDamage == nil || !target.Class().Has(object.ClassPlayer) || target.UpdateData == nil {
		return playerDamageUnsupported4E17B0(runtime, "unsupported live player ZAP_RAY default service/record", target, source, weapon, damage, typ)
	}
	return true, runtime.DefaultDamage(target, source, weapon, effective, typ)
}

// GAME.EXE 004E18D1 (PE32 0x0E18D1) clears the NPC's cached hit marker
// before its Reflect and shield checks on the way to the same type-16 tail.
func playerDamageNPCZapRay_4E18D1(
	target, source, weapon *Object,
	damage int32, typ object.DamageType,
	update *MonsterUpdateData,
	armorFlags uint32,
	runtime PlayerDamageRuntime4E17B0,
) (handled, result bool) {
	update.LastHitKind = 0
	if target.HasEnchant(playerDamageReflectEnchant4E17B0) {
		if runtime.BlockDirection == nil {
			return playerDamageUnsupported4E17B0(runtime, "missing NPC ZAP_RAY Reflect direction service", target, source, weapon, damage, typ)
		}
		if runtime.BlockDirection(target, weapon.WorldPosition) {
			// The nonmissile branch was selected before the direction
			// callback; a callback changing class must not reselect it.
			if runtime.PointFX == nil {
				return playerDamageUnsupported4E17B0(runtime, "missing NPC ZAP_RAY Reflect FX service", target, source, weapon, damage, typ)
			}
			runtime.PointFX(132, target.WorldPosition)
			if runtime.Audio == nil {
				return playerDamageUnsupported4E17B0(runtime, "missing NPC ZAP_RAY Reflect audio service", target, source, weapon, damage, typ)
			}
			runtime.Audio(122, target)
			return true, false
		}
	}
	attackPos := weapon.PreviousPosition
	if runtime.BlockSourceExcluded == nil {
		return playerDamageUnsupported4E17B0(runtime, "missing NPC ZAP_RAY exclusion service", target, source, weapon, damage, typ)
	}
	excluded := runtime.BlockSourceExcluded(weapon)
	if !target.Class().Has(object.ClassMonster) || target.Class().Has(object.ClassPlayer) {
		return playerDamageUnsupported4E17B0(runtime, "unsupported live NPC ZAP_RAY marker record", target, source, weapon, damage, typ)
	}
	if source != weapon {
		// 004E1B0D reads the live type after exclusions, but keeps the
		// entry update base, even when a callback replaces UpdateData.
		update.LastHitKind, update.LastHitCode = 1, uint32(weapon.TypeInd)
	}
	if !excluded {
		if runtime.BlockDirection == nil {
			return playerDamageUnsupported4E17B0(runtime, "missing NPC ZAP_RAY block direction service", target, source, weapon, damage, typ)
		}
		if runtime.BlockDirection(target, attackPos) {
			if !target.Class().Has(object.ClassMonster) || target.Class().Has(object.ClassPlayer) || target.UpdateData == nil {
				return playerDamageUnsupported4E17B0(runtime, "unsupported live NPC ZAP_RAY block record", target, source, weapon, damage, typ)
			}
			if target.MonsterActionGet50A020() == ai.ACTION_BLOCK_ATTACK && armorFlags&0x3000000 != 0 {
				if runtime.Audio == nil {
					return playerDamageUnsupported4E17B0(runtime, "missing NPC ZAP_RAY shield audio service", target, source, weapon, damage, typ)
				}
				runtime.Audio(878, target)
				// 004E1BA7 and 004E1BBE reload class/subclass after the
				// audio/reflection callbacks rather than caching ownership.
				if weapon.Class().Has(object.ClassMissile) && uint32(weapon.SubClass())&0x70 == 0 {
					if runtime.ProjectileReflect == nil {
						return playerDamageUnsupported4E17B0(runtime, "missing NPC ZAP_RAY shield reflection service", target, source, weapon, damage, typ)
					}
					runtime.ProjectileReflect(weapon, target)
					if weapon.Class().Has(object.ClassMissile) && uint32(weapon.SubClass())&2 == 0 {
						if runtime.ClearOwner == nil || runtime.SetOwner == nil {
							return playerDamageUnsupported4E17B0(runtime, "missing NPC ZAP_RAY shield owner service", target, source, weapon, damage, typ)
						}
						runtime.ClearOwner(weapon)
						runtime.SetOwner(target, weapon)
					}
				}
				if runtime.BlockDamagePercent == nil {
					return playerDamageUnsupported4E17B0(runtime, "missing NPC ZAP_RAY shield balance service", target, source, weapon, damage, typ)
				}
				amount := playerDamageBlockAmount4E17B0(runtime.BlockDamagePercent(), damage)
				// 004E1BFD selects the live inventory shield only after
				// audio/reflection/balance. Nil/no-health wear is a no-op.
				shield := playerDamageShieldItem4E17B0(target)
				if shield != nil && (runtime.CanDamageBlockItem == nil || !runtime.CanDamageBlockItem(shield)) {
					return playerDamageUnsupported4E17B0(runtime, "NPC ZAP_RAY shield durability callback", target, source, weapon, damage, typ)
				}
				if runtime.DamageBlockItem == nil {
					return playerDamageUnsupported4E17B0(runtime, "missing NPC ZAP_RAY shield wear service", target, source, weapon, damage, typ)
				}
				if !runtime.DamageBlockItem(shield, target, source, weapon, amount, typ) && runtime.Unsupported != nil {
					runtime.Unsupported("NPC ZAP_RAY shield durability failed", target, source, weapon, damage, typ)
				}
				if shield != nil && shield.Flags().Has(object.FlagDestroyed) {
					if runtime.Melee.MonsterPopBlockAction == nil || !target.Class().Has(object.ClassMonster) || target.Class().Has(object.ClassPlayer) || target.UpdateData == nil {
						return playerDamageUnsupported4E17B0(runtime, "unsupported live NPC ZAP_RAY broken-shield action", target, source, weapon, damage, typ)
					}
					runtime.Melee.MonsterPopBlockAction(target)
				}
				return true, false
			}
		}
	}
	if !target.Class().Has(object.ClassMonster) || target.Class().Has(object.ClassPlayer) ||
		!weapon.Class().Has(object.ClassSimple) || !weapon.Class().Has(object.ClassImmobile) ||
		weapon.Class().HasAny(object.MaskUnits|object.ClassWeapon|object.ClassWand|object.ClassMissile) {
		return playerDamageUnsupported4E17B0(runtime, "unsupported live NPC ZAP_RAY tail record", target, source, weapon, damage, typ)
	}
	// Nonmissile type 16 skips GreatSword at 004E1C23 and enters
	// 004E1E83 raw: no armor, electric scale, carry or hurt state.
	if update.LastHitKind == 0 {
		update.LastHitKind, update.LastHitCode = 2, uint32(typ)
	}
	effective := damage
	if runtime.GodMode != nil && runtime.GodMode() && target.Class().Has(object.ClassPlayer) {
		return true, true
	}
	if runtime.QuestMode != nil && runtime.QuestMode() {
		if runtime.QuestDamageScale == nil {
			return playerDamageUnsupported4E17B0(runtime, "missing live NPC ZAP_RAY quest damage service", target, source, weapon, damage, typ)
		}
		effective = scalePlayerDamageForQuest_4E2052(damage, runtime.QuestDamageScale())
	}
	if runtime.DefaultDamage == nil || !target.Class().Has(object.ClassMonster) || target.Class().Has(object.ClassPlayer) || target.UpdateData == nil {
		return playerDamageUnsupported4E17B0(runtime, "unsupported live NPC ZAP_RAY default service/record", target, source, weapon, damage, typ)
	}
	return true, runtime.DefaultDamage(target, source, weapon, effective, typ)
}

// GAME.EXE 004E2052 (PE32 0x0E2052) multiplies under the startup x87
// control word, spills to binary32, then converts the signed damage.
func scalePlayerDamageForQuest_4E2052(damage int32, scale float32) int32 {
	product := experienceMul53TowardZero(float64(scale), float64(damage))
	scaled := netFXTruncateSignedDWORD419A70(experienceSpill32TowardZero(product))
	if damage > 0 && scaled < 1 {
		return 1
	}
	return scaled
}
