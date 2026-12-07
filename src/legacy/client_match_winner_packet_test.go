package legacy

import (
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type matchWinnerTestClient struct {
	Client
	core client.Client
}

func (c *matchWinnerTestClient) Cli() *client.Client { return &c.core }

func TestClientScorePacketsMatchWinnerReports(t *testing.T) {
	const child = "OPENNOX_TEST_CLIENT_MATCH_WINNER"
	if os.Getenv(child) != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestClientScorePacketsMatchWinnerReports$", "-test.count=1")
		cmd.Env = append(os.Environ(), child+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated client result reports: %v\n%s", err, out)
		}
		return
	}
	InitBlobData()
	world := server.NewHigh(nil, console.NewMultiPrinter(), strman.New())
	t.Cleanup(world.Close)
	frontend := &matchWinnerTestClient{}
	GetServer = func() Server { return clientInformTestServer{core: world} }
	GetClient = func() Client { return frontend }
	Nox_client_isConnected = func() bool { return true }
	const now = 1<<32 + 1901
	PlatformTicks = func() uint64 { return now }
	noxflags.SetEngine(noxflags.EngineNoRendering)
	const local = 0x1234
	ClientSetPlayerNetCode(local)
	player := world.Players.ListSlots()[3]
	*player = server.Player{Active: 1, NetCodeVal: local}
	player.SetName("전사🚀")
	team := world.Teams.Create(1)
	team.SetNameAndMode_418800("청군🚀", 0)
	localDrawable := &client.Drawable{NetCode32: local}
	frontend.core.Objs.DrawableHead_6D3DC0 = localDrawable

	path := filepath.Join(t.TempDir(), "strings.json")
	const localized = `{"lang":8,"entries":[
		{"id":"cdecode.c:TimeLimitReached","vals":[{"str":"시간 | "}]},
		{"id":"cdecode.c:DM_MaleVictory","vals":[{"str":"승리"}]},
		{"id":"cdecode.c:DM_FemaleVictory","vals":[{"str":"여전사 승리"}]},
		{"id":"cdecode.c:DM_Loss","vals":[{"str":"패배 [%s]"}]},
		{"id":"cdecode.c:DM_Tie","vals":[{"str":"데스매치 무승부"}]},
		{"id":"cdecode.c:CTF_Tie","vals":[{"str":"무승부"}]},
		{"id":"cdecode.c:CTF_Victory","vals":[{"str":"깃발 [%s]"}]},
		{"id":"cdecode.c:Team","vals":[{"str":"팀 %s"}]},
		{"id":"cdecode.c:teamformat","vals":[{"str":"구단 %s"}]},
		{"id":"cdecode.c:FB_Victory","vals":[{"str":"%s 승리"}]},
		{"id":"cdecode.c:TeamWon","vals":[{"str":"우리 팀 승리"}]},
		{"id":"cdecode.c:HL_Header","vals":[{"str":"생존 | "}]},
		{"id":"cdecode.c:HL_Victory","vals":[{"str":"승자 %s"}]}
	]}`
	if err := os.WriteFile(path, []byte(localized), 0600); err != nil {
		t.Fatal(err)
	}
	if err := world.Strings().ReadJSON(path); err != nil {
		t.Fatal(err)
	}

	const oldText = "기존 메시지"
	const oldStyle = 99
	textBuffer := memmap.PtrT[[roundEndOverlayTextUnits]uint16](0x5d4594, roundEndOverlayTextOffset_69A704)
	styleSlot := memmap.PtrInt32(0x5d4594, roundEndOverlayStyleOffset_69A5C8)
	timeSlot := memmap.PtrUint64(0x5d4594, RoundEndDisplayStartTicksOffset_69A918)
	for _, tc := range []struct {
		name            string
		op              netmsg.Op
		code            uint16
		flags           noxflags.GameFlag
		frame, previous uint32
		female          byte
		localTeam       server.TeamID
		handled         bool
		text            string
		style           int32
	}{
		{"local winner", netmsg.MSG_REPORT_DEATHMATCH_WINNER, local | 0x8000, noxflags.GameModeArena, 11, 10, 0, 0, true, "시간 | 승리", 0},
		{"local female winner", netmsg.MSG_REPORT_DEATHMATCH_WINNER, local, noxflags.GameModeArena, 11, 10, 1, 0, true, "시간 | 여전사 승리", 0},
		{"newer unsigned solo frame", netmsg.MSG_REPORT_DEATHMATCH_WINNER, local, noxflags.GameModeArena, 0x80000000, 0x7fffffff, 0, 0, true, "시간 | 승리", 0},
		{"older unsigned solo frame", netmsg.MSG_REPORT_DEATHMATCH_WINNER, local, noxflags.GameModeArena, 0x7fffffff, 0x80000000, 0, 0, false, oldText, oldStyle},
		{"unsigned flag frame", netmsg.MSG_REPORT_FLAG_WINNER, 0, noxflags.GameModeCTF, 0x80000000, 0x7fffffff, 0, 0, true, "시간 | 무승부", 0},
		{"flag team winner", netmsg.MSG_REPORT_FLAG_WINNER, 1, noxflags.GameModeCTF, 11, 10, 0, 0, true, "시간 | 깃발 [청군🚀]", 1},
		{"unknown full flag team ID", netmsg.MSG_REPORT_FLAG_WINNER, 0x101, noxflags.GameModeCTF, 11, 10, 0, 0, true, "시간 | 무승부", 0},
		{"newer unsigned ball winner frame", netmsg.MSG_REPORT_FLAG_BALL_WINNER, 1, noxflags.GameModeFlagBall, 0x80000000, 0x7fffffff, 0, 0, true, "구단 청군🚀 승리", 1},
		{"older unsigned ball winner frame", netmsg.MSG_REPORT_FLAG_BALL_WINNER, 1, noxflags.GameModeFlagBall, 0x7fffffff, 0x80000000, 0, 0, false, oldText, oldStyle},
		{"unknown full ball team ID", netmsg.MSG_REPORT_FLAG_BALL_WINNER, 0x101, noxflags.GameModeFlagBall, 11, 10, 0, 0, true, "구단 (null) 승리", 1},
		{"ball membership uses low byte", netmsg.MSG_REPORT_FLAG_BALL_WINNER, 0x101, noxflags.GameModeFlagBall, 11, 10, 0, 1, true, "우리 팀 승리", 0},
		{"team deathmatch", netmsg.MSG_REPORT_DEATHMATCH_TEAM_WINNER, 1, noxflags.GameModeArena, 0x80000000, 0x7fffffff, 0, 0, true, "시간 | 패배 [팀 청군🚀]", 1},
		{"unknown full deathmatch team ID", netmsg.MSG_REPORT_DEATHMATCH_TEAM_WINNER, 0x101, noxflags.GameModeArena, 11, 10, 0, 0, true, "시간 | 데스매치 무승부", 0},
		{"team elimination", netmsg.MSG_REPORT_DEATHMATCH_TEAM_WINNER, 1, noxflags.GameModeElimination, 11, 10, 0, 0, true, "시간 | 생존 | 승자 팀 청군🚀", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			noxflags.ResetGame()
			noxflags.SetGame(tc.flags)
			player.Info().SetIsFemale(tc.female)
			world.Teams.DetachObject(&localDrawable.TeamVal)
			if tc.localTeam != 0 {
				world.Teams.AttachObject(&localDrawable.TeamVal, tc.localTeam)
			}
			SetMapChangeFrame_6F9838(tc.previous)
			alloc.StrCopy16(textBuffer[:], oldText)
			*styleSlot, *timeSlot = oldStyle, 12
			calls := 0
			ClientPlaySoundSpecial = func(id sound.ID, volume int) {
				calls++
				if id != sound.SoundGameOver || volume != 100 || noxflags.HasGame(noxflags.GameRoundEnded) {
					t.Fatalf("winner audio: id=%d volume=%d flag=%t", id, volume, noxflags.HasGame(noxflags.GameRoundEnded))
				}
			}
			packet := [8]byte{byte(tc.op), 0, 0, 1}
			binary.LittleEndian.PutUint16(packet[1:3], tc.code)
			binary.LittleEndian.PutUint32(packet[4:8], tc.frame)
			if used := Nox_xxx_netOnPacketRecvCli_48EA70_switch(0, tc.op, packet[:]); used != len(packet) {
				t.Fatalf("winner consumed %d bytes", used)
			}
			wantTime, wantCalls := uint64(12), 0
			if tc.handled {
				wantTime, wantCalls = now, 1
			}
			if text := alloc.GoString16S(textBuffer[:]); text != tc.text || *styleSlot != tc.style || *timeSlot != wantTime ||
				calls != wantCalls || noxflags.HasGame(noxflags.GameRoundEnded) != tc.handled {
				t.Fatalf("winner text=%q style=%d clock=%d sounds=%d flags=%v", text, *styleSlot, *timeSlot, calls, noxflags.GetGame())
			}
		})
	}
}

func TestEliminationResultComparesSignedDeathCounts(t *testing.T) {
	const deathLimit = 8
	const signedNegativeCount uint32 = 0x80000000
	winner := server.Player{DeathCount: signedNegativeCount}
	opponent := server.Player{DeathCount: signedNegativeCount}
	adjustPlayerRoundResultCounters(&winner, true, true, deathLimit)
	adjustPlayerRoundResultCounters(&opponent, false, true, deathLimit)
	if winner.DeathCount != signedNegativeCount || opponent.DeathCount != deathLimit {
		t.Fatalf("death counts = %#x and %#x, want %#x and %#x", winner.DeathCount, opponent.DeathCount, signedNegativeCount, deathLimit)
	}
}
