package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
	"unsafe"
)

func ankhCollideRuntime4EBF40() server.AnkhCollideRuntime4EBF40 {
	return server.AnkhCollideRuntime4EBF40{
		Ticks: PlatformTicks,
		LoadFeedbackTicks: func() uint64 {
			return uint64(legacyWords.collisionFeedbackTicks_753258)
		},
		StoreFeedbackTicks: func(value uint64) {
			legacyWords.collisionFeedbackTicks_753258 = legacyUint64(value)
		},
		LoadResetName: func() string {
			ptr := memmap.PtrOff(0x5D4594, 1568012)
			return alloc.GoString16((*uint16)(ptr))
		},
		LoadResetSerialFirst: func() uint8 {
			ptr := memmap.PtrOff(0x5D4594, 1568016)
			return *(*uint8)(ptr)
		},
		PointFX: func(code uint32, position *types.Pointf) uint32 {
			return uint32(server.NetSendPointFXNative522FF0(byte(code), position, pointFXRuntimeForCall522FF0()))
		},
	}
}

var chakramCollideCall4EAF00 = func(source, target *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	var catcher, caught *server.Object
	srv.S().ChakramInMotionCollide4EAF00(
		source,
		target,
		(*types.Pointf)(collision),
		server.ChakramCollideRuntime4EAF00{
			TraceHitPoint: func() *ntype.Point32 {
				if ProjectileWallTraceReady_833EC0() == 0 {
					return nil
				}
				return memmap.PtrT[ntype.Point32](0x5D4594, ProjectileWallTraceGridOffset_833EB8)
			},
			DamageMap: func(x, y, damage int32, damageType object.DamageType, source *server.Object) {
				srv.DamageWallAt_534BC0(int(x), int(y), int(damage), damageType, source)
			},
			Drop: func(owner, item *server.Object, point *types.Pointf) {
				objectDropDispatchCall4ED790(owner, item, point)
			},
			DelayedDelete: srv.DelayedDelete,
			MoveUpdate:    Nox_xxx_moveUpdateSpecial_517970,
			DetachInventory: func(owner, item *server.Object) {
				DetachInventoryItem_4ED0C0(owner, item)
			},
			InventoryPut: func(owner, item *server.Object, mode uint32) {
				PutInventoryItem_4F3070(owner, item, int(mode))
				catcher, caught = owner, item
			},
			EquipWeapon: func(owner, item *server.Object, first, second uint32) {
				playerEquipWeapon53A420(owner, item, int32(first), second != 0)
			},
			ApplyAttackEffect: func(source, owner *server.Object, attack *server.ChakramAttackData) {
				srv.S().ItemApplyAttackEffect538840(source, owner, unsafe.Pointer(attack))
			},
			PreAttackEffects: func(target, owner, source *server.Object, attack *server.ChakramAttackData) {
				srv.S().PlayerPreAttackEffects538290(target, owner, source, unsafe.Pointer(attack))
			},
			CreateAt: func(item, owner *server.Object, pos types.Pointf) {
				srv.CreateObjectAt(item, owner, pos)
			},
		},
	)
	if caught != nil {
		// Send the secondary selection after the inventory and equip reports.
		srv.S().SelectReturnedWeaponAsSecondary(catcher, caught,
			PlayerClassCanUseItem_57B3D0, PlayerMeetsItemStrength_4F3180,
			func(index byte) bool { return sendSavedSecondaryWeapon(int32(index), caught, 0) != 0 })
	}
}

var chestCollideCall4E9C40 = func(source, target *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().ChestCollide4E9C40(
		source,
		target,
		collision,
		server.ChestCollideRuntime4E9C40{
			Ticks: PlatformTicks,
			LoadFeedbackTicks: func() uint64 {
				return uint64(legacyWords.collisionFeedbackTicks_753258)
			},
			StoreFeedbackTicks: func(value uint64) {
				legacyWords.collisionFeedbackTicks_753258 = legacyUint64(value)
			},
			DelayedDelete: srv.DelayedDelete,
			ChestOpen:     chestOpenCall4EDF00,
			// This effect remains a separately tracked restored dependency.
			DropAllItems: DropAllItems_4EDA40,
		},
	)
}

