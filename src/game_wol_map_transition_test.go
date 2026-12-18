package opennox

import (
	"bytes"
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestWOLMapTransitionUpdatesLocalState(t *testing.T) {
	const ladders = noxflags.GameIndividualLadder | noxflags.GameClanLadder
	oldServer, oldMode, oldInternet := noxServer, legacy.ConnectionMode_43AF70(), legacy.InternetGameFlag_85B7B0()
	oldFlags, oldGameplay := noxflags.GetGame(), noxflags.GetGamePlay()
	oldSlots := legacyInputSlotFrames_62EFD8
	const settingsSize = 0x62F179 - 0x62F048
	settings := memmap.Slice(0x5D4594, legacy.GameSettingsRecordTableOffset_62F048)[:settingsSize]
	oldSettings := bytes.Clone(settings)
	questSelection := memmap.PtrUint32(0x5D4594, legacy.QuestModeSelectionOffset_750454)
	oldQuestSelection := *questSelection
	*questSelection = 0
	t.Cleanup(func() {
		noxServer = oldServer
		legacy.SetConnectionMode_43AF50(int(oldMode))
		legacy.SetInternetGameFlag_85B7B0(oldInternet)
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(oldGameplay)
		legacyInputSlotFrames_62EFD8 = oldSlots
		copy(settings, oldSettings)
		*questSelection = oldQuestSelection
	})

	for _, tc := range []struct {
		name       string
		connection int
		flags      noxflags.GameFlag
		wantFlags  noxflags.GameFlag
		resetTeams bool
		markFrame  bool
	}{
		{"network chat", 0, noxflags.GameModeChat | ladders, noxflags.GameModeChat | ladders, false, false},
		{"other connection", 2, noxflags.GameModeChat | ladders, noxflags.GameModeChat | ladders, false, false},
		{"individual chat", 1, noxflags.GameModeChat | noxflags.GameIndividualLadder, noxflags.GameModeChat, false, false},
		{"clan chat", 1, noxflags.GameModeChat | ladders, noxflags.GameModeChat, true, false},
		{"westwood quest", 1, noxflags.GameModeQuest | ladders, noxflags.GameModeQuest | ladders, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			core := server.NewHigh(nil, console.NewMultiPrinter(), strman.New())
			t.Cleanup(core.Close)
			s := &Server{Server: core}
			noxServer = s
			legacy.SetConnectionMode_43AF50(tc.connection)
			noxflags.ResetGame()
			noxflags.SetGame(noxflags.GameHost | tc.flags)
			const gameplay = noxflags.GameplayUseTeams | noxflags.GameplayAutoAssignTeams
			noxflags.UnsetGamePlay(noxflags.GetGamePlay())
			noxflags.SetGamePlay(gameplay)
			core.Teams.GetOrCreate(1)
			core.Teams.GetOrCreate(2)
			const frame = ^uint32(0)
			core.SetFrame(frame)
			var slots [legacyInputSlotCount]uint32
			slots[legacy.WOLStatsReportInputSlot] = 21
			legacyInputSlotFrames_62EFD8 = slots
			if tc.markFrame {
				slots[legacy.WOLStatsReportInputSlot] = frame
			}

			resets := 0
			core.NetSendPacketXxx = func(recipient int, packet []byte, object *server.Object, remove, sequence int) int {
				if !bytes.Equal(packet, []byte{byte(netmsg.MSG_TEAM_MSG), 7}) ||
					recipient != server.ImportantExcludeRecipient|server.HostPlayerIndex ||
					object != nil || remove != 1 || sequence != server.ImportantPacketSequenced {
					t.Fatalf("team reset sent to %d with packet %x and queue arguments %p/%d/%d", recipient, packet, object, remove, sequence)
				}
				if core.Teams.Count() != 0 || !noxflags.HasGame(noxflags.GameClanLadder) {
					t.Fatal("team reset must follow team retirement and precede clearing the ladder flags")
				}
				if getServerSettings().Settings2().GameFlags&uint16(noxflags.GameClanLadder) == 0 {
					t.Fatal("team reset preceded publication of the clan rules")
				}
				resets++
				return 1
			}
			s.updateWOLMapTransitionState_4D29CF()
			if got := noxflags.GetGame(); got != noxflags.GameHost|tc.wantFlags {
				t.Fatalf("game flags = %v, want %v", got, noxflags.GameHost|tc.wantFlags)
			}
			wantTeams, wantResets, wantGameplay := 2, 0, gameplay
			if tc.resetTeams {
				wantTeams, wantResets = 0, 1
				wantGameplay &^= noxflags.GameplayUseTeams
			}
			if got := core.Teams.Count(); got != wantTeams || resets != wantResets || noxflags.GetGamePlay() != wantGameplay {
				t.Fatalf("team count, resets, gameplay = %d, %d, %v, want %d, %d, %v",
					got, resets, noxflags.GetGamePlay(), wantTeams, wantResets, wantGameplay)
			}
			if got := legacyInputSlotFrames_62EFD8; got != slots {
				t.Fatalf("input slots = %v, want %v", got, slots)
			}
		})
	}
}

