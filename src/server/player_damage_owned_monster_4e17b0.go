package server

import (
	"math"
	"unsafe"

	"github.com/opennox/libs/object"
)

// Script Damage resolves a distinct terminal player owner, while retaining
// the initialized monster as the actual attack. Ordinary native strikes
// keep their existing unit-as-source-and-weapon path.
func playerDamageOwnedMonsterShape4E17B0(source, weapon *Object, _ object.DamageType) bool {
	return source != nil && weapon != nil && source != weapon && source.UpdateData != nil && weapon.UpdateData != nil &&
		source.Class().Has(object.ClassPlayer) && !source.Class().HasAny(object.ClassMonster|object.ClassWeapon|object.ClassWand|object.ClassMissile) && source.UpdateDataPlayer().Player != nil &&
		weapon.Class().Has(object.ClassMonster) && !weapon.Class().HasAny(object.ClassPlayer|object.ClassWeapon|object.ClassWand|object.ClassMissile)
}

// PlayerDamageWear4E17B0 binds the whole-inventory armor and block services
// used by the original damage callback.
type PlayerDamageWear4E17B0 struct {
	Armor func(target, source, weapon *Object, damage int32, typ object.DamageType)
	Block func(target, source, weapon *Object, mask uint32, amount float32, typ object.DamageType)
}

// PlayerDamageFallback4E17B0 applies the original prefix and damage switch
// for attacks that fall through the registered player's specialized handlers.
func PlayerDamageFallback4E17B0(
	target, source, weapon *Object, damage int32, typ object.DamageType,
	r PlayerDamageRuntime4E17B0, wear PlayerDamageWear4E17B0,
) bool {
	if target == nil {
		return false
	}
	r.wear = wear
	handled, result := playerDamageNonItem4E17B0(target, source, weapon, damage, typ, r)
	return handled && result
}

// Cache target layout/equipment before observer callbacks, but reload live
// attack positions, classes, ownership, inventory and carry at original use.
func playerDamageNonItem4E17B0(
	target, source, weapon *Object, damage int32, typ object.DamageType, r PlayerDamageRuntime4E17B0,
) (handled, result bool) {
	reject := func(reason string) (bool, bool) {
		return playerDamageUnsupported4E17B0(r, reason, target, source, weapon, damage, typ)
	}
	if target.Flags().HasAny(object.FlagNoUpdate | object.FlagDead) {
		return true, false
	}
	if target.HasEnchant(playerDamageInvulnerableEnchant4E17B0) {
		if r.Frame == nil {
			return reject("missing non-item attack invulnerability frame")
		}
		if byte(r.Frame())&3 == 0 {
			if r.Audio == nil {
				return reject("missing non-item attack invulnerability audio")
			}
			r.Audio(71, target)
		}
		return true, true
	}
	if r.CoopMode != nil && r.CoopMode() && source.FindOwnerChainPlayer() == target && target.Class().Has(object.ClassPlayer) && typ != object.DamageManaBomb {
		return true, false
	}
	// The selected update and player-info dereferences are deliberately at
	// their original use, after the early flags/buff/Coop gates. In particular,
	// an absent live record is not turned into a silently ignored hit.
	if target.UpdateData == nil {
		return reject("missing non-item attack target update")
	}
	attack := weapon
	if attack == nil {
		attack = source
	}
	cached := target.UpdateData
	var weaponFlags, armorFlags uint32
	var absorption float32
	if target.Class().Has(object.ClassPlayer) {
		update := target.UpdateDataPlayer()
		if update.Player == nil {
			return reject("missing non-item attack target player info")
		}
		weaponFlags, armorFlags = update.Player.WeaponEquip, update.Player.ArmorEquip
		absorption = math.Float32frombits(update.ArmorAbsorptionBits)
		if update.Player.StatusFlags&1 != 0 {
			return true, false
		}
	} else {
		if !target.Class().Has(object.ClassMonster) || uint32(target.SubClass())&0x10 == 0 {
			return reject("unsupported non-item attack target")
		}
		update := target.UpdateDataMonster()
		weaponFlags, armorFlags = update.WeaponEquipFlags, update.ArmorEquipFlags
		absorption = math.Float32frombits(update.ArmorAbsorptionBits)
	}
	marker, _ := playerDamageCasterImpactMarker4E17B0(target, cached)
	*marker = 0
	if target.Class().Has(object.ClassPlayer) && target.UpdateDataPlayer().Player.ObserveTarget() != nil {
		if r.ObserveClear == nil {
			return reject("missing non-item attack observe clear")
		}
		r.ObserveClear(target)
	}
	// Reflect selects the live attack after observer callbacks. Nonmissile
	// types16/17 have their original point-FX/audio-only reflection branch.
	if attack != nil && target.HasEnchant(playerDamageReflectEnchant4E17B0) &&
		(attack.Class().Has(object.ClassMissile) || typ == object.DamageZapRay || typ == object.DamageAirborneElectric) {
		missile := attack.Class().Has(object.ClassMissile)
		if r.BlockDirection == nil {
			return reject("missing non-item attack Reflect direction")
		}
		if r.BlockDirection(target, attack.WorldPosition) {
			if missile {
				if r.ProjectileReflect == nil {
					return reject("missing non-item attack Reflect service")
				}
				r.ProjectileReflect(attack, target)
				if uint32(attack.SubClass())&0x40 == 0 {
					if r.ClearOwner == nil || r.SetOwner == nil {
						return reject("missing non-item attack Reflect owner")
					}
					r.ClearOwner(attack)
					r.SetOwner(target, attack)
				}
				if attack.Class().Has(object.ClassMissile) && uint32(attack.SubClass())&2 != 0 {
					if r.ChangeOwner == nil {
						return reject("missing non-item attack Reflect change owner")
					}
					r.ChangeOwner(attack, target)
				}
			}
			if typ == object.DamageZapRay {
				if r.PointFX == nil {
					return reject("missing non-item attack Reflect FX")
				}
				r.PointFX(132, target.WorldPosition)
			}

			if r.Audio == nil {
				return reject("missing non-item attack Reflect audio")
			}
			r.Audio(122, target)
			return true, false
		}
	}
	if source != nil {
		pos := attack.PreviousPosition
		exclusion := r.BlockSourceExcluded
		if weapon == nil {
			exclusion = r.BlockSourceOnlyExcluded
		}
		if exclusion == nil {
			return reject("missing non-item attack exclusion")
		}
		excluded := exclusion(attack)
		if weapon != nil && source != weapon {
			if marker, kind := playerDamageCasterImpactMarker4E17B0(target, cached); marker != nil {
				*marker, *kind = 1, uint32(weapon.TypeInd)
			}
		} else if weapon == nil && (typ == object.DamageCrush || typ == object.DamageClaw) {
			if marker, kind := playerDamageCasterImpactMarker4E17B0(target, cached); marker != nil {
				*marker, *kind = 1, uint32(source.TypeInd)
			}
		}
		if !excluded && typ != object.DamageManaBomb {
			if r.BlockDirection == nil {
				return reject("missing non-item attack block direction")
			}
			if r.BlockDirection(target, pos) {
				if blocked, h, result := playerDamageCasterImpactBlock4E17B0(target, source, weapon, cached, weaponFlags, armorFlags, damage, typ, r); blocked {
					return h, result
				}
			}
		}
	}
	return playerDamageNonItemSwitch4E17B0(target, source, weapon, cached, absorption, damage, typ, r)
}

