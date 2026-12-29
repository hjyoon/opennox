package opennox

import (
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func TestIncomingPlayerKeepsDefaultItemsMarker_4DDF60(t *testing.T) {
	legacy.InitBlobData()
	handles.Init()
	t.Cleanup(handles.Release)
	consoleCommandTestFlags(t)
	match := newObserverTestWorld(t)
	match.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
	t.Cleanup(match.ImportantPackets().ReleaseOwned)
	match.NetSendPacketXxx = func(int, []byte, *server.Object, int, int) int { return 1 }

	const initName = "IncomingPlayerDefaultItemsTest"
	callback, _, registered := server.ObjectInitHandler(initName)
	if !registered {
		callback = unsafe.Pointer(new(byte))
		server.RegisterObjectInitGo(initName, callback, func(unit *server.Object) {
			player := unit.UpdateDataPlayer().Player
			if player.DefaultItemsInitialized == 0 {
				player.DefaultItemsInitialized = 1
			}
		}, 0)
	}

	const slot ntype.PlayerInd = 3
	joining := addObserverTestPlayer(t, match, slot)
	joining.DefaultItemsInitialized = 71
	unit := joining.PlayerUnit
	unit.Init = callback
	op := netmsg.MSG_INCOMING_CLIENT
	if n, ok := match.onPacketOp(slot, op, []byte{byte(op)}, joining, unit, unit.UpdateDataPlayer()); n != 1 || !ok {
		t.Fatalf("join packet consumed %d with success %t", n, ok)
	}
	if got := joining.DefaultItemsInitialized; got != 1 {
		t.Errorf("default items marker after join = %d, want 1", got)
	}
}

func TestQuestReportJoinAndExpiryUseTheirMatch_4D7A80(t *testing.T) {
	legacy.InitBlobData()
	handles.Init()
	t.Cleanup(handles.Release)
	consoleCommandTestFlags(t)
	previousServer := noxServer
	t.Cleanup(func() { noxServer = previousServer })
	const slot, peerSlot ntype.PlayerInd = 3, 5
	const joinFrame uint32 = 0xffffff80
	const activeFrame uint32 = 2000
	activeReportFrame := memmap.PtrUint32(0x5D4594, 0x750460-0x5D4594+4*uintptr(slot))
	previousReportFrame := *activeReportFrame
	t.Cleanup(func() { *activeReportFrame = previousReportFrame })

	for _, tc := range []struct {
		name             string
		activeMode, mode noxflags.GameFlag
	}{
		{"Quest joins while active match is Arena", noxflags.GameModeArena, noxflags.GameModeQuest},
		{"Arena joins while active match is Quest", noxflags.GameModeQuest, noxflags.GameModeArena},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active, match := newObserverTestWorld(t), newObserverTestWorld(t)
			noxServer = active
			defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
			active.GameFlags.Flags_5D53A4 = noxflags.GameHost | tc.activeMode
			match.GameFlags.Flags_5D53A4 = noxflags.GameHost | tc.mode
			active.SetFrame(activeFrame)
			match.SetFrame(joinFrame)
			*activeReportFrame = activeFrame - 42
			outside := addObserverTestPlayer(t, active, slot)
			outsideUpdate := outside.PlayerUnit.UpdateDataPlayer()
			outsideUpdate.QuestPeerResetWords[slot] = 0x12345678
			joining := addObserverTestPlayer(t, match, slot)
			peer := addObserverTestPlayer(t, match, peerSlot)
			peer.QuestParticipation = 1
			peerUpdate := peer.PlayerUnit.UpdateDataPlayer()
			peerUpdate.QuestPeerResetWords[slot] = 0xabcdef01
			peerUpdate.ReportedQuestExtraLives[slot] = 3
			peerUpdate.ReportedQuestSilverKey[slot] = 1
			peerUpdate.ReportedQuestGoldKey[slot] = 1
			peerUpdate.ReportedQuestExtraLives[slot+1] = 4
			t.Cleanup(match.ImportantPackets().ReleaseOwned)
			active.NetSendPacketXxx = func(recipient int, packet []byte, _ *server.Object, _, _ int) int {
				t.Errorf("join sent to the active match: %d %x", recipient, packet)
				return 1
			}
			var questReports []observerWorldReport
			match.NetSendPacketXxx = func(recipient int, packet []byte, _ *server.Object, _, _ int) int {
				if len(packet) == 4 && packet[0] == 0xf0 && packet[1] == 1 {
					questReports = append(questReports, observerWorldReport{recipient, string(packet)})
				}
				return 1
			}
			op := netmsg.MSG_INCOMING_CLIENT
			if n, ok := match.onPacketOp(slot, op, []byte{byte(op)}, joining, joining.PlayerUnit, joining.PlayerUnit.UpdateDataPlayer()); n != 1 || !ok {
				t.Fatalf("join packet consumed %d with success %v", n, ok)
			}
			if joining.JoinPhase != server.PlayerJoinReady || joining.DefaultItemsInitialized != 0 {
				t.Fatalf("join phase = %d, default items marker = %d", joining.JoinPhase, joining.DefaultItemsInitialized)
			}
			wantQuest := tc.mode.Has(noxflags.GameModeQuest)
			if got := joining.PlayerUnit.UpdateDataPlayer().QuestSavePending != 0; got != wantQuest {
				t.Errorf("Quest pending save = %v, want %v", got, wantQuest)
			}
			var wantReports []observerWorldReport
			var wantFrame uint32
			if wantQuest {
				wantReports = []observerWorldReport{{int(slot), "\xf0\x01\x05\x12"}}
				wantFrame = joinFrame
			}
			if !slices.Equal(questReports, wantReports) || match.QuestPlayerReportFrames_750460[slot] != wantFrame {
				t.Errorf("Quest join reports = %v, frame = %#x, want %v/%#x", questReports, match.QuestPlayerReportFrames_750460[slot], wantReports, wantFrame)
			}
			if wantQuest {
				match.SetFrame(match.Frame() + 30*match.TickRate())
				match.updateServerMatch_4D2DA0(0)
				if match.QuestPlayerReportFrames_750460[slot] != joinFrame || peerUpdate.QuestPeerResetWords[slot] != 0xabcdef01 {
					t.Error("Quest reports cleared at the exact deadline")
				}
				match.SetFrame(match.Frame() + 1)
				match.updateServerMatch_4D2DA0(0)
				if match.QuestPlayerReportFrames_750460[slot] != 0 || peerUpdate.QuestPeerResetWords[slot] != 0 ||
					peerUpdate.ReportedQuestExtraLives[slot] != 0 || peerUpdate.ReportedQuestSilverKey[slot] != 0 || peerUpdate.ReportedQuestGoldKey[slot] != 0 {
					t.Error("Quest reports did not clear after the wrapped deadline")
				}
			}
			if peerUpdate.ReportedQuestExtraLives[slot+1] != 4 || *activeReportFrame != activeFrame-42 || outsideUpdate.QuestPeerResetWords[slot] != 0x12345678 {
				t.Error("join or expiry touched an adjacent slot or the active match")
			}
			match.QuestPlayerReportFrames_750460[31] = 0x89abcdef
			if result := legacy.ClearQuestPlayerStateInWorld_4D7B40(match.Server); result != 0 ||
				match.QuestPlayerReportFrames_750460[31] != 0 || *activeReportFrame != activeFrame-42 {
				t.Fatalf("clear result = %d, match slot 31 = %#x, active slot = %#x", result, match.QuestPlayerReportFrames_750460[31], *activeReportFrame)
			}
		})
	}
}
