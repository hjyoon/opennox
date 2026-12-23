package opennox

import (
	"bytes"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	noxflags "github.com/opennox/opennox/v1/common/flags"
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
