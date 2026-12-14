package server

import (
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/unit/ai"
)

// GAME.EXE 004E1F84 (PE32 0x0E1F84) applies case-7 armor absorption,
// carry and wear after the NPC's source-only facing and shield checks.
func playerDamageNPCWeaponlessExplosion_4E1F84(
	target, source, weapon *Object,
	damage int32, typ object.DamageType,
	update *MonsterUpdateData,
	armorFlags uint32, armorValue float32,
	runtime PlayerDamageRuntime4E17B0,
) (handled, result bool) {
	update.LastHitKind = 0
	if source != nil {
		attackPos := source.PreviousPosition
		if runtime.BlockSourceOnlyExcluded == nil {
			return playerDamageUnsupported4E17B0(runtime, "missing NPC weapon-less EXPLOSION exclusion", target, source, weapon, damage, typ)
		}
		excluded := runtime.BlockSourceOnlyExcluded(source)
		front := false
		if !excluded {
			if runtime.BlockDirection == nil {
				return playerDamageUnsupported4E17B0(runtime, "missing NPC weapon-less EXPLOSION direction", target, source, weapon, damage, typ)
			}
			front = runtime.BlockDirection(target, attackPos)
		}
		if !target.Class().Has(object.ClassMonster) || target.Class().Has(object.ClassPlayer) || target.UpdateData == nil {
			return playerDamageUnsupported4E17B0(runtime, "unsupported live NPC weapon-less EXPLOSION block record", target, source, weapon, damage, typ)
		}
		if front && target.MonsterActionGet50A020() == ai.ACTION_BLOCK_ATTACK && armorFlags&0x3000000 != 0 {
			if runtime.Audio == nil || runtime.BlockDamagePercent == nil {
				return playerDamageUnsupported4E17B0(runtime, "missing NPC weapon-less EXPLOSION shield effect", target, source, weapon, damage, typ)
			}
			runtime.Audio(878, target)
			// 004E1BA7/004E1BBE read the attack's live class/subclass
			// after audio and reflection, even for a nonmissile entry.
			if source.Class().Has(object.ClassMissile) && uint32(source.SubClass())&0x70 == 0 {
				if runtime.ProjectileReflect == nil {
					return playerDamageUnsupported4E17B0(runtime, "missing NPC weapon-less EXPLOSION reflection", target, source, weapon, damage, typ)
				}
				runtime.ProjectileReflect(source, target)
				if source.Class().Has(object.ClassMissile) && uint32(source.SubClass())&2 == 0 {
					if runtime.ClearOwner == nil || runtime.SetOwner == nil {
						return playerDamageUnsupported4E17B0(runtime, "missing NPC weapon-less EXPLOSION shield owner", target, source, weapon, damage, typ)
					}
					runtime.ClearOwner(source)
					runtime.SetOwner(target, source)
				}
			}
			amount := playerDamageBlockAmount4E17B0(runtime.BlockDamagePercent(), damage)
			shield := playerDamageShieldItem4E17B0(target)
			if runtime.DamageBlockItem == nil || (shield != nil && (runtime.CanDamageBlockItem == nil || !runtime.CanDamageBlockItem(shield))) {
				return playerDamageUnsupported4E17B0(runtime, "unsupported NPC weapon-less EXPLOSION live shield wear", target, source, weapon, damage, typ)
			}
			if !runtime.DamageBlockItem(shield, target, source, source, amount, typ) && runtime.Unsupported != nil {
				runtime.Unsupported("NPC weapon-less EXPLOSION shield wear failed", target, source, weapon, damage, typ)
			}
			if shield != nil && shield.Flags().Has(object.FlagDestroyed) {
				if runtime.Melee.MonsterPopBlockAction == nil {
					return playerDamageUnsupported4E17B0(runtime, "missing NPC weapon-less EXPLOSION broken shield action", target, source, weapon, damage, typ)
				}
				runtime.Melee.MonsterPopBlockAction(target)
			}
			return true, false
		}
	}
	if runtime.DefaultDamage == nil || !playerDamageArmorReady4E17B0(target, runtime) {
		return playerDamageUnsupported4E17B0(runtime, "missing NPC weapon-less EXPLOSION armor/default service", target, source, weapon, damage, typ)
	}
	if runtime.QuestDamageScale == nil && runtime.QuestMode != nil && runtime.QuestMode() {
		return playerDamageUnsupported4E17B0(runtime, "missing NPC weapon-less EXPLOSION quest scale", target, source, weapon, damage, typ)
	}
	if !target.Class().Has(object.ClassMonster) || target.Class().Has(object.ClassPlayer) || target.UpdateData == nil {
		return playerDamageUnsupported4E17B0(runtime, "unsupported live NPC weapon-less EXPLOSION carry record", target, source, weapon, damage, typ)
	}
	factor := experienceAdd53TowardZero(1, -float64(armorValue))
	scaled := experienceSpill32TowardZero(experienceMul53TowardZero(factor, float64(damage)))
	var effective int32
	PlayerDamageCarry4E20F0(target, &effective, scaled)
	playerDamageApplyArmor4E17B0(target, source, weapon, damage-effective, typ, runtime)
	if update.LastHitKind == 0 {
		update.LastHitKind, update.LastHitCode = 2, uint32(typ)
	}
	if damage > 0 && effective == 0 {
		effective = 1
	}
	if runtime.QuestMode != nil && runtime.QuestMode() {
		if runtime.QuestDamageScale == nil {
			return playerDamageUnsupported4E17B0(runtime, "missing live NPC weapon-less EXPLOSION quest scale", target, source, weapon, damage, typ)
		}
		before := effective
		scale := runtime.QuestDamageScale()
		scaled := experienceSpill32TowardZero(experienceMul53TowardZero(float64(scale), float64(effective)))
		effective = netFXTruncateSignedDWORD419A70(scaled)
		if before > 0 && effective < 1 {
			effective = 1
		}
	}
	return true, runtime.DefaultDamage(target, source, weapon, effective, typ)
}
