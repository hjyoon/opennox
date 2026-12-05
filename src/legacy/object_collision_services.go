package legacy

import (
	"encoding/binary"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
	"strings"
	"unsafe"
)

var ankhCollideCall4EBF40 = func(source, target *server.Object, collision unsafe.Pointer) {
	GetServer().S().AnkhCollide4EBF40(
		source,
		target,
		(*types.Pointf)(collision),
		ankhCollideRuntime4EBF40(),
	)
}

var arrowCollideCall4EB490 = func(source, target *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().ArrowCollide4EB490(
		source,
		target,
		(*types.Pointf)(collision),
		server.ArrowCollideRuntime4EB490{
			TraceHitPoint: func() *ntype.Point32 {
				if ProjectileWallTraceReady_833EC0() == 0 {
					return nil
				}
				return memmap.PtrT[ntype.Point32](0x5D4594, ProjectileWallTraceGridOffset_833EB8)
			},
			DamageMap: func(x, y, damage int32, damageType object.DamageType, source *server.Object) {
				srv.DamageWallAt_534BC0(int(x), int(y), int(damage), damageType, source)
			},
			DelayedDelete: srv.DelayedDelete,
			ApplyAttackEffect: func(source, owner *server.Object, attack *server.ArrowAttackData) {
				srv.S().ItemApplyAttackEffect538840(source, owner, unsafe.Pointer(attack))
			},
			PreAttackEffects: func(target, owner, source *server.Object, attack *server.ArrowAttackData) {
				srv.S().PlayerPreAttackEffects538290(target, owner, source, unsafe.Pointer(attack))
			},
		},
	)
}

var audioEventCollideCall4EAAD0 = func(source, target *server.Object, collision unsafe.Pointer) {
	GetServer().S().AudioEventCollide4EAAD0(source, target, (*types.Pointf)(collision))
}

var awardSpellCollideCall4EAD20 = func(source, target *server.Object, collision unsafe.Pointer) int32 {
	return GetServer().S().AwardSpellCollide4EAD20(
		source,
		target,
		(*types.Pointf)(collision),
		server.AwardSpellCollideRuntime4EAD20{
			GrantSpell: func(unit *server.Object, spellID uint32, notify, shopAward, levelOverride int32) int32 {
				return int32(GrantPlayerSpell_4FB550(
					unit,
					spell.ID(spellID),
					int(notify),
					int(shopAward),
					int(levelOverride),
				))
			},
		},
	)
}

var ballCollideCall4EBA00 = func(ball, target *server.Object, collision unsafe.Pointer) {
	s := GetServer().S()
	s.BallCollide4EBA00(
		ball,
		target,
		(*types.Pointf)(collision),
		ballCollideRuntime4EBA00(s),
	)
}

var barrelCollideCall4EAAA0 = func(source, target *server.Object, collision unsafe.Pointer) {
	GetServer().S().BarrelCollide4EAAA0(source, target, (*types.Pointf)(collision))
}

var bearTrapCollideCall4EB890 = func(source, target *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().BearTrapCollide4EB890(
		source,
		target,
		(*types.Pointf)(collision),
		server.BearTrapCollideRuntime4EB890{
			CreateAt: func(item, owner *server.Object, pos types.Pointf) {
				srv.CreateObjectAt(item, owner, pos)
			},
			DelayedDelete: srv.DelayedDelete,
			ApplyEnchant: func(obj *server.Object, enchant server.EnchantID, duration, power uint32) {
				Nox_xxx_buffApplyTo_4FF380(obj, enchant, int(uint16(duration)), int(uint8(power)))
			},
		},
	)
}

var bombCollideCall4E96F0 = func(bomb, other *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().BombCollide4E96F0(
		bomb,
		other,
		collision,
		server.BombCollideRuntime4E96F0{
			ScriptCallback: srv.NoxScriptC().ScriptCallback,
			DamageClear: func(obj *server.Object, damage int32) {
				ApplyDirectDamage_4EE5E0(obj, int(damage))
			},
		},
	)
}

