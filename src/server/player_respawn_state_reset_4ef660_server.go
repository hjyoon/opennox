package server

import noxflags "github.com/opennox/opennox/v1/common/flags"

type playerRespawnStateResetNativeDeps4EF660 struct {
	gameFlag    func(uint32) int32
	countGlyphs func(*Object) int32
}

func playerRespawnStateResetNative4EF660(
	unit *Object,
	deps playerRespawnStateResetNativeDeps4EF660,
) *Player {
	return playerRespawnStateReset4EF660(unit, playerRespawnStateResetHooks4EF660[
		*Object,
		*PlayerUpdateData,
		*Player,
	]{
		loadUpdateData: func(unit *Object) *PlayerUpdateData {
			// Do not use UpdateDataPlayer: 004EF660 has no class or nil gate.
			return (*PlayerUpdateData)(unit.UpdateData)
		},
		storePendingObject: func(update *PlayerUpdateData, index int, value *Object) {
			update.TeleportMarkers[index] = value
		},
		storeSoulGate: func(update *PlayerUpdateData, value *Object) {
			update.SoulGate = value
		},
		loadPlayer: func(update *PlayerUpdateData) *Player {
			return update.Player
		},
		storeQuestAnkh: func(player *Player, index int, value *Object) {
			player.QuestAnkhs[index] = value
		},
		gameFlag:    deps.gameFlag,
		countGlyphs: deps.countGlyphs,
		storeCurTrapsLowByte: func(update *PlayerUpdateData, value uint8) {
			update.ActiveGlyphCount = update.ActiveGlyphCount&^uint32(0xff) | uint32(value)
		},
		storeCrownPickupFrame: func(update *PlayerUpdateData, value uint32) {
			update.CrownPickupFrame = value
		},
		storeAttribution: func(unit, value *Object) {
			unit.DamageSource = value
		},
		resetPlayerMarkers: func(player *Player) *Player {
			player.ResetPolygonTracking_422140()
			return player
		},
	})
}

func playerRespawnStateResetServerDeps4EF660(s *Server) playerRespawnStateResetNativeDeps4EF660 {
	return playerRespawnStateResetNativeDeps4EF660{
		gameFlag: func(flag uint32) int32 {
			if s.GameFlags.Flags_5D53A4.Has(noxflags.GameFlag(flag)) {
				return 1
			}
			return 0
		},
		countGlyphs: func(unit *Object) int32 {
			return s.GlyphInventoryCount4EF6F0(unit)
		},
	}
}

// PlayerRespawnStateReset4EF660 binds GAME.EXE 004EF660 to native-width
// Object, PlayerUpdateData, Player, pending-object, SoulGate, attribution, and
// Quest-Ankh pointers. Fixed-width game flags, counters, and low-byte stores
// retain their original widths.
func (s *Server) PlayerRespawnStateReset4EF660(unit *Object) *Player {
	return playerRespawnStateResetNative4EF660(
		unit,
		playerRespawnStateResetServerDeps4EF660(s),
	)
}
