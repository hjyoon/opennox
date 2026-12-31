package opennox

import (
	"bytes"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type chatTeamWorldFixture struct {
	*Server
	mover, newcomer *server.Object
	reports         [][]byte
}

func newChatTeamWorldFixture(t *testing.T) *chatTeamWorldFixture {
	t.Helper()
	s := NewServer(nil, console.NewMultiPrinter(), strman.New())
	t.Cleanup(s.Close)
	previous := noxServer
	noxServer = s
	defer func() { noxServer = previous }()
	s.Map.Init()
	t.Cleanup(s.Map.Free)
	if s.Walls.Init() == 0 {
		t.Fatal("could not initialize the wall index")
	}
	t.Cleanup(s.Walls.Free)
	if !s.Objs.Init(6) {
		t.Fatal("could not initialize objects")
	}
	createPlayer := func(slot ntype.PlayerInd, code uint32, position types.Pointf) *server.Object {
		player := s.Players.ResetInd(slot)
		unit := s.Objs.NewObject(&server.ObjectType{})
		unit.ObjClass, unit.NetCode = object.ClassPlayer, code
		unit.UpdateData = unsafe.Pointer(&server.PlayerUpdateData{Player: player})
		player.Active, player.PlayerInd, player.NetCodeVal, player.PlayerUnit = 1, byte(slot), code, unit
		s.CreateObjectAt(unit, nil, position)
		return unit
	}
	red := s.Teams.GetOrCreate(1)
	green := s.Teams.GetOrCreate(2)
	red.ChatSpawnFlag = s.Objs.NewObject(&server.ObjectType{})
	green.ChatSpawnFlag = s.Objs.NewObject(&server.ObjectType{})
	s.CreateObjectAt(red.ChatSpawnFlag, nil, types.Ptf(250, 250))
	s.CreateObjectAt(green.ChatSpawnFlag, nil, types.Ptf(450, 450))
	a := &chatTeamWorldFixture{
		Server:   s,
		mover:    createPlayer(4, 0x1234, types.Ptf(440, 440)),
		newcomer: createPlayer(7, 0x2234, types.Ptf(260, 260)),
	}
	s.Teams.AttachObject(a.mover.TeamPtr(), red.ID())
	s.ObjectsAddPending()
	s.NetSendPacketXxx = func(_ int, data []byte, _ *server.Object, _, _ int) int {
		a.reports = append(a.reports, bytes.Clone(data))
		return 1
	}
	return a
}

func prepareChatTeamWorldTest(t *testing.T) {
	t.Helper()
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previous := noxServer
	latencyTick := memmap.PtrUint64(0x5D4594, lastLatencyReportTickOffset_74E728)
	oldLatencyTick := *latencyTick
	t.Cleanup(func() { noxServer, *latencyTick = previous, oldLatencyTick })
	*latencyTick = 0
}

func TestConsoleTeam440CC0UsesChatWorld(t *testing.T) {
	prepareChatTeamWorldTest(t)
	active, other := newChatTeamWorldFixture(t), newChatTeamWorldFixture(t)
	noxServer = active.Server
	active.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	noxflags.SetEngine(noxflags.EngineNoRendering)
	other.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeChat
	run := func(s *Server, args ...string) bool {
		token := func(i int) *uint16 {
			if i != 2 || len(args) != 1 {
				t.Fatalf("unexpected argument %d for %q", i, args)
			}
			return alloc.InternCString16(args[0])
		}
		return legacy.ConsoleTeamInServer(s, 2, 2+len(args), token)
	}
	if run(active.Server, "0") || run(other.Server) || run(other.Server, "0", "1") {
		t.Fatal("accepted wrong mode or wrong argument count")
	}
	for _, input := range []string{"", "bad", "01", "1more", "2"} {
		if run(other.Server, input) {
			t.Fatalf("accepted invalid selection %q", input)
		}
	}
	if !run(other.Server, "1") || other.Teams.Count() != 2 || other.newcomer.TeamVal.ID != 0 || len(other.reports) != 0 {
		t.Fatal("two existing teams must skip creation and auto-assignment")
	}
	if !run(other.Server, "0") || other.Teams.Count() != 0 || other.mover.TeamVal.ID != 0 ||
		len(other.reports) != 2 || !bytes.Equal(other.reports[0], []byte{byte(netmsg.MSG_RESET_FRIENDS)}) ||
		!bytes.Equal(other.reports[1], []byte{byte(netmsg.MSG_TEAM_MSG), 7}) {
		t.Fatalf("chat removal: teams %d, member %d, reports %x", other.Teams.Count(), other.mover.TeamVal.ID, other.reports)
	}
	if !run(other.Server, "1") || other.Teams.Count() != 2 ||
		other.mover.TeamVal.ID == 0 || other.newcomer.TeamVal.ID == 0 || other.newcomer.TeamVal.ID == other.mover.TeamVal.ID ||
		!legacy.GameplayFlagsInWorld_417D90(other.S()).Has(noxflags.GameplayUseTeams) {
		t.Fatalf("chat creation: %d teams, assignments %d and %d", other.Teams.Count(), other.mover.TeamVal.ID, other.newcomer.TeamVal.ID)
	}
	if active.Teams.Count() != 2 || active.mover.TeamVal.ID != 1 || active.newcomer.TeamVal.ID != 0 ||
		noxflags.HasGamePlay(noxflags.GameplayUseTeams) || len(active.reports) != 0 {
		t.Fatal("console modified the active Arena match")
	}
}

func TestConsoleTeam440CC0DedicatedDispatch(t *testing.T) {
	prepareChatTeamWorldTest(t)
	match := NewServer(nil, console.NewMultiPrinter(), strman.New())
	t.Cleanup(match.Close)
	noxServer = match
	match.NetSendPacketXxx = func(int, []byte, *server.Object, int, int) int { return 1 }
	match.Teams.Create(0)
	match.Teams.Create(0)
	match.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeChat
	defer noxflags.BindGameFlagState(&match.GameFlags, &match.ServerRuleWords().Dirty_5D5360)()
	c, _ := consoleCommandTestConsole(t)
	consoleCommandTestExec(c, "set team 0")
	if match.Teams.Count() != 2 {
		t.Fatal("dedicated command ran in graphical host")
	}
	noxflags.SetEngine(noxflags.EngineNoRendering)
	for _, cmd := range []string{"set team", "set team 1", "set team off", "set team 0extra"} {
		consoleCommandTestExec(c, cmd)
		if match.Teams.Count() != 2 {
			t.Fatalf("%q changed existing teams", cmd)
		}
	}
	if !consoleCommandTestExec(c, "set team 0") || match.Teams.Count() != 0 {
		t.Fatal("dedicated Chat team removal failed")
	}
	match.Teams.Create(0)
	if !consoleCommandTestExec(c, "set team 1") || match.Teams.Count() != 3 {
		t.Fatalf("one existing team should trigger two creations, got %d", match.Teams.Count())
	}
}

func TestChatNearestTeamAssignmentUsesTheTickingMatch(t *testing.T) {
	prepareChatTeamWorldTest(t)
	const host, chat, arena = noxflags.GameHost, noxflags.GameModeChat, noxflags.GameModeArena
	for _, tc := range []struct {
		name           string
		active, other  noxflags.GameFlag
		private, auto  bool
		wantAssignment bool
	}{
		{name: "Chat entirely in secondary match", active: host | arena, other: host | chat, wantAssignment: true},
		{name: "active match has ended", active: host | arena | noxflags.GameRoundEnded, other: host | chat, wantAssignment: true},
		{name: "active Chat roster is untouched", active: host | chat, other: host | chat, wantAssignment: true},
		{name: "secondary Chat match has ended", active: host | chat, other: host | chat | noxflags.GameRoundEnded},
		{name: "secondary private teams", active: host | chat, other: host | chat, private: true},
		{name: "secondary automatic assignment", active: host | chat, other: host | chat, auto: true},
		{name: "secondary Arena", active: host | chat, other: host | arena},
	} {
		t.Run(tc.name, func(t *testing.T) {
			active, other := newChatTeamWorldFixture(t), newChatTeamWorldFixture(t)
			noxServer = active.Server
			active.GameFlags.Flags_5D53A4 = tc.active
			other.GameFlags.Flags_5D53A4 = tc.other | noxflags.GameOnline
			defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
			if tc.private {
				legacy.ActiveGameSettingsRecordInWorld_4165B0(other.S()).GameFlags |= 0x8000
			}
			if tc.auto {
				other.GameFlags.GameplayFlags_654D60 |= noxflags.GameplayAutoAssignTeams
			}
			other.updateServerMatch_4D2DA0(0)
			if active.mover.TeamVal.ID != 1 || active.newcomer.TeamVal.ID != 0 || len(active.reports) != 0 {
				t.Error("a secondary tick changed the active roster")
			}
			if !tc.wantAssignment {
				if other.mover.TeamVal.ID != 1 || other.newcomer.TeamVal.ID != 0 || len(other.reports) != 0 {
					t.Errorf("ineligible match changed teams or sent reports: %d/%d, %x", other.mover.TeamVal.ID, other.newcomer.TeamVal.ID, other.reports)
				}
				return
			}
			if !other.Teams.ContainsLinkedObject_419180(other.mover.TeamPtr(), 2) ||
				!other.Teams.ContainsLinkedObject_419180(other.newcomer.TeamPtr(), 1) {
				t.Errorf("assignment did not link the players to the nearest flags: %d/%d", other.mover.TeamVal.ID, other.newcomer.TeamVal.ID)
			}
			if len(other.reports) == 0 || !bytes.Equal(other.reports[0], []byte{0xc4, 3, 2, 0, 0, 0, 0x34, 0x12, 0, 0}) {
				t.Errorf("team transfer did not precede the other reports: %x", other.reports)
			}
		})
	}
}

func TestChatTeamPacketsUseTheReceivingMatch(t *testing.T) {
	prepareChatTeamWorldTest(t)
	active, other := newChatTeamWorldFixture(t), newChatTeamWorldFixture(t)
	noxServer = active.Server
	active.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeArena | noxflags.GameOnline
	other.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameModeChat | noxflags.GameOnline
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	start := other.mover.WorldPosition
	for _, request := range [][]byte{
		{0xc4, 11, 2, 1, 0, 0, 0x34, 0x12, 0, 0},
		{0xc4, 10, 1, 1, 0, 0, 0x34, 0x22, 0, 0},
	} {
		if n, ok := other.handleTeamPacket_51C7D1(request); !ok || n != len(request) {
			t.Errorf("team request %d consumed %d/%t", request[1], n, ok)
		}
	}
	if other.mover.TeamVal.ID != 1 || other.newcomer.TeamVal.ID != 0 || other.mover.WorldPosition != start || len(other.reports) != 0 {
		t.Error("a team ID with nonzero high bytes matched an active team")
	}
	for _, tc := range []struct {
		request []byte
		unit    *server.Object
		team    server.TeamID
	}{
		{[]byte{0xc4, 11, 2, 0, 0, 0, 0x34, 0x12, 0, 0}, other.mover, 2},
		{[]byte{0xc4, 10, 1, 0, 0, 0, 0x34, 0x22, 0, 0}, other.newcomer, 1},
	} {
		n, ok := other.handleTeamPacket_51C7D1(tc.request)
		if !ok || n != len(tc.request) || !other.Teams.ContainsLinkedObject_419180(tc.unit.TeamPtr(), tc.team) {
			t.Errorf("team request %d consumed %d/%t or did not attach to team %d", tc.request[1], n, ok, tc.team)
		}
		if tc.request[1] == 11 && (len(other.reports) == 0 ||
			!bytes.Equal(other.reports[0], []byte{0xc4, 3, 2, 0, 0, 0, 0x34, 0x12, 0, 0})) {
			t.Errorf("team request did not send a transfer report: %x", other.reports)
		}
	}
	if active.mover.TeamVal.ID != 1 || active.newcomer.TeamVal.ID != 0 || len(active.reports) != 0 {
		t.Error("team requests changed the active match")
	}
}