var boomCollideCall4E9770 = func(source, target *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().BoomCollide4E9770(
		source,
		target,
		(*types.Pointf)(collision),
		server.BoomCollideRuntime4E9770{
			CheckDirection: func(first types.Pointf, direction int16, second types.Pointf) int32 {
				return twoPointsAndDirection4E6E50(first, int32(direction), second)
			},
			ChangeOwner: ReflectSpellMissile_52BE40,
			Scorch: func(pos types.Pointf, kind int32) {
				Nox_xxx_sMakeScorch_537AF0(pos, int(kind))
			},
			TraceHitPoint: func() *ntype.Point32 {
				if ProjectileWallTraceReady_833EC0() == 0 {
					return nil
				}
				return memmap.PtrT[ntype.Point32](0x5D4594, ProjectileWallTraceGridOffset_833EB8)
			},
			DamageMap: func(x, y, damage int32, damageType object.DamageType, source *server.Object) {
				srv.DamageWallAt_534BC0(int(x), int(y), int(damage), damageType, source)
			},
			MapDamageUnits: func(
				pos types.Pointf,
				radius, inner float32,
				damage int32,
				damageType object.DamageType,
				source, excluded *server.Object,
			) {
				srv.Nox_xxx_mapDamageUnitsAround(
					pos, radius, inner, int(damage), damageType, source, excluded, GetDoDamageWalls(),
				)
			},
			MapPushUnits: func(
				pos *types.Pointf,
				first, second, force float32,
				source *server.Object,
				arg6, arg7 int32,
			) {
				Nox_xxx_mapPushUnitsAroundPtr52E040(pos, first, second, force, source, int(arg6), int(arg7))
			},
			DelayedDelete:   srv.DelayedDelete,
			InversionEffect: InversionEffectPointer4E03D0(),
		},
	)
}

func crownCollideRuntime4EBB50(s *server.Server) server.CrownCollideRuntime4EBB50 {
	return server.CrownCollideRuntime4EBB50{
		Pickup: func(who, crown *server.Object, flag1, flag2 int32) uint32 {
			return crownPickupCall4F3400(s, who, crown, flag1, flag2)
		},
	}
}

var crownCollideCall4EBB50 = func(crown, target *server.Object, collision unsafe.Pointer) uintptr {
	s := GetServer().S()
	return s.CrownCollide4EBB50(
		crown,
		target,
		(*types.Pointf)(collision),
		crownCollideRuntime4EBB50(s),
	)
}

var damageCollideCall4E9430 = func(source, target *server.Object, collision unsafe.Pointer) {
	GetServer().S().DamageCollide4E9430(source, target, collision)
}

var deathBallCollideCall4E9E90 = func(source, target *server.Object, collision unsafe.Pointer) {
	Nox_xxx_collideDeathBall_4E9E90(source, target, (*types.Pointf)(collision))
}

var deathBallFragmentCollideCall4E9FE0 = func(source, target *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().DeathBallFragmentCollide4E9FE0(
		source,
		target,
		(*types.Pointf)(collision),
		server.DeathBallFragmentCollideRuntime4E9FE0{
			DamageMap: func(x, y, damage int32, damageType object.DamageType, source *server.Object) {
				srv.DamageWallAt_534BC0(int(x), int(y), int(damage), damageType, source)
			},
			DelayedDelete: srv.DelayedDelete,
		},
	)
}

var dieCollideCall4E99B0 = func(source, target *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().DieCollide4E99B0(
		source,
		target,
		collision,
		server.DieCollideRuntime4E99B0{DelayedDelete: srv.DelayedDelete},
	)
}

func storeQuestNextMap4E9090(name string) {
	dst := unsafe.Slice(memmap.PtrUint8(0x5D4594, questTransitionMapFilenameOffset_7531F8), len(name)+1)
	copy(dst, name)
	dst[len(name)] = 0
}

