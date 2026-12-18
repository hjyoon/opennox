package opennox

import (
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
)

const (
	// GAME.EXE 004D268E stores the end-of-round deadline in two DWORDs.
	roundEndDeadlineOffset_74E718 = 0x74E718 - 0x5D4594
	roundEndDelayMillis           = 10_000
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
	if memmap.Uint64(0x5D4594, roundEndDeadlineOffset_74E718) == 0 {
		*memmap.PtrUint64(0x5D4594, roundEndDeadlineOffset_74E718) = platformTicks() + roundEndDelayMillis
		legacy.Nox_xxx_guiServerOptionsHide_4597E0(0)
		legacy.FinishWOLRoundStats_4D26A1()
		if legacy.ConnectionMode_43AF70() == 1 || s.srvReg.westwood.connected() {
			legacy.RequestWOLMapStart_41D650(activeGameSettingsRecord_4165B0().NewGame)
		}
		netstr.Log.Println("EndGame")
		legacy.RefreshClientRankRows_46DCC0()
	}
}

// waitForNextRound_4D26EE receives player input during intermission and prepares
// the next map after the deadline. GAME.EXE PE32 file offset 0xD26EE.
func (s *Server) waitForNextRound_4D26EE(wolListingUpdatePending bool) {
	s.ReceiveClientDatagrams_4DEB30()
	s.receiveHostClientPackets_4DEB50()
	if platformTicks() <= memmap.Uint64(0x5D4594, roundEndDeadlineOffset_74E718) || wolListingUpdatePending {
		return
	}
	s.beginNextRound_4D271F()
}

// GAME.EXE 004D271F (PE32 0x0D271F) clears the deadline and prepares
// the players and map after both intermission gates have been passed.
func (s *Server) beginNextRound_4D271F() {
	*memmap.PtrUint64(0x5D4594, roundEndDeadlineOffset_74E718) = 0
	legacy.SetMapTransitionPending_74E680(1)
	clearLegacyInputSlotFrame_416170(12)
	noxflags.UnsetGame(noxflags.GameRoundEnded)
	// At 004D2763 the next player is selected after the inventory callbacks.
	for playerUnit := s.Players.FirstUnit(); playerUnit != nil; playerUnit = s.Players.NextUnit(playerUnit) {
		asObjectS(playerUnit).dropAllItems()
		legacy.MakePlayerDefaultItems_4EF7D0(playerUnit, 1, 0)
	}
	s.ObjectsAddPending()
	s.selectNextRoundMap_4D2776()
}

// selectNextRoundMap_4D2776 consumes a requested map or advances the rotation
// after the player inventory resets. GAME.EXE PE32 file offset 0x0D2776.
func (s *Server) selectNextRoundMap_4D2776() {
	if noxflags.HasGame(noxflags.GameModeCoopTeam) {
		return
	}
	liveSettings := gameSettingsRecord_416590(0)
	if liveSettings.NewGame != 0 {
		requestedMapPath := legacy.PendingMapStem_409B80() + ".map"
		s.setCurrentMapFilename_409D70(requestedMapPath)
		liveSettings.NewGame = 0
		return
	}
	if legacy.MapCycleEnabled_4D0D70() == 0 {
		return
	}
	legacy.LoadMapCycle_4D0A30()
	if nextMapPath := nextRoundMapFromCycle_4D281D(); nextMapPath != "" {
		s.setCurrentMapFilename_409D70(nextMapPath)
	}
}

// nextRoundMapFromCycle_4D281D skips one entry if it matches the current map.
// GAME.EXE PE32 file offset 0x0D281D. The comparison at 004D2833 uses the
// byte-wise C-locale comparison at 00407B00.
func nextRoundMapFromCycle_4D281D() string {
	nextMapPath := legacy.NextMapCycleName_4D0CF0()
	if nextMapPath != "" && legacycrt.ASCIINameKey_407B00(nextMapPath) == legacycrt.ASCIINameKey_407B00(legacy.CurrentMapFilename_409B30()) {
		nextMapPath = legacy.NextMapCycleName_4D0CF0()
	}
	return nextMapPath
}
