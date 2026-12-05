package legacy

import (
	"image"
	"log/slog"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

type objectDamageIdentities struct {
	Default          unsafe.Pointer
	Skeleton         unsafe.Pointer
	Player           unsafe.Pointer
	Stone            unsafe.Pointer
	MechGolem        unsafe.Pointer
	Flammable        unsafe.Pointer
	BlackPowder      unsafe.Pointer
	Armor            unsafe.Pointer
	Weapon           unsafe.Pointer
	Ball             unsafe.Pointer
	MonsterGenerator unsafe.Pointer
	DefaultSound     unsafe.Pointer
	PlayerSound      unsafe.Pointer
}

var rawDamageCallbackIDs = [...]unsafe.Pointer{
	objectDamageIDs.Skeleton,
	objectDamageIDs.Stone,
	objectDamageIDs.MechGolem,
	objectDamageIDs.Flammable,
	objectDamageIDs.BlackPowder,
	objectDamageIDs.DefaultSound,
	objectDamageIDs.PlayerSound,
}

func init() {
	server.DefaultDamage = objectDamageIDs.Default
	server.DefaultDamageSound = objectDamageIDs.DefaultSound

	server.RegisterObjectDamageGo("DefaultDamage", objectDamageIDs.Default, defaultDamageCallNative4E0B30)
	server.RegisterObjectDamageGo("SkeletonDamage", objectDamageIDs.Skeleton, func(target, source, weapon *server.Object, damage int32, typ object.DamageType) bool {
		s := GetServer().S()
		return server.SkeletonDamage4E23C0(target, source, weapon, damage, typ, server.SkeletonDamageRuntime4E23C0{
			Frame: s.Frame,
			Audio: func(id int, obj *server.Object) {
				s.Audio.EventObj(sound.ID(id), obj, 0, 0)
			},
			Direction: func(pos types.Pointf, direction int16, attackPos types.Pointf) int32 {
				return int32(Nox_server_testTwoPointsAndDirection_4E6E50(pos, direction, attackPos))
			},
			Default: defaultDamageCallNative4E0B30,
		})
	})
	server.RegisterObjectDamageGo("PlayerDamage", objectDamageIDs.Player, playerDamageCall4E17B0)
	server.RegisterObjectDamageGo("StoneDamage", objectDamageIDs.Stone, func(target, source, weapon *server.Object, damage int32, typ object.DamageType) bool {
		return server.StoneDamage4E24B0(target, source, weapon, damage, typ, defaultDamageCallNative4E0B30)
	})
	server.RegisterObjectDamageGo("MechGolemDamage", objectDamageIDs.MechGolem, func(target, source, weapon *server.Object, damage int32, typ object.DamageType) bool {
		return server.MechGolemDamage4E24E0(target, source, weapon, damage, typ, defaultDamageCallNative4E0B30)
	})
	server.RegisterObjectDamageGo("FlammableDamage", objectDamageIDs.Flammable, func(target, source, weapon *server.Object, damage int32, typ object.DamageType) bool {
		return server.FlammableDamage4E2520(target, source, weapon, damage, typ, defaultDamageCallNative4E0B30)
	})
	server.RegisterObjectDamageGo("BlackPowderDamage", objectDamageIDs.BlackPowder, func(target, source, weapon *server.Object, damage int32, typ object.DamageType) bool {
		return server.BlackPowderDamage4E2560(target, source, weapon, damage, typ, defaultDamageCallNative4E0B30)
	})
	server.RegisterObjectDamageGo("ArmorDamage", objectDamageIDs.Armor, armorDamageCallNative4E1500)
	server.RegisterObjectDamageGo("WeaponDamage", objectDamageIDs.Weapon, weaponDamageCallNative4E14B0)
	server.RegisterObjectDamageGo("BallDamage", objectDamageIDs.Ball, server.BallDamage4E14A0)
	server.RegisterObjectDamageGo("MonsterGeneratorDamage", objectDamageIDs.MonsterGenerator, func(target, source, weapon *server.Object, damage int32, typ object.DamageType) bool {
		return Nox_xxx_damageMonsterGen_4E27D0(target, source, weapon, damage, int32(typ)) != 0
	})

	server.RegisterObjectDamageSound("DefaultDamageSound", objectDamageIDs.DefaultSound)
	server.RegisterObjectDamageSound("PlayerDamageSound", objectDamageIDs.PlayerSound)
}

func defaultDamageCallNative4E0B30(target, source, weapon *server.Object, damage int32, typ object.DamageType) bool {
	s := GetServer().S()
	return server.DefaultDamageWorld4E0B30(target, source, weapon, damage, typ, defaultDamageWorldRuntime4E0B30(s))
}

func defaultDamageWorldRuntime4E0B30(s *server.Server) server.DefaultDamageWorldRuntime4E0B30 {
	return server.DefaultDamageWorldRuntime4E0B30{
		Frame:         s.Frame,
		GameplayFlag1: func() bool { return noxflags.HasGamePlay(noxflags.GameplayTeamDamage) },
		QuestMode:     func() bool { return noxflags.HasGame(noxflags.GameModeQuest) },
		IsZombie:      s.IsZombie,
		IsEnemy:       s.IsEnemyTo,
		Audio: func(id int, obj *server.Object) {
			s.Audio.EventObj(sound.ID(id), obj, 0, 0)
		},
		BuffOff: Nox_xxx_spellBuffOff_4FF5B0,
		FireProtection: func(target *server.Object) float64 {
			return fireProtectionCall4DFE40(s, target)
		},
		ElectricProtection: func(target *server.Object) float64 {
			return electricProtectionCall4DFF40(s, target)
		},
		MonsterHasHitSound: func(monster *server.Object) bool {
			if monster == nil || monster.UpdateData == nil || !monster.Class().Has(object.ClassMonster) {
				return false
			}
			soundSet := monster.UpdateDataMonster().SoundSet
			if soundSet == nil {
				return false
			}
			id := sound.ID(*(*uint32)(unsafe.Add(soundSet, 8*4)))
			return id != 0 && s.Audio.SampleReferenceCount_501940(id) > 0
		},
		DefaultDamageSound: func(target, source *server.Object) {
			server.Nox_xxx_soundDefaultDamageSound_532E20(target, source)
		},
		PlayerDamageSound: func(target, source *server.Object) {
			Nox_xxx_soundPlayerDamageSound_5328B0(target, source)
		},
		GameBallType: uint16(s.Types.GameBallID()),
		GameBallOnDamage: func(source, target *server.Object, damage int32) {
			s.GameBallOnPlayerDamage4E1230(source, target, damage, gameBallPlayerDamageRuntime4E1230(s))
		},
		AdjustFieldGuide: func(source, target *server.Object, damage int32) int32 {
			if !noxflags.HasGame(noxflags.GameModeCoop | noxflags.GameModeQuest) {
				return damage
			}
			return s.DefaultDamageFieldGuide4E0B30(source, target, damage)
		},
		BalanceFloatInd: func(key string, index int) float64 {
			return s.Balance.FloatInd(key, index)
		},
		CallDamage: func(target, source, weapon *server.Object, damage int32, typ object.DamageType) bool {
			return target.CallDamage(source, weapon, int(damage), typ)
		},
		PlayerSetState: Nox_xxx_playerSetState_4FA020,
		AdjustHP: func(unit *server.Object, delta int32) {
			unitAdjustHPCall4EE460(unit, delta)
		},
		VampirismFX: func(id int, source, target image.Point, amount uint16) {
			s.SendVampirismFX_523270(netmsg.Op(id), source, target, int(amount))
		},
		ShieldReduce: func(target *server.Object, damage *int32, typ object.DamageType, source *server.Object) {
			spellShieldReduceDamageNative52F710(s, target, damage, typ, source)
		},
		CanApplyLateDefend:  playerDamageCanApplyLateDefendNative4E1320,
		ApplyLateDefend:     playerDamageApplyLateDefendNative4E1320,
		CanApplyPreDamage:   itemPreDamageCanApplyNative4E13B0,
		ApplyPreDamage:      itemPreDamageApplyNative4E13B0,
		DamageClear:         unitDamageClearCall4EE5E0,
		DefaultDamageSoundC: objectDamageIDs.DefaultSound,
		PlayerDamageSoundC:  objectDamageIDs.PlayerSound,
		Unsupported: func(reason string, target, source, weapon *server.Object, damage int32, typ object.DamageType) {
			if s.Log == nil {
				return
			}
			objectFields := func(obj *server.Object) (uint64, uint64, uint64, uint64, string, uint64) {
				if obj == nil {
					return 0, 0, 0, 0, "", 0
				}
				name := ""
				if ot := s.Types.ByInd(int(obj.TypeInd)); ot != nil {
					name = ot.ID()
				}
				return uint64(obj.TypeInd), uint64(obj.ObjClass), uint64(obj.ObjSubClass), uint64(obj.ObjFlags), name, uint64(uintptr(obj.CObj()))
			}
			targetType, targetClass, targetSubClass, targetFlags, targetName, targetPtr := objectFields(target)
			sourceType, sourceClass, sourceSubClass, sourceFlags, sourceName, sourcePtr := objectFields(source)
			weaponType, weaponClass, weaponSubClass, weaponFlags, weaponName, weaponPtr := objectFields(weapon)
			s.Log.Error("DefaultDamage native branch is not ported",
				slog.String("reason", reason),
				slog.Uint64("target_ptr", targetPtr),
				slog.Uint64("target_type", targetType),
				slog.String("target_name", targetName),
				slog.Uint64("target_class", targetClass),
				slog.Uint64("target_subclass", targetSubClass),
				slog.Uint64("target_flags", targetFlags),
				slog.Int64("damage", int64(damage)),
				slog.Int64("damage_type", int64(typ)),
				slog.Uint64("source_ptr", sourcePtr),
				slog.Uint64("source_type", sourceType),
				slog.String("source_name", sourceName),
				slog.Uint64("source_class", sourceClass),
				slog.Uint64("source_subclass", sourceSubClass),
				slog.Uint64("source_flags", sourceFlags),
				slog.Uint64("weapon_ptr", weaponPtr),
				slog.Uint64("weapon_type", weaponType),
				slog.String("weapon_name", weaponName),
				slog.Uint64("weapon_class", weaponClass),
				slog.Uint64("weapon_subclass", weaponSubClass),
				slog.Uint64("weapon_flags", weaponFlags),
			)
		},
	}
}

func playerDamageCall4E17B0(target, source, weapon *server.Object, damage int32, typ object.DamageType) bool {
	s := GetServer().S()
	r := playerDamageRuntime4E17B0(s)
	handled, result := server.PlayerDamageNative4E17B0(target, source, weapon, damage, typ, r)
	if handled {
		return result
	}
	if unsafe.Sizeof(uintptr(0)) == 4 {
		return playerDamageFallbackCall4E17B0(target, source, weapon, damage, typ, r)
	}
	return false
}

func playerDamageRuntime4E17B0(s *server.Server) server.PlayerDamageRuntime4E17B0 {
	return server.PlayerDamageRuntime4E17B0{
		Melee:            playerDamageMeleeRuntime4E17B0(s),
		Frame:            s.Frame,
		CoopMode:         func() bool { return noxflags.HasGame(noxflags.GameModeCoop) },
		GameplayFlag1:    func() bool { return noxflags.HasGamePlay(noxflags.GameplayTeamDamage) },
		QuestMode:        func() bool { return noxflags.HasGame(noxflags.GameModeQuest) },
		QuestDamageScale: func() float32 { return float32(questParameterFloat(questDamageScale)) },
		GodMode:          func() bool { return noxflags.HasEngine(noxflags.EngineGodMode) },
		IsEnemy:          s.IsEnemyTo,
		SentryGlobeType:  uint16(s.Types.IndByID("SentryGlobe")),
		GameBallType:     uint16(s.Types.GameBallID()),
		GameBallOnDamage: func(source, target *server.Object, damage int32) {
			s.GameBallOnPlayerDamage4E1230(source, target, damage, gameBallPlayerDamageRuntime4E1230(s))
		},
		Audio: func(id int, obj *server.Object) {
			s.Audio.EventObj(sound.ID(id), obj, 0, 0)
		},
		BuffOff: Nox_xxx_spellBuffOff_4FF5B0,
		ObserveClear: func(player *server.Object) {
			if Nox_xxx_playerObserveClear_4DDEF0 != nil {
				Nox_xxx_playerObserveClear_4DDEF0(player)
			}
		},
		ItemArmorValue: func(item *server.Object) float32 {
			return float32(itemDefendNative415C00(item))
		},
		CanApplyArmorDefend: itemDurabilityCanApplyDefendNative4E1560,
		ApplyArmorDefend:    itemDurabilityApplyDefendNative4E1560,
		CanDamageArmor: func(item *server.Object) bool {
			return item != nil && item.Damage == objectDamageIDs.Armor &&
				canEquipDamageNative4E16D0(item)
		},
		DamageArmor: func(item, source, weapon *server.Object, damage int32, typ object.DamageType) bool {
			// 004E16D0 calls the item's registered damage function. Going
			// straight to DefaultDamage loses ArmorDamage's metal/CRUSH wear.
			return item.CallDamage(source, weapon, int(damage), typ)
		},
		ReportArmorHealth: func(owner, item *server.Object, before, after uint16) {
			reportItemHealthNative4E1650(s, owner, item, before, after)
		},
		CanApplyLateDefend: playerDamageCanApplyLateDefendNative4E1320,
		ApplyLateDefend:    playerDamageApplyLateDefendNative4E1320,
		BlockSourceExcluded: func(source *server.Object) bool {
			return playerDamageBlockSourceExcluded4E17B0(s, source, true)
		},
		BlockSourceOnlyExcluded: func(source *server.Object) bool {
			return playerDamageBlockSourceExcluded4E17B0(s, source, false)
		},
		BlockDirection: func(target *server.Object, attackPos types.Pointf) bool {
			return Nox_server_testTwoPointsAndDirection_4E6E50(
				target.WorldPosition, int16(target.FacingDirection), attackPos,
			)&1 != 0
		},
		BerserkShieldBlock: func(target *server.Object) bool {
			return s.PlayerActionState4FA2B0(target) == 45 && GameExFlags_98085A()&GameExBerserkShieldBlock != 0
		},
		ProjectileReflect: server.SpellProjectileReflect4E0A70,
		ClearOwner:        s.ObjClearOwner,
		SetOwner:          s.ObjSetOwner,
		ChangeOwner:       ReflectSpellMissile_52BE40,
		PointFX: func(id int, pos types.Pointf) {
			s.SendPointFX_522FF0(netmsg.Op(id), pos)
		},
		BlockDamagePercent: func() float64 {
			return s.Balance.Float("ItemDamageFromBlockPercentage")
		},
		CanDamageBlockItem: canEquipDamageNative4E16D0,
		DamageBlockItem:    equipDamageNative4E16D0,
		PlayerSetState:     Nox_xxx_playerSetState_4FA020,
		FireProtection: func(target *server.Object) float64 {
			return fireProtectionCall4DFE40(s, target)
		},
		ElectricArmorScale: func(target *server.Object) float32 {
			return playerDamageElectricArmorScale4E2220(s, target)
		},
		BalanceFloatInd: func(key string, index int) float64 {
			return s.Balance.FloatInd(key, index)
		},
		AdjustHP: func(unit *server.Object, delta int32) {
			unitAdjustHPCall4EE460(unit, delta)
		},
		VampirismFX: func(id int, source, target image.Point, amount uint16) {
			s.SendVampirismFX_523270(netmsg.Op(id), source, target, int(amount))
		},
		PlayerDamageSound: func(target, source *server.Object) {
			Nox_xxx_soundPlayerDamageSound_5328B0(target, source)
		},
		PlayerDamageSoundC: objectDamageIDs.PlayerSound,
		ShieldReduce: func(target *server.Object, damage *int32, typ object.DamageType, source *server.Object) {
			spellShieldReduceDamageNative52F710(s, target, damage, typ, source)
		},
		DamageClear: unitDamageClearCall4EE5E0,
		DefaultDamage: func(target, source, weapon *server.Object, damage int32, typ object.DamageType) bool {
			return server.DefaultDamageWorld4E0B30(
				target, source, weapon, damage, typ, defaultDamageWorldRuntime4E0B30(s),
			)
		},
		Unsupported: func(reason string, target, source, weapon *server.Object, damage int32, typ object.DamageType) {
			if s.Log != nil {
				objectFields := func(obj *server.Object) (uint64, string, uint64, uint64, uint64, uint64) {
					if obj == nil {
						return 0, "", 0, 0, 0, 0
					}
					name := ""
					if ot := s.Types.ByInd(int(obj.TypeInd)); ot != nil {
						name = ot.ID()
					}
					return uint64(obj.TypeInd), name, uint64(obj.ObjClass), uint64(obj.ObjSubClass),
						uint64(obj.ObjFlags), uint64(uintptr(obj.CObj()))
				}
				targetType, targetName, targetClass, targetSubclass, targetFlags, targetPtr := objectFields(target)
				sourceType, sourceName, sourceClass, sourceSubclass, sourceFlags, sourcePtr := objectFields(source)
				weaponType, weaponName, weaponClass, weaponSubclass, weaponFlags, weaponPtr := objectFields(weapon)
				s.Log.Error("PlayerDamage native branch is not ported",
					slog.String("reason", reason),
					slog.Int64("damage", int64(damage)),
					slog.Int64("damage_type", int64(typ)),
					slog.Uint64("target_ptr", targetPtr),
					slog.Uint64("target_type", targetType),
					slog.String("target_name", targetName),
					slog.Uint64("target_class", targetClass),
					slog.Uint64("target_subclass", targetSubclass),
					slog.Uint64("target_flags", targetFlags),
					slog.Uint64("source_ptr", sourcePtr),
					slog.Uint64("source_type", sourceType),
					slog.String("source_name", sourceName),
					slog.Uint64("source_class", sourceClass),
					slog.Uint64("source_subclass", sourceSubclass),
					slog.Uint64("source_flags", sourceFlags),
					slog.Uint64("weapon_ptr", weaponPtr),
					slog.Uint64("weapon_type", weaponType),
					slog.String("weapon_name", weaponName),
					slog.Uint64("weapon_class", weaponClass),
					slog.Uint64("weapon_subclass", weaponSubclass),
					slog.Uint64("weapon_flags", weaponFlags),
				)
			}
		},
	}
}

func playerDamageFallbackCall4E17B0(
	target, source, weapon *server.Object, damage int32, typ object.DamageType, r server.PlayerDamageRuntime4E17B0,
) bool {
	r.Frame = gameFrame
	r.ElectricArmorScale = playerDamageRawElectricArmorScale4E2220
	r.DefaultDamage = func(target, source, weapon *server.Object, damage int32, typ object.DamageType) bool {
		return rawDefaultDamageNative4E0B30(target.CObj(), source.CObj(), weapon.CObj(), damage, int32(typ)) != 0
	}
	wear := server.PlayerDamageWear4E17B0{
		Armor: playerDamageItemsNative4E2180,
		Block: func(target, source, weapon *server.Object, mask uint32, amount float32, typ object.DamageType) {
			if mask == 2 {
				playerBlockWearNative4E22A0(target, source, weapon, mask, amount, typ, true)
			} else {
				playerBlockWearNative4E22A0(target, source, weapon, mask, amount, typ, false)
			}
		},
	}
	return server.PlayerDamageFallback4E17B0(target, source, weapon, damage, typ, r, wear)
}

// 004E1A1D and 004E1ACE use six exclusions with a weapon, four without.
// Resolve native type IDs without retaining any PE32 object pointer.
func playerDamageBlockSourceExcluded4E17B0(s *server.Server, attack *server.Object, hasWeapon bool) bool {
	names := []string{"SmallFist", "MediumFist", "LargeFist", "Meteor", "ToxicCloud", "SmallToxicCloud"}
	if !hasWeapon {
		names = names[:4]
	}
	for _, name := range names {
		if ind := s.Types.IndByID(name); ind != 0 && uint16(ind) == attack.TypeInd {
			return true
		}
	}
	return false
}

func weaponDamageCallNative4E14B0(target, source, weapon *server.Object, damage int32, typ object.DamageType) bool {
	return server.WeaponDamage4E14B0(target, source, weapon, damage, typ, defaultDamageCallNative4E0B30)
}

func armorDamageCallNative4E1500(target, source, weapon *server.Object, damage int32, typ object.DamageType) bool {
	return server.ArmorDamage4E1500(target, source, weapon, damage, typ, defaultDamageCallNative4E0B30)
}