var fistCollideCall4EADF0 = func(source, target *server.Object, collision unsafe.Pointer) {
	GetServer().S().FistCollide4EADF0(source, target, (*types.Pointf)(collision))
}

func flagPickupInformTwo4DA180(s *server.Server, code, first, second uint32) {
	var packet [10]byte
	packet[0] = byte(netmsg.MSG_INFORM)
	packet[1] = byte(code)
	binary.LittleEndian.PutUint32(packet[2:], first)
	binary.LittleEndian.PutUint32(packet[6:], second)
	flagPickupBroadcastInform4DA180(s, packet[:])
}

func flagPickupFlagBallWinner4D8C40(s *server.Server, team *server.Team) {
	var packet [8]byte
	packet[0] = byte(netmsg.MSG_REPORT_FLAG_BALL_WINNER)
	binary.LittleEndian.PutUint16(packet[1:], uint16(uint8(team.ID())))
	packet[3] = 0
	binary.LittleEndian.PutUint32(packet[4:], s.Frame())
	s.QueueSequencedImportantPacket_4E5390(server.ImportantBroadcastRecipient, packet[:], nil, 1)
}

func flagPickupFlagWinner4D8C80(s *server.Server, team *server.Team, kind uint32) {
	var packet [8]byte
	packet[0] = byte(netmsg.MSG_REPORT_FLAG_WINNER)
	teamID := ^uint16(0)
	if team != nil {
		teamID = uint16(uint8(team.ID()))
	}
	binary.LittleEndian.PutUint16(packet[1:], teamID)
	packet[3] = byte(kind)
	binary.LittleEndian.PutUint32(packet[4:], s.Frame())
	s.QueueSequencedImportantPacket_4E5390(server.ImportantBroadcastRecipient, packet[:], nil, 1)
}

func flagBallGoalRuntime4EA800(srv Server) server.FlagBallGoalRuntime4EA800 {
	s := srv.S()
	return server.FlagBallGoalRuntime4EA800{
		GameData: func(key uint32) uint16 {
			return uint16(GameModeScoreLimit_40A020(uint16(key)))
		},
		ObserverMode: func() uint32 {
			return uint32(InternetGameFlag_85B7B0())
		},
		ObserverUpdate: flagPickupObserverUpdate425CA0,
		InformScore: func(code, netCode, teamID uint32) {
			flagPickupInformTwo4DA180(s, code, netCode, teamID)
		},
		SetGameFlags: func(flags uint32) {
			noxflags.SetGame(noxflags.GameFlag(flags))
		},
		FlagBallWinner: func(team *server.Team) {
			flagPickupFlagBallWinner4D8C40(s, team)
		},
		ChangeObjectTeam: Nox_xxx_netChangeTeamMb_419570,
		Ticks:            PlatformTicks,
		MoveTo:           Nox_xxx_unitMove_4E7010,
		BallStatus:       UpdateGameBallStatus_4E8290,
	}
}

var flagCollideCall4EA400 = func(source, target *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	s := srv.S()
	ctfRuntime := flagPickupCTFRuntime4EA490(srv)
	ballRuntime := flagBallGoalRuntime4EA800(srv)
	s.FlagCollide4EA400(
		source,
		target,
		(*types.Pointf)(collision),
		server.FlagCollideRuntime4EA400{
			PickupCTF: func(source, target *server.Object, collision *types.Pointf) {
				s.FlagPickupCTF4EA490(source, target, collision, ctfRuntime)
			},
			HandleFlagBallGoalCollision: func(source, target *server.Object, collision *types.Pointf) {
				s.HandleFlagBallGoalCollision_4EA800(source, target, collision, ballRuntime)
			},
		},
	)
}

