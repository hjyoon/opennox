package opennox

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

func TestValidateMapStartsResetsAndReportsTeamScores4D1B8F(t *testing.T) {
	oldServer, oldGame, oldGameplay := noxServer, noxflags.GetGame(), noxflags.GetGamePlay()
	t.Cleanup(func() {
		noxServer = oldServer
		noxflags.ResetGame()
		noxflags.SetGame(oldGame)
		noxflags.UnsetGamePlay(noxflags.GetGamePlay())
		noxflags.SetGamePlay(oldGameplay)
	})
	s := &Server{Server: server.New(nil, nil, strman.New())}
	noxServer = s
	defer noxflags.BindGameFlagState(&s.GameFlags, &s.ServerRuleWords().Dirty_5D5360)()
	t.Cleanup(s.Server.Close)
	s.FreeObjectTypes()
	t.Cleanup(s.FreeObjectTypes)
	for _, name := range []string{"PlayerStart", "GameBallStart"} {
		if err := s.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatal(err)
		}
	}
	startType, ballType := uint16(s.Types.IndByID("PlayerStart")), uint16(s.Types.IndByID("GameBallStart"))
	if startType == 0 || ballType == 0 || startType == ballType {
		t.Fatalf("invalid fixture marker types %d and %d", startType, ballType)
	}

	const (
		noPlayer = "cannot find player starting position"
		noFlags  = "invalid flag starting position(s)"
		noBall   = "invalid ball starting position(s)"
		host     = noxflags.GameHost
		ctf      = noxflags.GameModeCTF
		flagball = noxflags.GameModeFlagBall
	)
	for _, tc := range []struct {
		name                       string
		mode                       noxflags.GameFlag
		teams                      bool
		playerStarts, flags, balls int
		cachedPlayerType           uint32
		wantError                  string
		reset, report              bool
	}{
		{name: "arena", mode: host, playerStarts: 1},
		{name: "empty map", mode: host, teams: true, wantError: noPlayer},
		{name: "player marker precedes objective errors", mode: host | flagball, teams: true, flags: 1, wantError: noPlayer},
		{name: "flag count precedes ball check", mode: host | flagball, teams: true, playerStarts: 1, flags: 1, wantError: noFlags},
		{name: "FlagBall requires its start marker", mode: host | flagball, teams: true, playerStarts: 1, flags: 2, wantError: noBall},
		{name: "CTF requires two flags", mode: host | ctf, playerStarts: 1, flags: 1, wantError: noFlags},
		{name: "CTF without a ball", mode: host | ctf, playerStarts: 1, flags: 2},
		{name: "valid FlagBall host", mode: host | flagball, teams: true, playerStarts: 1, flags: 2, balls: 1, reset: true, report: true},
		{name: "clan ladder host", mode: host | noxflags.GameClanLadder, playerStarts: 1, reset: true, report: true},
		{name: "non-host reset", teams: true, playerStarts: 1, reset: true},
		{name: "full cached type width", mode: host, playerStarts: 1, cachedPlayerType: 0x10000 | uint32(startType), wantError: noPlayer},
	} {
		t.Run(tc.name, func(t *testing.T) {
			noxflags.ResetGame()
			noxflags.SetGame(tc.mode)
			noxflags.UnsetGamePlay(noxflags.GetGamePlay())
			if tc.teams {
				noxflags.SetGamePlay(noxflags.GameplayUseTeams)
			}
			s.mapPlayerStartType_74E738 = tc.cachedPlayerType
			s.mapGameBallStartType_74E73C = 0
			s.lastMapFlagStart_74E688 = new(server.Object)
			s.gameBallStartType_6552BC = 0x10000 | uint32(ballType)

			var head, lastFlag *server.Object
			for range tc.flags {
				flag := &server.Object{ObjClass: object.ClassFlag, StateFrame: 45, ObjNext: head}
				if lastFlag == nil {
					lastFlag = flag
				}
				head = flag
			}
			for range tc.balls {
				head = &server.Object{TypeInd: ballType, StateFrame: 45, ObjNext: head}
			}
			for range tc.playerStarts {
				head = &server.Object{TypeInd: startType, StateFrame: 45, ObjNext: head}
			}
			s.Objs.SetObjects(head)
			for index := range s.Teams.Arr {
				s.Teams.Arr[index].Score = int32(41 + index)
			}
			assertScores := func(reset bool) {
				t.Helper()
				for index, team := range s.Teams.Arr {
					want := int32(41 + index)
					if reset && index != 0 {
						want = 0
					}
					if team.Score != want {
						t.Fatalf("team slot %d score = %d, want %d", index, team.Score, want)
					}
				}
			}
			reports := 0
			s.NetSendPacketXxx = func(recipient int, packet []byte, related *server.Object, remove, sequence int) int {
				reports++
				assertScores(true)
				if recipient != 0x9f || !bytes.Equal(packet, []byte{0xc4, 0x09}) || related != nil || remove != 1 || sequence != 1 {
					t.Fatalf("unexpected score reset report %d/%x/%p/%d/%d", recipient, packet, related, remove, sequence)
				}
				return 1
			}

			var gotError string
			if err := s.validateMapStarts_4D1B8F(); err != nil {
				gotError = err.Error()
			}
			if gotError != tc.wantError || (reports == 1) != tc.report || reports > 1 {
				t.Fatalf("validation error %q, reports %d, want error %q and report %t", gotError, reports, tc.wantError, tc.report)
			}
			assertScores(tc.reset)
			playerType := tc.cachedPlayerType
			if playerType == 0 {
				playerType = uint32(startType)
			}
			if s.mapPlayerStartType_74E738 != playerType || s.mapGameBallStartType_74E73C != uint32(ballType) ||
				s.gameBallStartType_6552BC != 0x10000|uint32(ballType) || s.lastMapFlagStart_74E688 != lastFlag {
				t.Fatal("validation changed the wrong type or flag records")
			}
			for obj := head; obj != nil; obj = obj.Next() {
				want := uint32(45)
				if obj.Class().Has(object.ClassFlag) {
					want = 0
				}
				if obj.StateFrame != want {
					t.Fatalf("marker frame = %d, want %d", obj.StateFrame, want)
				}
			}
		})
	}
}

