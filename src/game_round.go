package opennox

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

const (
	roundEndDelayMillis   = 10_000
	roundRestartInputSlot = 12 // GAME.EXE 004D2721 clears this slot before the next round.
)

// tickRoundIntermission_4D2670 processes the original result delay and the
// queued player traffic until the next round can be prepared.
func (s *Server) tickRoundIntermission_4D2670(wolListingUpdatePending bool) {
	s.beginRoundEndDelay_4D2670()
	s.waitForNextRound_4D26EE(wolListingUpdatePending)
}

// beginRoundEndDelay_4D2670 initializes the deadline and refreshes the results.
// GAME.EXE PE32 file offset 0xD2670.
func (s *Server) beginRoundEndDelay_4D2670() {
	if s.roundEndDeadline_74E718 != 0 {
		return
	}
	s.roundEndDeadline_74E718 = platformTicks() + roundEndDelayMillis
	if s == noxServer {
		legacy.Nox_xxx_guiServerOptionsHide_4597E0(0)
		legacy.FinishWOLRoundStats_4D26A1()
		if legacy.ConnectionMode_43AF70() == 1 || s.srvReg.westwood.connected() {
			legacy.RequestWOLMapStart_41D650(activeGameSettingsRecord_4165B0().NewGame)
		}
	}
	netstr.Log.Println("EndGame")
	if s == noxServer {
		legacy.RefreshClientRankRows_46DCC0()
	}
}

// waitForNextRound_4D26EE receives player input during intermission and prepares
// the next map after the deadline. GAME.EXE PE32 file offset 0xD26EE.
func (s *Server) waitForNextRound_4D26EE(wolListingUpdatePending bool) {
	s.ReceiveClientDatagrams_4DEB30()
	s.receiveHostClientPackets_4DEB50()
	if platformTicks() <= s.roundEndDeadline_74E718 || wolListingUpdatePending {
		return
	}
	s.beginNextRound_4D271F()
}

// GAME.EXE 004D271F (PE32 0x0D271F) clears the deadline and prepares
// the players and map after both intermission gates have been passed.
func (s *Server) beginNextRound_4D271F() {
	s.roundEndDeadline_74E718 = 0
	s.mapTransitionPending_74E680 = 1
	if s == noxServer {
		clearLegacyInputSlotFrame_416170(roundRestartInputSlot)
	}
	legacy.UnsetGameFlagsInWorld_40A540(s.Server, noxflags.GameRoundEnded)
	// At 004D2763 the next player is selected after the inventory callbacks.
	for playerUnit := s.Players.FirstUnit(); playerUnit != nil; playerUnit = s.Players.NextUnit(playerUnit) {
		asObjectS(playerUnit).dropAllItems()
		s.makePlayerDefaultItems_4EF7D0(playerUnit, 1, 0)
	}
	s.ObjectsAddPending()
	s.selectNextRoundMap_4D2776()
}

func (s *Server) resetPlayersForMapChange_4D22B0() {
	if s == noxServer {
		legacy.ResetPlayersForMapChange_4D22B0()
		return
	}
	legacy.ResetPlayersForMapChangeInWorld_4D22B0(s.Server, legacy.PlayerMapChangeRuntime4D22B0{
		CancelTrade: func(session *server.TradeSession) {
			legacy.CancelTradeSessionInWorld_510DC0(s, session)
		},
		SetPlayerState:   s.setPlayerState_4FA020,
		MakeDefaultItems: s.makePlayerDefaultItems_4EF7D0,
		LeaveObserver:    s.playerLeaveObserver_4E6AA0,
		Frame:            s.Frame,
	})
}

func (s *Server) makePlayerDefaultItems_4EF7D0(unit *server.Object, restoreStats, keepItems int32) uint8 {
	if s == noxServer {
		return legacy.MakePlayerDefaultItems_4EF7D0(unit, restoreStats, keepItems)
	}
	return legacy.MakePlayerDefaultItemsInWorld_4EF7D0(s, unit, restoreStats, keepItems, legacy.PlayerDefaultItemActions4EF7D0{
		CancelAbilities: s.abilities.CancelAbilities,
		SetPlayerState: func(unit *server.Object, state server.PlayerState) {
			s.setPlayerState_4FA020(unit, state)
		},
		PlaceInventory: func(owner, item *server.Object, pickupReport, equipReport int32) bool {
			return placeInventoryItemRaw_4F36F0(s, owner, item, pickupReport, equipReport) != 0
		},
	})
}

// selectNextRoundMap_4D2776 consumes a requested map or advances the rotation
// after the player inventory resets. GAME.EXE PE32 file offset 0x0D2776.
func (s *Server) selectNextRoundMap_4D2776() {
	world := s.Server
	if legacy.GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeCoopTeam) {
		return
	}
	liveSettings := legacy.GameSettingsRecordInWorld_416590(world, server.GameSettingsLiveRecordIndex)
	if liveSettings.NewGame != 0 {
		requestedMapPath := legacy.PendingMapStemInWorld_409B80(world) + ".map"
		s.setCurrentMapFilename_409D70(requestedMapPath)
		liveSettings.NewGame = 0
		return
	}
	if legacy.MapCycleEnabledInWorld_4D0D70(world) == 0 {
		return
	}
	legacy.LoadMapCycleInWorld_4D0A30(world)
	if nextMapPath, present := s.nextRoundMapFromCycle_4D281D(); present {
		s.setCurrentMapFilename_409D70(nextMapPath)
	}
}

// nextRoundMapFromCycle_4D281D skips one entry if it matches the current map.
// GAME.EXE PE32 file offset 0x0D281D. The comparison at 004D2833 uses the
// byte-wise C-locale comparison at 00407B00.
func (s *Server) nextRoundMapFromCycle_4D281D() (string, bool) {
	nextMapPath, present := legacy.NextMapCycleNameInWorld_4D0CF0(s.Server)
	if present && legacycrt.ASCIINameKey_407B00(nextMapPath) == legacycrt.ASCIINameKey_407B00(s.selectedMapFilename_409B30()) {
		return legacy.NextMapCycleNameInWorld_4D0CF0(s.Server)
	}
	return nextMapPath, present
}