var glyphCollideCall4E9A00 = func(source, target *server.Object, collision unsafe.Pointer) {
	CollideGlyph_4E9A00(source, target, collision)
}

var homeBaseCollideCall4EBB80 = func(homeBase, other *server.Object, collision unsafe.Pointer) uint32 {
	return GetServer().S().HomeBaseCollide4EBB80(
		homeBase,
		other,
		(*types.Pointf)(collision),
		homeBaseCollideRuntime4EBB80(),
	)
}

var manaDrainCollideCall4E9490 = func(source, target *server.Object, collision unsafe.Pointer) {
	GetServer().S().ManaDrainCollide4E9490(
		source,
		target,
		collision,
		func(token uint32, delta int16) {
			addPlayerProtectedStat(token, uint32(delta))
		},
	)
}

var mimicCollideCall4E83D0 = func(mimic, other *server.Object, collision unsafe.Pointer) unsafe.Pointer {
	srv := GetServer()
	return srv.S().MimicCollide4E83D0(
		mimic,
		other,
		collision,
		srv.NoxScriptC().ScriptCallback,
	)
}

var monsterArrowCollideCall4EB800 = func(source, target *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().MonsterArrowCollide4EB800(
		source,
		target,
		(*types.Pointf)(collision),
		server.MonsterArrowCollideRuntime4EB800{
			TraceHitPoint: func() *ntype.Point32 {
				if ProjectileWallTraceReady_833EC0() == 0 {
					return nil
				}
				return memmap.PtrT[ntype.Point32](0x5D4594, ProjectileWallTraceGridOffset_833EB8)
			},
			DamageMap: func(x, y, damage int32, damageType object.DamageType, source *server.Object) {
				srv.DamageWallAt_534BC0(int(x), int(y), int(damage), damageType, source)
			},
			DelayedDelete: srv.DelayedDelete,
		},
	)
}

var monsterCollideCall4E83B0 = func(monster, other *server.Object, collision unsafe.Pointer) unsafe.Pointer {
	_ = collision // Present in the registered collide ABI; 004E83B0 does not read it.
	return server.MonsterCollideScript4E83B0(
		monster,
		other,
		GetServer().NoxScriptC().ScriptCallback,
	)
}

var monsterGeneratorCollideCall4EBE10 = func(source, target *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().MonsterGeneratorCollide4EBE10(
		source,
		target,
		(*types.Pointf)(collision),
		srv.NoxScriptC().ScriptCallback,
	)
}

var ownCollideCall4EA2C0 = func(source, target *server.Object, _ unsafe.Pointer) {
	GetServer().S().OwnCollide4EA2C0(source, target)
}

var pentagramCollideCall4EAB20 = func(source, target *server.Object, collision unsafe.Pointer) {
	GetServer().S().PentagramCollide4EAB20(source, target, (*types.Pointf)(collision))
}

var pickupCollideCall4E8DF0 = func(item, unit *server.Object, collision unsafe.Pointer) uintptr {
	return GetServer().S().PickupCollide4E8DF0(
		item,
		unit,
		collision,
		server.PickupCollideRuntime4E8DF0{
			PlaceInventory: PlaceInventoryItem_4F36F0,
		},
	)
}

var pixieCollideCall4EA080 = func(source, target *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().PixieCollide4EA080(
		source,
		target,
		(*types.Pointf)(collision),
		server.PixieCollideRuntime4EA080{
			CheckDirection: func(first types.Pointf, direction int16, second types.Pointf) int32 {
				return twoPointsAndDirection4E6E50(first, int32(direction), second)
			},
			ChangeOwner: ReflectSpellMissile_52BE40,
			DamageMap: func(x, y, damage int32, damageType object.DamageType, source *server.Object) {
				srv.DamageWallAt_534BC0(int(x), int(y), int(damage), damageType, source)
			},
			DelayedDelete:   srv.DelayedDelete,
			InversionEffect: InversionEffectPointer4E03D0(),
		},
	)
}

