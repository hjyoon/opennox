package server

const playerGoldReportClassLow4D9900 = uint8(0x04)

type playerGoldReportNativeDeps4D996D struct {
	sendReliable func(int32, [ShopGoldReportPacketSize4D8870]byte, *Object, int32) int32
}

func goldReportNative4D8870(
	recipient int32,
	unit *Object,
	deps playerGoldReportNativeDeps4D996D,
) (int32, bool) {
	if unit == nil || uint8(unit.ObjClass)&playerGoldReportClassLow4D9900 == 0 {
		return 0, false
	}
	update := (*PlayerUpdateData)(unit.UpdateData)
	if update == nil || update.Player == nil {
		return 0, false
	}
	packet := BuildShopGoldReportPacket4D8870(update.Player.GoldVal)
	return deps.sendReliable(recipient, packet, nil, 1), true
}

func (s *Server) sendGoldReport4D8870(recipient int32, packet [ShopGoldReportPacketSize4D8870]byte, related *Object, remove int32) int32 {
	return int32(s.QueueUnsequencedImportantPacket_4E5420(int(recipient), packet[:], related, int(remove)))
}

func (s *Server) NetReportGold4D8870(recipient int32, unit *Object) (int32, bool) {
	return goldReportNative4D8870(recipient, unit, playerGoldReportNativeDeps4D996D{sendReliable: s.sendGoldReport4D8870})
}

func playerGoldReportNative4D996D(
	unit *Object,
	update *PlayerUpdateData,
	deps playerGoldReportNativeDeps4D996D,
) {
	playerGoldReport4D996D(unit, update, playerGoldReportHooks4D996D[
		*Object,
		*PlayerUpdateData,
		*Player,
	]{
		loadPlayer: func(update *PlayerUpdateData) *Player {
			return update.Player
		},
		loadReportedGold: func(player *Player) uint32 {
			return player.ReportedGold
		},
		loadGold: func(player *Player) uint32 {
			return player.GoldVal
		},
		loadPlayerIndex: func(player *Player) int32 {
			return int32(player.PlayerInd)
		},
		reportGold: func(recipient int32, unit *Object) {
			goldReportNative4D8870(recipient, unit, deps)
		},
		storeReported: func(player *Player, value uint32) {
			player.ReportedGold = value
		},
	})
}

// PlayerGoldReportSync4D9900 restores the gold synchronization slice of
// GAME.EXE's player-report routine. The outer nil and Player-class gates stay
// at 004D9900; the exact changed-gold block starts at 004D996D.
func (s *Server) PlayerGoldReportSync4D9900(unit *Object) {
	if unit == nil || uint8(unit.ObjClass)&playerGoldReportClassLow4D9900 == 0 {
		return
	}
	update := (*PlayerUpdateData)(unit.UpdateData)
	playerGoldReportNative4D996D(unit, update, playerGoldReportNativeDeps4D996D{
		sendReliable: s.sendGoldReport4D8870,
	})
}