func TestValidateMapStartsUsesLoadingMatch(t *testing.T) {
	const (
		host  = noxflags.GameHost
		arena = noxflags.GameModeArena
		ctf   = noxflags.GameModeCTF
		ball  = noxflags.GameModeFlagBall
		teams = noxflags.GameplayUseTeams
	)
	const (
		startText = "시작 지점이 없습니다."
		flagText  = "깃발이 부족합니다."
		ballText  = "공의 시작 지점이 없습니다."
	)
	oldServer := noxServer
	t.Cleanup(func() { noxServer = oldServer })
	catalog := struct {
		Entries []strman.Entry `json:"entries"`
	}{[]strman.Entry{
		{ID: "server.c:StartingPositionError", Vals: []strman.Variant{{Str: startText}, {Str: startText}}},
		{ID: "server.c:FlagCountError", Vals: []strman.Variant{{Str: flagText}, {Str: flagText}}},
		{ID: "server.c:BallStartCountError", Vals: []strman.Variant{{Str: ballText}, {Str: ballText}}},
	}}
	data, err := json.Marshal(catalog)
	if err != nil {
		t.Fatal(err)
	}
	catalogFile := filepath.Join(t.TempDir(), "map-errors.json")
	if err := os.WriteFile(catalogFile, data, 0o600); err != nil {
		t.Fatal(err)
	}
	recipients := []ntype.PlayerInd{4, 11, server.HostPlayerIndex}
	newMatch := func(t *testing.T) *Server {
		t.Helper()
		sm := strman.New()
		if err := sm.ReadJSON(catalogFile); err != nil {
			t.Fatal(err)
		}
		match := &Server{Server: server.New(nil, nil, sm)}
		t.Cleanup(match.Server.Close)
		match.NetList.Init()
		t.Cleanup(match.NetList.Free)
		for _, index := range recipients {
			player := match.Players.ResetInd(index)
			player.Active, player.PlayerInd = 1, byte(index)
			player.PlayerUnit = &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(&server.PlayerUpdateData{Player: player})}
		}
		match.mapPlayerStartType_74E738 = 7
		match.mapGameBallStartType_74E73C = 9
		match.Teams.Arr[1].Score = 42
		match.Rand.Logic.Reset(11)
		return match
	}
	for _, test := range []struct {
		name                      string
		activeMode, loadingMode   noxflags.GameFlag
		activeTeams, loadingTeams noxflags.GameplayFlag
		start, ballStart          bool
		flagCount                 int
		wantError, wantText       string
		resetScore, sendReset     bool
	}{
		{name: "Arena accepts a map without flags", activeMode: host | ctf, loadingMode: host | arena, activeTeams: teams, start: true},
		{name: "CTF requires flags", activeMode: host | arena, loadingMode: host | ctf, start: true, flagCount: 1,
			wantError: "invalid flag starting position(s)", wantText: flagText},
		{name: "FlagBall requires a ball start", activeMode: host | ctf, loadingMode: host | ball, start: true, flagCount: 2,
			wantError: "invalid ball starting position(s)", wantText: ballText},
		{name: "missing player start is reported first", activeMode: host | arena, loadingMode: host | ball,
			wantError: "cannot find player starting position", wantText: startText},
		{name: "loading host resets and reports its scores", activeMode: arena, loadingMode: host | ball, activeTeams: teams,
			loadingTeams: teams, start: true, flagCount: 2, ballStart: true, resetScore: true, sendReset: true},
		{name: "loading client resets clan scores locally", activeMode: host | arena, loadingMode: arena | noxflags.GameClanLadder,
			activeTeams: teams, start: true, resetScore: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			active, loading := newMatch(t), newMatch(t)
			noxServer = active
			active.GameFlags.Flags_5D53A4, active.GameFlags.GameplayFlags_654D60 = test.activeMode, test.activeTeams
			loading.GameFlags.Flags_5D53A4, loading.GameFlags.GameplayFlags_654D60 = test.loadingMode, test.loadingTeams
			defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
			var head *server.Object
			for range test.flagCount {
				head = &server.Object{ObjClass: object.ClassFlag, ObjNext: head}
			}
			if test.ballStart {
				head = &server.Object{TypeInd: 9, ObjNext: head}
			}
			if test.start {
				head = &server.Object{TypeInd: 7, ObjNext: head}
			}
			loading.Objs.SetObjects(head)
			var reports int
			loading.NetSendPacketXxx = func(recipient int, packet []byte, related *server.Object, remove, sequence int) int {
				reports++
				if recipient != 0x9f || !bytes.Equal(packet, []byte{0xc4, 0x09}) || related != nil ||
					remove != 1 || sequence != 1 || loading.Teams.Arr[1].Score != 0 {
					t.Errorf("team reset packet %x to %d after setting score %d", packet, recipient, loading.Teams.Arr[1].Score)
				}
				return 1
			}
			active.NetSendPacketXxx = func(int, []byte, *server.Object, int, int) int {
				t.Error("map validation sent a score through the active match")
				return 0
			}
			var description string
			if err := loading.validateMapStarts_4D1B8F(); err != nil {
				description = err.Error()
			}
			if description != test.wantError {
				t.Errorf("validation = %q, want %q", description, test.wantError)
			}
			wantScore := int32(42)
			if test.resetScore {
				wantScore = 0
			}
			if loading.Teams.Arr[1].Score != wantScore || active.Teams.Arr[1].Score != 42 || (reports == 1) != test.sendReset || reports > 1 {
				t.Errorf("loading score %d, active score %d, reset packets %d", loading.Teams.Arr[1].Score, active.Teams.Arr[1].Score, reports)
			}
			var want []byte
			wantRNG := 11
			if test.wantText != "" {
				words := append(utf16.Encode([]rune(test.wantText)), 0)
				want = []byte{byte(netmsg.MSG_TEXT_MESSAGE), 0, 0, 4, 0, 0, 0, 0, byte(len(words)), 0, 0}
				for _, word := range words {
					want = binary.LittleEndian.AppendUint16(want, word)
				}
				wantRNG++
			}
			if loading.Rand.Logic.Index() != wantRNG || active.Rand.Logic.Index() != 11 {
				t.Errorf("localization RNG = %v/%v, want %d/11", loading.Rand.Logic.Index(), active.Rand.Logic.Index(), wantRNG)
			}
			for _, index := range recipients {
				if got := loading.NetList.CopyPacketsA(index, netlist.Kind1); !bytes.Equal(got, want) {
					t.Errorf("loading slot %d received %x, want %x", index, got, want)
				}
				if got := active.NetList.CopyPacketsA(index, netlist.Kind1); len(got) != 0 {
					t.Errorf("active slot %d received %x", index, got)
				}
			}
		})
	}
}