var playerCollideCall4E8460 = func(player, other *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().PlayerCollide4E8460(
		player,
		other,
		collision,
		server.PlayerCollideRuntime4E8460{
			SetState: func(obj *server.Object, state server.PlayerState) {
				Nox_xxx_playerSetState_4FA020(obj, state)
			},
			DisableAbility: func(obj *server.Object, ability server.Ability) {
				DisableActiveAbility_4FC300(obj, int32(ability))
			},
			ApplyEnchant: func(obj *server.Object, enchant server.EnchantID, duration, power uint32) {
				Nox_xxx_buffApplyTo_4FF380(obj, enchant, int(duration), int(uint8(power)))
			},
			DamageMap: func(x, y, damage int32, damageType object.DamageType, source *server.Object) {
				srv.DamageWallAt_534BC0(int(x), int(y), int(damage), damageType, source)
			},
			DamageClear: func(obj *server.Object, damage int32) {
				ApplyDirectDamage_4EE5E0(obj, int(damage))
			},
			Move: Nox_xxx_unitMove_4E7010,
			DisableEnchant: func(obj *server.Object, enchant server.EnchantID) {
				Nox_xxx_spellBuffOff_4FF5B0(obj, enchant)
			},
		},
	)
}

var poisonGasTrapCollideCall4EB910 = func(source, target *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().PoisonGasTrapCollide4EB910(
		source,
		target,
		(*types.Pointf)(collision),
		server.PoisonGasTrapCollideRuntime4EB910{
			CreateAt: func(item, owner *server.Object, pos types.Pointf) {
				srv.CreateObjectAt(item, owner, pos)
			},
			DelayedDelete: srv.DelayedDelete,
		},
	)
}

var projectileCollideCall4E87B0 = func(projectile, other *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().ProjectileCollide4E87B0(
		projectile,
		other,
		collision,
		server.ProjectileCollideRuntime4E87B0{
			TraceHitPoint: func() *ntype.Point32 {
				if ProjectileWallTraceReady_833EC0() == 0 {
					return nil
				}
				return memmap.PtrT[ntype.Point32](0x5D4594, ProjectileWallTraceGridOffset_833EB8)
			},
			DamageMap: func(x, y, damage int32, damageType object.DamageType, source *server.Object) {
				srv.DamageWallAt_534BC0(int(x), int(y), int(damage), damageType, source)
			},
			DelayedDelete: srv.DelayedDelete,
		},
	)
}

var projectileSparkCollideCall4E8880 = func(projectile, other *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().ProjectileSparkCollide4E8880(
		projectile,
		other,
		collision,
		server.ProjectileSparkCollideRuntime4E8880{
			DamageMap: func(x, y, damage int32, damageType object.DamageType, source *server.Object) {
				srv.DamageWallAt_534BC0(int(x), int(y), int(damage), damageType, source)
			},
			DelayedDelete: srv.DelayedDelete,
		},
	)
}

var signCollideCall4EAB40 = func(source, target *server.Object, collision unsafe.Pointer) {
	GetServer().S().SignCollide4EAB40(source, target, (*types.Pointf)(collision))
}

var soulGateCollideCall4EBE40 = func(source, target *server.Object, collision unsafe.Pointer) {
	GetServer().S().SoulGateCollide4EBE40(
		source,
		target,
		(*types.Pointf)(collision),
		soulGateCollideRuntime4EBE40(),
	)
}

var sparkCollideCall4EA300 = func(source, target *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().SparkCollide4EA300(
		source,
		target,
		(*types.Pointf)(collision),
		server.SparkCollideRuntime4EA300{
			WallReflect: wallReflectCollideRuntime4E9D80(srv),
		},
	)
}

