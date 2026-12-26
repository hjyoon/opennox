package opennox

import (
	"runtime"
	"slices"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func TestPreparePlayerDepartureSharesQuestKeysWithinTheMatch(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	handles.InitHigh()
	t.Cleanup(handles.Release)
	oldServer := noxServer
	oldStage := legacy.Nox_game_getQuestStage_4E3CC0()
	oldMode, oldInternet := legacy.ConnectionMode_43AF70(), legacy.InternetGameFlag_85B7B0()
	t.Cleanup(func() {
		noxServer = oldServer
		legacy.Nox_game_setQuestStage_4E3CD0(oldStage)
		legacy.SetConnectionMode_43AF50(int(oldMode))
		legacy.SetInternetGameFlag_85B7B0(oldInternet)
	})
	legacy.SetConnectionMode_43AF50(2)
	legacy.Nox_game_setQuestStage_4E3CD0(12)
	createMatch := func() *Server {
		s := NewServer(nil, nil, strman.New())
		t.Cleanup(s.Server.Close)
		t.Cleanup(s.ownedImportantPackets.ReleaseOwned)
		if !s.Objs.Init(6) {
			t.Fatal("initialize objects")
		}
		s.NetList.Init()
		t.Cleanup(s.NetList.Free)
		s.SetTickRate(30)
		s.ConnectionMode_59C56C = 2
		s.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeQuest
		return s
	}
	active, match := createMatch(), createMatch()
	noxServer = active
	legacy.ResetImportantPacketQueue_4E4DE0()
	t.Cleanup(func() { legacy.ResetImportantPacketQueue_4E4DE0() })
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	var updates []*server.PlayerUpdateData
	defer func() { runtime.KeepAlive(updates) }()
	addPlayer := func(s *Server, slot ntype.PlayerInd) *server.Player {
		p := addDepartureWallTestPlayer(t, s, slot)
		p.QuestParticipation = 1
		updates = append(updates, p.PlayerUnit.UpdateDataPlayer())
		return p
	}
	const slot = 3
	outside := addPlayer(active, 4)
	leaving := addPlayer(match, slot)
	a, b := addPlayer(match, 4), addPlayer(match, 5)
	first := match.Objs.NewObject(&server.ObjectType{})
	second := match.Objs.NewObject(&server.ObjectType{})
	if first == nil || second == nil {
		t.Fatal("allocate Quest keys")
	}
	first.ObjClass, second.ObjClass = object.ClassKey, object.ClassKey
	first.NetCode, second.NetCode = 0x1241, 0x1242
	first.InvHolder, second.InvHolder = leaving.PlayerUnit, leaving.PlayerUnit
	first.InvNextItem, second.InvPrevItem = second, first
	leaving.PlayerUnit.InvFirstItem = first
	var reporters []int
	active.NetSendPacketXxx = func(recipient int, payload []byte, _ *server.Object, _, _ int) int {
		t.Errorf("the active match was sent an unrelated departure packet: recipient %d, %x", recipient, payload)
		return 1
	}
	match.NetSendPacketXxx = func(recipient int, payload []byte, _ *server.Object, _, _ int) int {
		if len(payload) != 0 && netmsg.Op(payload[0]) == netmsg.MSG_REPORT_PICKUP {
			reporters = append(reporters, recipient)
		}
		return 1
	}
	match.preparePlayerDeparture_4DE530(slot, server.PlayerDisconnectNormal)
	if leaving.QuestParticipation != 0 || leaving.PlayerUnit.InvFirstItem != nil {
		t.Error("departing Quest player retained keys or participation")
	}
	if outside.PlayerUnit.InvFirstItem != nil {
		t.Error("the active match received a key from another Quest")
	}
	if b.PlayerUnit.InvFirstItem != first || a.PlayerUnit.InvFirstItem != second || !slices.Equal(reporters, []int{5, 4}) {
		t.Errorf("same-match key assignment or pickup reports differed: report recipients %v", reporters)
	}
	active.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
	a.QuestParticipation, b.QuestParticipation = 0, 0
	last := addPlayer(match, 6)
	match.preparePlayerDeparture_4DE530(last.PlayerIndex(), server.PlayerDisconnectNormal)
	if last.QuestParticipation != 0 {
		t.Error("the last player retained Quest participation while the application was in Arena mode")
	}
	if stage := legacy.Nox_game_getQuestStage_4E3CC0(); stage != 12 || match.mapTransitionPending() {
		t.Errorf("another match's last departure changed the app stage or requested a map: stage %d, pending %t", stage, match.mapTransitionPending())
	}
}