// 004E1E83..004E2040 retains the actual owner and attack through every type.
// The marker base is cached; its layout follows the live class. Carry uses
// the live update, including changes made by electric scaling or armor wear.
func playerDamageNonItemSwitch4E17B0(target, source, weapon *Object, cached unsafe.Pointer, absorption float32, damage int32, typ object.DamageType, r PlayerDamageRuntime4E17B0) (bool, bool) {
	reject := func(reason string) (bool, bool) {
		return playerDamageUnsupported4E17B0(r, reason, target, source, weapon, damage, typ)
	}
	physical := typ == object.DamageBlade || typ == object.DamageCrush || typ == object.DamageImpale || typ == object.DamageExplosion || typ == object.DamageBite || typ == object.DamageClaw || typ == object.DamageImpact
	electric := typ == object.DamageElectric || typ == object.DamageAirborneElectric
	wearArmor := physical || electric || typ == object.DamageFlame || typ == object.DamageLava
	if wearArmor && r.wear.Armor == nil && !playerDamageArmorReady4E17B0(target, r) {
		return reject("unsupported non-item attack armor durability")
	}
	effective, wear := damage, damage
	if physical || electric {
		var scaled float32
		if electric {
			if r.ElectricArmorScale == nil {
				return reject("missing non-item attack electric armor scale")
			}
			scaled = experienceSpill32TowardZero(experienceMul53TowardZero(float64(r.ElectricArmorScale(target)), float64(damage)))
		} else {
			factor := float64(absorption)
			if typ == object.DamageCrush {
				factor = experienceMul53TowardZero(factor, .5)
			}
			factor = experienceAdd53TowardZero(1, -factor)
			scaled = experienceSpill32TowardZero(experienceMul53TowardZero(factor, float64(damage)))
		}
		// The original startup CW applies to every branch here. Keep the
		// binary32 spill and reload the live carry after electric callbacks.
		PlayerDamageCarry4E20F0(target, &effective, scaled)
		if !electric {
			wear = damage - effective
		}
	}
	if wearArmor {
		if r.wear.Armor != nil {
			r.wear.Armor(target, source, weapon, wear, typ)
		} else {
			playerDamageApplyArmor4E17B0(target, source, weapon, wear, typ, r)
		}
	}
	if typ >= object.DamageBlade && typ <= object.DamageAirborneElectric && typ != object.DamageDeathMagic {
		if marker, kind := playerDamageCasterImpactMarker4E17B0(target, cached); marker != nil && *marker == 0 {
			*marker, *kind = 2, uint32(typ)
		}
	}
	if damage > 0 && effective == 0 {
		effective = 1
	}
	if r.GodMode != nil && r.GodMode() && target.Class().Has(object.ClassPlayer) {
		return true, true
	}
	if r.QuestMode != nil && r.QuestMode() {
		if r.QuestDamageScale == nil {
			return reject("missing non-item attack Quest scale")
		}
		before := effective
		scale := r.QuestDamageScale()
		scaled := experienceSpill32TowardZero(experienceMul53TowardZero(float64(scale), float64(effective)))
		effective = netFXTruncateSignedDWORD419A70(scaled)
		if before > 0 && effective < 1 {
			effective = 1
		}
	}
	if r.DefaultDamage == nil {
		return reject("missing non-item attack default damage")
	}
	return true, r.DefaultDamage(target, source, weapon, effective, typ)
}