var sparkExplosionCollideCall4E9AC0 = func(source, target *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().SparkExplosionCollide4E9AC0(
		source,
		target,
		(*types.Pointf)(collision),
		server.SparkExplosionCollideRuntime4E9AC0{
			CheckDirection: func(first types.Pointf, direction int16, second types.Pointf) int32 {
				return twoPointsAndDirection4E6E50(first, int32(direction), second)
			},
			MapPushUnits: func(
				pos *types.Pointf,
				first, second, force float32,
				source *server.Object,
				arg6, arg7 int32,
			) {
				Nox_xxx_mapPushUnitsAroundPtr52E040(pos, first, second, force, source, int(arg6), int(arg7))
			},
			MapDamageUnits: func(
				pos types.Pointf,
				radius, inner float32,
				damage int32,
				damageType object.DamageType,
				source, excluded *server.Object,
			) {
				srv.Nox_xxx_mapDamageUnitsAround(
					pos,
					radius,
					inner,
					int(damage),
					damageType,
					source,
					excluded,
					GetDoDamageWalls(),
				)
			},
			Scorch: func(pos types.Pointf, kind int32) {
				Nox_xxx_sMakeScorch_537AF0(pos, int(kind))
			},
			DelayedDelete: srv.DelayedDelete,
		},
	)
}

var harpoonCollideCall4EB6A0 = func(source, target *server.Object, collision unsafe.Pointer) {
	Nox_xxx_collideHarpoon_4EB6A0(source, target, (*types.Pointf)(collision))
}

var spellProjectileCollideCall4E9500 = func(projectile, other *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().SpellProjectileCollide4E9500(
		projectile,
		other,
		(*types.Pointf)(collision),
		server.SpellProjectileCollideRuntime4E9500{
			CheckDirection: func(first types.Pointf, direction int16, second types.Pointf) int32 {
				return twoPointsAndDirection4E6E50(first, int32(direction), second)
			},
			ChangeOwner:    ReflectSpellMissile_52BE40,
			SetPlayerState: Nox_xxx_playerSetState_4FA020,
			SpellAccept: func(
				spellID spell.ID,
				source, owner, projectile *server.Object,
				arg *server.SpellAcceptArg,
				level int,
			) bool {
				return srv.Nox_xxx_spellAccept4FD400(spellID, source, owner, projectile, arg, level)
			},
			DelayedDelete:   srv.DelayedDelete,
			InversionEffect: InversionEffectPointer4E03D0(),
		},
	)
}

var teleportCollideCall4EACA0 = func(source, target *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().TeleportCollide4EACA0(
		source,
		target,
		(*types.Pointf)(collision),
		server.TeleportCollideRuntime4EACA0{
			Teleport: func(obj *server.Object, destination *types.Pointf) {
				teleportToMBObject4E7190(obj, func(got *server.Object) {
					Nox_xxx_unitMove_4E7010(got, *destination)
				})
			},
		},
	)
}

var teleportWakeCollideCall4EAE30 = func(source, target *server.Object, collision unsafe.Pointer) {
	GetServer().S().TeleportWakeCollide4EAE30(
		source,
		target,
		(*types.Pointf)(collision),
		server.TeleportWakeCollideRuntime4EAE30{
			Teleport: func(obj *server.Object, destination *types.Pointf) {
				teleportToMBObject4E7190(obj, func(got *server.Object) {
					Nox_xxx_unitMove_4E7010(got, *destination)
				})
			},
		},
	)
}

var trapDoorCollideCall4EAB60 = func(source, target *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().TrapDoorCollide4EAB60(
		source,
		target,
		(*types.Pointf)(collision),
		server.TrapDoorCollideRuntime4EAB60{
			ScriptCallback: srv.NoxScriptC().ScriptCallback,
		},
	)
}