var doorCollideCall4E8AC0 = func(door, unit *server.Object, collision unsafe.Pointer) {
	srv := GetServer()
	srv.S().DoorCollide4E8AC0(
		door,
		unit,
		collision,
		server.DoorCollideRuntime4E8AC0{
			Ticks: PlatformTicks,
			LoadFeedbackTicks: func() uint64 {
				return uint64(legacyWords.collisionFeedbackTicks_753258)
			},
			StoreFeedbackTicks: func(value uint64) {
				legacyWords.collisionFeedbackTicks_753258 = legacyUint64(value)
			},
			StoreQuestFrame: func(frame uint32) {
				SetQuestExitCountdownStart_4D71E0(int(frame))
			},
			DelayedDelete: srv.DelayedDelete,
		},
	)
}

var exitCollideCall4E9090 = func(exit, unit *server.Object, collision unsafe.Pointer) {
	outer := GetServer()
	srv := outer.S()
	srv.ExitCollide4E9090(
		exit,
		unit,
		collision,
		server.ExitCollideRuntime4E9090{
			WarpEnabled: questWarpEnabled4D75E0,
			SaveBusy: func() int32 {
				return int32(CoopSaveBusy_4DCC90())
			},
			ExitAllowed: func(obj *server.Object) int32 {
				return int32(CanSaveOrUseCoopExit_4DCC10(obj))
			},
			SetMapLoadRequired: func(value int32) {
				SetCoopExitMigrationPending_4DCBF0(int(value))
			},
			SetSaveFileName: SetCoopSaveSlotName_4DB130,
			SaveCoop: func(enabled int32, obj *server.Object, value int32) {
				SetCoopSaveRequest_4DB170(enabled != 0, unsafe.Pointer(obj), int(value))
			},
			QuestMapFile: func() unsafe.Pointer {
				return questMapFileCall4D0F60()
			},
			DisableAbility: func(obj *server.Object, ability server.Ability) {
				DisableActiveAbility_4FC300(obj, int32(ability))
			},
			CurrentQuestStage: func() uint32 {
				return uint32(questStageNative4E3CC0())
			},
			NextStageThreshold: func(stage uint32) uint32 {
				return uint32(Nox_server_questNextStageThreshold_4D74F0(int32(stage)))
			},
			SendQuestStage: func(index uint8, stage uint32) {
				sendQuestStage4D7450(int32(index), uint16(stage))
			},
			SetPlayerState: func(obj *server.Object, state server.PlayerState) {
				Nox_xxx_playerSetState_4FA020(obj, state)
			},
			EnterObserverMode: func(player *server.Player, showJumpPrompt, forceEntry int32) {
				EnterObserverMode_4E6860(player, int(showJumpPrompt), int(forceEntry))
			},
			StoreWarpFrame: func(frame uint32) {
				*legacyQuestStateWord(1556108) = frame
			},
			StoreNextMap: storeQuestNextMap4E9090,
			SetCurrentQuestStage: func(stage uint32) {
				setQuestStageNative4E3CD0(int32(stage))
			},
			SetQuestWarping: func(value int32) {
				*legacyQuestStateWord(questRestoreQueuedOffset_750430) = uint32(value)
			},
			MapLoad:   outer.SwitchMap,
			Countdown: questExitCountdownRuntime4E8E60(),
			DelayedDelete: func(obj *server.Object) {
				outer.DelayedDelete(obj)
			},
		},
	)
}

