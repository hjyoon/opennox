package opennox

import (
	"testing"
	"time"

	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestSecondaryWorldRoundIntermissionUsesItsOwnAccessAndFlags(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	oldClock, oldServer := platform.Get(), noxServer
	oldMode, oldInternet, oldState := legacy.ConnectionMode_43AF70(), legacy.InternetGameFlag_85B7B0(), legacy.WOLStateWord_655408()
	oldPending, oldRequest := legacy.WOLGameListingUpdatePending_416650(), legacy.QueueWestwoodRoundStart
	oldLoop, oldInput := mainloopContinue, legacyInputSlotFrames_62EFD8
	t.Cleanup(func() {
		platform.Set(oldClock)
		noxServer, mainloopContinue = oldServer, oldLoop
		legacy.SetConnectionMode_43AF50(int(oldMode))
		legacy.SetInternetGameFlag_85B7B0(oldInternet)
		legacy.SetWOLStateWord_655408(oldState)
		legacy.SetWOLGameListingUpdatePending_62F188(int32(oldPending))
		legacy.QueueWestwoodRoundStart = oldRequest
		legacyInputSlotFrames_62EFD8 = oldInput
	})
	const start = 1<<32 - 2
	const deadline = start + roundEndDelayMillis
	setClock := func(tick uint64) {
		platform.Set(clientLinkTestClock{Platform: oldClock, tick: time.Duration(tick) * time.Millisecond})
	}
	newWorld := func() *Server {
		s := NewServer(nil, nil, strman.New())
		t.Cleanup(s.Close)
		s.NetList.Init()
		t.Cleanup(s.NetList.Free)
		s.SetTickRate(30)
		return s
	}
	active, owner := newWorld(), newWorld()
	noxServer = active
	t.Cleanup(noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360))
	active.GameFlags.Flags_5D53A4 = noxflags.GameModeChat
	owner.GameFlags.Flags_5D53A4 = noxflags.GameModeCoopTeam | noxflags.GameRoundEnded
	owner.ConnectionMode_59C56C = 2
	// Keep the running-game branch idle if a regression dispatches the wrong match.
	mainloopContinue = false
	legacy.GameSettingsRecordInWorld_416590(active.Server, server.GameSettingsLiveRecordIndex).NewGame = 0
	*active.GameSettingsIndexWord_62F17C() = server.GameSettingsLiveRecordIndex
	legacy.SetConnectionMode_43AF50(1)
	legacy.SetWOLStateWord_655408(8)
	legacy.SetWOLGameListingUpdatePending_62F188(7)
	var startRequests int
	legacy.QueueWestwoodRoundStart = func() bool {
		startRequests++
		return true
	}
	legacyInputSlotFrames_62EFD8[roundRestartInputSlot] = 0x12345678
	slots := legacyInputSlotFrames_62EFD8

	setClock(start)
	if !owner.tickServer_4D2580() || owner.roundEndDeadline_74E718 != deadline || owner.mapTransitionPending() {
		t.Errorf("secondary match dispatched with deadline %d and transition %t, want %d and false",
			owner.roundEndDeadline_74E718, owner.mapTransitionPending(), deadline)
	}
	if startRequests != 0 || legacy.WOLGameListingUpdatePending_416650() != 7 {
		t.Error("a secondary match started a request on the active Westwood channel")
	}

	// Also exercise the release gate with both matches in intermission.
	owner.roundEndDeadline_74E718 = deadline
	active.GameFlags.Flags_5D53A4 |= noxflags.GameRoundEnded
	setClock(deadline)
	if !owner.tickServer_4D2580() || owner.mapTransitionPending() {
		t.Error("secondary match advanced at deadline equality")
	}
	setClock(deadline + 1)
	owner.srvReg.westwood.pending = true
	if !owner.tickServer_4D2580() || owner.mapTransitionPending() {
		t.Error("the match advanced while its own listing update was pending")
	}
	owner.srvReg.westwood.pending = false
	if !owner.tickServer_4D2580() || !owner.mapTransitionPending() || owner.roundEndDeadline_74E718 != 0 {
		t.Error("active game's pending listing held the secondary world's restart")
	}
	if !active.GameFlags.Flags_5D53A4.Has(noxflags.GameRoundEnded) ||
		owner.GameFlags.Flags_5D53A4.Has(noxflags.GameRoundEnded) ||
		legacyInputSlotFrames_62EFD8 != slots || active.roundEndDeadline_74E718 != 0 {
		t.Error("the secondary restart changed the active game's timers, round flag, or local input")
	}
}
