package opennox

import (
	"slices"
	"testing"

	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestQuestObserverRecoveryStopsAtMissingRecord4D7150(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previous := noxServer
	t.Cleanup(func() { noxServer = previous })
	noxServer = newObserverTestWorld(t)
	match := newObserverTestWorld(t)
	match.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeQuest
	legacy.SetQuestObserverRecoveryFrameInWorld_4D7140(match.Server, 130)
	match.SetFrame(131)
	first := addObserverTestPlayer(t, match, 3)
	next := addObserverTestPlayer(t, match, 5)
	const ready = server.PlayerStatusObserver | server.PlayerStatusMapReady
	first.StatusFlags, first.QuestParticipation = ready, 1
	next.StatusFlags, next.QuestParticipation = ready, 1
	unit := first.PlayerUnit
	original := unit.UpdateData
	t.Cleanup(func() {
		unit.UpdateData = original
		unit.PlayerSlotUpdateData().Player = first
	})
	for _, missing := range []string{"player", "update"} {
		t.Run(missing, func(t *testing.T) {
			unit.UpdateData = original
			unit.PlayerSlotUpdateData().Player = first
			if missing == "player" {
				unit.PlayerSlotUpdateData().Player = nil
			} else {
				unit.UpdateData = nil
			}
			legacy.RecoverQuestObserversInWorld_4D7150(match.Server)
			if first.StatusFlags != ready || next.StatusFlags != ready || match.QuestObserverRecoveryAfterFrame_750444 != 130 {
				t.Fatal("recovery passed an incomplete player or changed its deadline")
			}
		})
	}
}

func TestQuestObserverRecoveryUsesItsMatch_4D7150(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previousServer, previousRecovery := noxServer, legacy.QuestObserverRecoveryAfterFrame()
	t.Cleanup(func() {
		noxServer = previousServer
		legacy.SetQuestObserverRecoveryFrame_4D7140(previousRecovery)
	})
	active, match := newObserverTestWorld(t), newObserverTestWorld(t)
	noxServer = active
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	active.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeQuest
	match.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeQuest
	legacy.SetQuestObserverRecoveryFrame_4D7140(999)
	active.SetFrame(1000)
	legacy.SetQuestObserverRecoveryFrameInWorld_4D7140(match.Server, 130)

	const ready = server.PlayerStatusObserver | server.PlayerStatusMapReady
	outside := addObserverTestPlayer(t, active, 3)
	outside.QuestParticipation, outside.StatusFlags = 1, ready
	observer := addObserverTestPlayer(t, match, 3)
	observer.QuestParticipation, observer.StatusFlags = 1, ready
	unready := addObserverTestPlayer(t, match, 5)
	unready.QuestParticipation, unready.StatusFlags = 1, server.PlayerStatusObserver
	waitingAtExit := addObserverTestPlayer(t, match, 7)
	waitingAtExit.QuestParticipation, waitingAtExit.StatusFlags = 1, ready
	waitingAtExit.PlayerUnit.UpdateDataPlayer().QuestExit = &server.Object{}
	observer.PlayerUnit.ObjFlags |= object.FlagNoCollide
	observer.PlayerUnit.SetUpdate(legacy.Get_nox_xxx_updatePlayerObserver_4E62F0())
	observer.CameraFollowTarget = unready.PlayerUnit
	team := match.Teams.Create(2)

	active.NetSendPacketXxx = func(recipient int, packet []byte, _ *server.Object, _, _ int) int {
		t.Errorf("Quest recovery sent packet %x to the active game's slot %d", packet, recipient)
		return 1
	}
	var reports []string
	match.NetSendPacketXxx = func(_ int, packet []byte, _ *server.Object, _, _ int) int {
		reports = append(reports, string(packet))
		return 1
	}
	match.SetFrame(130)
	match.updateServerMatch_4D2DA0(0)
	if observer.StatusFlags != ready || len(reports) != 0 {
		t.Fatal("Quest recovery ran at the threshold frame")
	}

	match.SetFrame(131)
	match.updateServerMatch_4D2DA0(0)
	if observer.StatusFlags != server.PlayerStatusMapReady || observer.PlayerUnit.ObjFlags.Has(object.FlagNoCollide) ||
		observer.PlayerUnit.Update != legacy.Get_nox_xxx_updatePlayer_4F8100() || observer.CameraFollowTarget != nil ||
		!match.Teams.ContainsLinkedObject_419180(&observer.PlayerUnit.TeamVal, team.ID()) {
		t.Error("the ready Quest observer kept spectator state after the threshold")
	}
	// GAME.EXE 0041764E masks the internal map-ready bit out of MSG_REPORT_PLAYER_STATUS.
	wantReports := []string{"\x36", "\x6a\x03\x12\x00\x00\x00\x00", "\x5a\x03\x12\x00\x00\x00\x00",
		"\x5a\x05\x12\x00\x00\x00\x00", "\x5a\x07\x12\x00\x00\x00\x00"}
	if !slices.Equal(reports, wantReports) {
		t.Errorf("Quest recovery reports = %x, want %x", reports, wantReports)
	}
	if outside.StatusFlags != ready || outside.PlayerUnit.TeamVal.Has() || legacy.QuestObserverRecoveryAfterFrame() != 999 ||
		unready.StatusFlags != server.PlayerStatusObserver || waitingAtExit.StatusFlags != ready {
		t.Error("Quest recovery changed a player who was not ready in the ticking match")
	}
	if got := match.QuestObserverRecoveryAfterFrame_750444; got != 130 {
		t.Errorf("running Quest recovery rewrote its threshold to %d", got)
	}
}