func flagPickupCTFRuntime4EA490(srv Server) server.FlagPickupCTFRuntime4EA490 {
	s := srv.S()
	return server.FlagPickupCTFRuntime4EA490{
		GameData: func(key uint32) uint16 {
			return uint16(GameModeScoreLimit_40A020(uint16(key)))
		},
		MoveHome: func(obj *server.Object, update *server.FlagUpdateData4EA490) {
			Nox_xxx_unitMove_4E7010(obj, update.Home)
		},
		InformReturn: func(netCode uint32) {
			broadcastInformSingleValue_4DA180(s, server.InformFlagRetrieved, netCode)
		},
		InformFlag: func(code, netCode, flagIndex uint32) {
			broadcastInformTwoValues_4DA180(s, code, netCode, flagIndex)
		},
		FlagStatus: UpdateTeamFlagStatus_4E82C0,
		ObserverMode: func() uint32 {
			return uint32(InternetGameFlag_85B7B0())
		},
		ObserverUpdate: flagPickupObserverUpdate425CA0,
		DetachInventory: func(owner, item *server.Object) {
			// The typed wrapper contains the remaining 004ED0C0 ABI32 body.
			DetachInventoryItem_4ED0C0(owner, item)
		},
		CreateAt: func(obj, owner *server.Object, pos types.Pointf) {
			if owner == nil {
				srv.CreateObjectAt(obj, nil, pos)
				return
			}
			srv.CreateObjectAt(obj, owner, pos)
		},
		SetGameFlags: func(flags uint32) {
			noxflags.SetGame(noxflags.GameFlag(flags))
		},
		FlagWinner: func(winningTeam *server.Team, roundEndCause uint32) {
			s.SendFlagWinner_4D8C80(winningTeam, uint8(roundEndCause))
		},
		TeamEligible: func(team *server.Team) int32 {
			return countActiveTeamPlayers_418BC0(s, team)
		},
		ForceDrop: func(owner, item *server.Object) {
			objectForceDropCall4ED930(owner, item)
		},
		FinalizeDelete: srv.ObjectDeleteLast,
		InventoryPut: func(owner, item *server.Object, mode int32) {
			// The public wrapper is pointer-typed; its C implementation remains
			// listed in the ABI inventory until inventory restoration lands.
			PutInventoryItem_4F3070(owner, item, int(mode))
		},
		ReportObject: func(recipient uint32, obj *server.Object) {
			reportEquipmentAppearance_4D82F0(int32(recipient), obj)
		},
		BuffPurge: flagPickupBuffPurgeRuntime4EA7A0(s),
	}
}

func homeBaseCollideRuntime4EBB80() server.HomeBaseCollideRuntime4EBB80 {
	return server.HomeBaseCollideRuntime4EBB80{
		ObserverMode: func() uint32 {
			return uint32(InternetGameFlag_85B7B0())
		},
		ObserverUpdate: flagPickupObserverUpdate425CA0,
		MoveTo:         Nox_xxx_unitMove_4E7010,
		PointFX: func(code uint32, pos types.Pointf) uint32 {
			return uint32(server.NetSendPointFXNative522FF0(byte(code), &pos, pointFXRuntimeForCall522FF0()))
		},
	}
}

func questExitCountdownRuntime4E8E60() server.QuestExitCountdownRuntime4E8E60 {
	return server.QuestExitCountdownRuntime4E8E60{
		MatchTimerEnabled:         matchTimerEnabledNative_40A220,
		MatchTimerRemainingMillis: matchTimerRemainingMillisNative_40A230,
		SetMatchTimerEnabled:      setMatchTimerEnabledNative_40A1F0,
		CountdownOverrideActive: func() int32 {
			if GetServer().MatchCountdownOverrideActive_40A300() {
				return 1
			}
			return 0
		},
		StartCountdownOverride: func(seconds int32, id string) {
			GetServer().StartMatchCountdownOverride_40A2A0(int(seconds), strman.ID(id))
		},
	}
}

func soulGateCollideRuntime4EBE40() server.SoulGateCollideRuntime4EBE40 {
	return server.SoulGateCollideRuntime4EBE40{
		SetQuestMode: func(value int32) {
			SetQuestWarpEnabled_4D7520(int(value))
		},
		SetQuestTimer: func(frame uint32) {
			SetQuestExitCountdownStart_4D71E0(int(frame))
		},
		PointFX: func(code uint32, position *types.Pointf) uint32 {
			return uint32(server.NetSendPointFXNative522FF0(byte(code), position, pointFXRuntimeForCall522FF0()))
		},
	}
}

func spellGrantToPlayerLegacy4FB550(
	unit *server.Object,
	spellID, notify, shop, override int32,
) int32 {
	return GetServer().SpellGrantToPlayer4FB550(unit, spellID, notify, shop, override)
}

func GrantPlayerSpell_4FB550(unit *server.Object, spellID spell.ID, notify, shopAward, levelOverride int) int {
	return int(spellGrantToPlayerLegacy4FB550(unit, int32(spellID), int32(notify), int32(shopAward), int32(levelOverride)))
}

func wallReflectCollideRuntime4E9D80(srv Server) server.WallReflectCollideRuntime4E9D80 {
	return server.WallReflectCollideRuntime4E9D80{
		YellowStarCollide: objectCollideIDs.YellowStarShot,
		DamageMap: func(x, y, damage int32, damageType object.DamageType, source *server.Object) {
			srv.DamageWallAt_534BC0(int(x), int(y), int(damage), damageType, source)
		},
		DelayedDelete: srv.DelayedDelete,
	}
}