func TestWOLPeriodicGameStatsUsesOriginalModeAndClock(t *testing.T) {
	const lastFrame = ^uint32(0) - 90
	const gameStatsSequence = 0x6896B8 - 0x5D4594
	core := server.NewHigh(nil, console.NewMultiPrinter(), strman.New())
	t.Cleanup(core.Close)
	core.SetTickRate(30)
	s := &Server{Server: core}

	oldServer, oldSlots := noxServer, legacyInputSlotFrames_62EFD8
	oldMode, oldInternet := legacy.ConnectionMode_43AF70(), legacy.InternetGameFlag_85B7B0()
	oldFlags, oldCount := noxflags.GetGame(), legacy.TrackedStatsPlayerCount_668DD0()
	stats := memmap.Slice(0x5D4594, 0x666B48-0x5D4594)[:0x6896C0-0x666B48]
	oldStats := bytes.Clone(stats)
	t.Cleanup(func() {
		noxServer, legacyInputSlotFrames_62EFD8 = oldServer, oldSlots
		legacy.SetConnectionMode_43AF50(int(oldMode))
		legacy.SetInternetGameFlag_85B7B0(oldInternet)
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		legacy.SetTrackedStatsPlayerCount_668DD0(oldCount)
		copy(stats, oldStats)
	})
	noxServer = s

	for _, tc := range []struct {
		name  string
		mode  int
		flags noxflags.GameFlag
		delay uint32
		mark  bool
		flush bool
	}{
		{"before deadline", 1, noxflags.GameOnline, 1799, false, false},
		{"at deadline", 1, noxflags.GameOnline, 1800, false, false},
		{"past deadline with frame wrap", 1, noxflags.GameOnline, 1801, true, true},
		{"Quest updates the slot without a bulk report", 1, noxflags.GameOnline | noxflags.GameModeQuest, 1801, true, false},
		{"Chat", 1, noxflags.GameOnline | noxflags.GameModeChat, 1801, false, false},
		{"offline", 1, 0, 1801, false, false},
		{"network mode", 0, noxflags.GameOnline, 1801, false, false},
		{"other connection mode", 2, noxflags.GameOnline, 1801, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			legacy.SetConnectionMode_43AF50(tc.mode)
			noxflags.ResetGame()
			noxflags.SetGame(tc.flags)
			legacy.SetTrackedStatsPlayerCount_668DD0(0)
			start := uint32(lastFrame)
			frame := start + tc.delay
			core.SetFrame(frame)
			const slot = legacy.WOLStatsReportInputSlot
			legacyInputSlotFrames_62EFD8[slot] = start
			sequence := memmap.PtrUint32(0x5D4594, gameStatsSequence)
			*sequence = 41

			s.flushPeriodicWOLGameStats_4D2AF5()

			wantFrame, wantSequence := start, uint32(41)
			if tc.mark {
				wantFrame = frame
			}
			if tc.flush {
				wantSequence++
			}
			if got := legacyInputSlotFrames_62EFD8[slot]; got != wantFrame || *sequence != wantSequence {
				t.Fatalf("report slot/sequence = %d/%d, want %d/%d", got, *sequence, wantFrame, wantSequence)
			}
		})
	}
}
