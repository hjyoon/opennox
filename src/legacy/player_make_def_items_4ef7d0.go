package legacy

import (
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var questDefaultItemFlags_748314 int32

func playerMakeDefItemsRuntime4EF7D0(outer Server) server.PlayerMakeDefItemsRuntime4EF7D0 {
	s := outer.S()
	return server.PlayerMakeDefItemsRuntime4EF7D0{
		RemovePoison:     Nox_xxx_removePoison_4EE9D0,
		SetHealthMaximum: Nox_xxx_unitHPsetOnMax_4EE6F0,
		RefreshMana: func(unit *server.Object) {
			_ = Nox_xxx_playerManaRefresh_4EECF0(unit)
		},
		CancelAbilities: CancelUnitAbilities_4FC180,
		SetPlayerState: func(unit *server.Object, state server.PlayerState) {
			_ = Nox_xxx_playerSetState_4FA020(unit, state)
		},
		ClearBuffs:         unitBuffClearLegacy4FF580,
		ResetPlayerRuntime: ClearPlayerWaypoints_4F7950,
		ReportTotalHealth: func(playerInd uint8, unit *server.Object) {
			_ = netReportTotalHealthNative4D85C0(s, playerInd, unit)
		},
		ReportTotalMana: func(playerInd uint8, unit *server.Object) {
			NetReportTotalManaNative4D88C0(s, playerInd, unit)
		},
		SendRespawn: func(unit *server.Object, keepItems uint8) uint8 {
			return uint8(s.NetSendPlayerRespawn4EFC30(unit, keepItems))
		},
		DelayedDelete: outer.DelayedDelete,
		RespawnItem: func(unit *server.Object, typeID string, attrs *server.ModifierInitData, pickupReport, equipReport int32) *server.Object {
			if attrs == nil {
				return playerRespawnItemCall4EF750(unit, typeID, nil, pickupReport, equipReport)
			}
			nativeAttrs, free := alloc.New(server.ModifierInitData{})
			defer free()
			*nativeAttrs = *attrs
			return playerRespawnItemCall4EF750(unit, typeID, nativeAttrs, pickupReport, equipReport)
		},
		QuestDefaultsReady: QuestDefaultItemFlags_4CFE00,
	}
}

func playerMakeDefItemsCall4EF7D0(unit *server.Object, restoreStats, keepItems int32) uint8 {
	return GetServer().S().PlayerMakeDefItems4EF7D0(
		unit,
		restoreStats,
		keepItems,
		playerMakeDefItemsRuntime4EF7D0(GetServer()),
	)
}

type PlayerDefaultItemActions4EF7D0 struct {
	CancelAbilities func(*server.Object)
	SetPlayerState  func(*server.Object, server.PlayerState)
	PlaceInventory  func(*server.Object, *server.Object, int32, int32) bool
}

func MakePlayerDefaultItemsInWorld_4EF7D0(outer Server, unit *server.Object, restoreStats, keepItems int32, actions PlayerDefaultItemActions4EF7D0) uint8 {
	world := outer.S()
	rt := playerMakeDefItemsRuntime4EF7D0(outer)
	rt.RemovePoison = world.RemovePoison4EE9D0
	rt.SetHealthMaximum = func(unit *server.Object) {
		world.UnitHPSetOnMax4EE6F0(unit, unitHPSetOnMaxRuntime4EE6F0())
	}
	rt.RefreshMana = func(unit *server.Object) {
		playerManaRefreshInWorld4EECF0(world, unit)
	}
	rt.CancelAbilities = actions.CancelAbilities
	rt.SetPlayerState = actions.SetPlayerState
	rt.ResetPlayerRuntime = func(unit *server.Object) {
		if unit != nil && unit.UpdateData != nil {
			clearPlayerWaypoints_4F7950((*server.PlayerUpdateData)(unit.UpdateData), outer.DelayedDelete)
		}
	}
	itemRuntime := playerRespawnItemRuntime4EF750()
	itemRuntime.PlaceInventory = actions.PlaceInventory
	rt.RespawnItem = func(unit *server.Object, typeID string, attrs *server.ModifierInitData, pickupReport, equipReport int32) *server.Object {
		return world.PlayerRespawnItem4EF750(unit, typeID, attrs, pickupReport, equipReport, itemRuntime)
	}
	rt.QuestDefaultsReady = func() int32 {
		return QuestDefaultItemFlagsInWorld_4CFE00(world)
	}
	return world.PlayerMakeDefItems4EF7D0(unit, restoreStats, keepItems, rt)
}

// SetQuestDefaultItemFlags_4CFDF0 records the next map's default item flags.
func SetQuestDefaultItemFlags_4CFDF0(flags int) { questDefaultItemFlags_748314 = int32(flags) }

// QuestDefaultItemFlags_4CFE00 reads the flags at GAME.EXE VA 00748314.
// The reader is at PE32 file offset 0xCFE00.
func QuestDefaultItemFlags_4CFE00() int32 { return questDefaultItemFlags_748314 }

func SetQuestDefaultItemFlagsInWorld_4CFDF0(world *server.Server, flags int32) {
	if usesSharedMapState(world) {
		SetQuestDefaultItemFlags_4CFDF0(int(flags))
		return
	}
	world.NextMapItemFlags_748314 = flags
}

func QuestDefaultItemFlagsInWorld_4CFE00(world *server.Server) int32 {
	if usesSharedMapState(world) {
		return QuestDefaultItemFlags_4CFE00()
	}
	return world.NextMapItemFlags_748314
}