func triggerCollideCompatibilityAllowed54FCD0(mapName, callbackName, candidateID string) bool {
	mapName = strings.TrimSpace(strings.ToLower(mapName))
	if i := strings.LastIndexAny(mapName, `/\\`); i >= 0 {
		mapName = mapName[i+1:]
	}
	mapName = strings.TrimSuffix(mapName, ".map")
	if mapName != "con02a" || !strings.EqualFold(callbackName, "NecroInPosition") {
		return true
	}

	// Con02A places the NecroInPosition trigger on the route used by several
	// other actors before and during the setpiece. The callback advances the
	// scene unconditionally, so a small native-width routing/timing difference
	// can let Tanya2 or Julie2 consume it before the Necromancer arrives.
	// This arrival callback belongs exclusively to the Necromancer; the four
	// actor-count triggers used by the later spider summon are separate objects.
	if i := strings.LastIndexByte(candidateID, ':'); i >= 0 {
		candidateID = candidateID[i+1:]
	}
	return strings.EqualFold(candidateID, "Necromancer")
}

func triggerActivateCallbackName54FCD0(srv *server.Server, trigger *server.Object) string {
	if srv == nil || trigger == nil || trigger.UpdateData == nil {
		return ""
	}
	index := int(trigger.UpdateDataTrigger().ScriptActivate.Func)
	funcs := srv.NoxScriptVM.Funcs()
	if index < 0 || index >= len(funcs) {
		return ""
	}
	return funcs[index].Name()
}

var triggerCollideCall54FCD0 = func(trigger, candidate *server.Object, _ unsafe.Pointer) {
	srv := GetServer()
	if candidate != nil && !triggerCollideCompatibilityAllowed54FCD0(
		CurrentMapName_409B40(),
		triggerActivateCallbackName54FCD0(srv.S(), trigger),
		candidate.ID(),
	) {
		return
	}
	srv.S().TriggerCollide54FCD0(trigger, candidate, server.TriggerCollideRuntime54FCD0{
		Mass: func(obj *server.Object) float64 { return float64(obj.Mass) },
		ScriptAllowed: func(block *server.ScriptCallback, caller, trigger *server.Object, event server.ScriptEventType) bool {
			result := srv.NoxScriptC().ScriptCallback(block, caller, trigger, event)
			return result != nil && *(*uint32)(unsafe.Pointer(result)) != 0
		},
	})
}

var undeadKillerCollideCall4EBD40 = func(source, target *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().UndeadKillerCollide4EBD40(
		source,
		target,
		(*types.Pointf)(collision),
		server.UndeadKillerCollideRuntime4EBD40{DelayedDelete: srv.DelayedDelete},
	)
}

var wallReflectCollideCall4E9D80 = func(source, target *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().WallReflectCollide4E9D80(
		source,
		target,
		(*types.Pointf)(collision),
		wallReflectCollideRuntime4E9D80(srv),
	)
}

var yellowStarShotCollideCall4E9E50 = func(source, target *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().YellowStarShotCollide4E9E50(
		source,
		target,
		(*types.Pointf)(collision),
		wallReflectCollideRuntime4E9D80(srv),
	)
}

var wallReflectSparkCollideCall4EA200 = func(source, target *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().WallReflectSparkCollide4EA200(
		source,
		target,
		(*types.Pointf)(collision),
		server.WallReflectSparkCollideRuntime4EA200{
			DamageMap: func(x, y, damage int32, damageType object.DamageType, source *server.Object) {
				srv.DamageWallAt_534BC0(int(x), int(y), int(damage), damageType, source)
			},
			DelayedDelete: srv.DelayedDelete,
		},
	)
}

var webbingCollideCall4EA380 = func(source, target *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().WebbingCollide4EA380(
		source,
		target,
		(*types.Pointf)(collision),
		server.WebbingCollideRuntime4EA380{
			DelayedDelete: srv.DelayedDelete,
			ApplyEnchant: func(obj *server.Object, enchant server.EnchantID, duration, power uint32) {
				Nox_xxx_buffApplyTo_4FF380(obj, enchant, int(uint16(duration)), int(uint8(power)))
			},
		},
	)
}
