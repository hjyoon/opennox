package legacy

import (
	"bytes"
	"image"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/strman"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestClientRankNativeOrderAndScoreRestoration(t *testing.T) {
	world := server.NewHigh(nil, console.NewMultiPrinter(), strman.New())
	t.Cleanup(world.Close)
	oldGetServer := GetServer
	GetServer = func() Server { return clientInformTestServer{core: world} }
	t.Cleanup(func() { GetServer = oldGetServer })
	flags, engine := noxflags.GetGame(), noxflags.GetEngine()
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost | noxflags.GameModeCoopTeam)
	noxflags.ResetEngine()
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(flags)
		noxflags.ResetEngine()
		noxflags.SetEngine(engine)
	})
	width := memmap.PtrInt32(rankStateBase, rankColumnWidthsOffset_6DD018)
	oldWidth := *width
	*width = 0
	t.Cleanup(func() { *width = oldWidth })
	for _, region := range [][]byte{
		memmap.Slice(rankStateBase, rankPlayerRowsOffset_6DD078)[:4*80],
		memmap.Slice(rankStateBase, rankTeamRowsOffset_6DDC78)[:2*56],
		memmap.Slice(rankStateBase, rankTeamCountOffset_6DE7D8)[:3],
	} {
		old := bytes.Clone(region)
		t.Cleanup(func() { copy(region, old) })
	}
	if unsafe.Sizeof(clientRankPlayerRow{}) != 80 || unsafe.Offsetof(clientRankPlayerRow{}.StatusFlags) != 76 ||
		unsafe.Sizeof(clientRankTeamRow{}) != 56 || unsafe.Offsetof(clientRankTeamRow{}.ID) != 44 {
		t.Fatal("rank rows differ from the stock widget layout")
	}
	input := []struct {
		lessons int32
		deaths  uint32
		ladder  uint32
		status  uint32
	}{
		{5, 3, 0, 0},
		{5, 2, 7, 0},
		{30, 0, 1, 0x01},
		{-2, 1, 5, 0x21},
	}
	var players []*server.Player
	for i, entry := range input {
		player := world.Players.NewRaw(101 + i)
		player.Score, player.DeathCount, player.WOLLadderRankWord, player.StatusFlags = entry.lessons, entry.deaths, entry.ladder, entry.status
		player.SetName("Håna")
		players = append(players, player)
	}
	alpha, beta := world.Teams.Create(5), world.Teams.Create(7)
	alpha.Score, beta.Score = 10, -2
	alpha.SetNameAndMode_418800("Alpha", 0)
	beta.SetNameAndMode_418800("Beta", 0)

	cases := []struct {
		name    string
		mode    clientRankMode
		order   [4]byte
		display [4]int32
		playing byte
	}{
		{"lessons", clientRankLessons, [4]byte{0, 1, 3, 2}, [4]int32{5, 5, -2, 30}, 3},
		{"elimination", clientRankElimination, [4]byte{3, 1, 0, 2}, [4]int32{1, 2, 3, 0}, 3},
		{"ladder", clientRankLadder, [4]byte{3, 1, 0, 2}, [4]int32{5, 7, 0, 1}, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			*memmap.PtrUint8(rankStateBase, rankPlayerCountOffset_6DE7D9) = 0
			*memmap.PtrUint8(rankStateBase, rankCompetitorCountOffset_6DE7DA) = 0
			clientRankStorePlayers(tc.mode, clientRankPlayerCount())
			if rows, playing := memmap.Uint8(rankStateBase, rankPlayerCountOffset_6DE7D9), memmap.Uint8(rankStateBase, rankCompetitorCountOffset_6DE7DA); rows != 4 || playing != tc.playing {
				t.Fatalf("row count %d, playing %d, want 4 and %d", rows, playing, tc.playing)
			}
			for i, who := range tc.order {
				row := clientRankPlayerAt(byte(i))
				if row.NetCode != players[who].NetCodeVal || int32(row.Score) != tc.display[i] || row.TeamID != -1 ||
					row.StatusFlags != input[who].status || alloc.GoString16S(row.DisplayName[:]) != "Håna" {
					t.Fatalf("row %d = %+v, want player %d and score %d", i, *row, players[who].NetCodeVal, tc.display[i])
				}
			}
			for i, player := range players {
				entry := input[i]
				if player.Score != entry.lessons || player.DeathCount != entry.deaths || player.WOLLadderRankWord != entry.ladder {
					t.Fatalf("player %d scores changed to %d/%d/%d", i, player.Score, player.DeathCount, player.WOLLadderRankWord)
				}
			}
		})
	}
	for _, ascending := range []bool{false, true} {
		clientRankStoreTeams(ascending)
		first, second := alpha, beta
		if ascending {
			first, second = beta, alpha
		}
		if count := memmap.Uint8(rankStateBase, rankTeamCountOffset_6DE7D8); count != 2 {
			t.Fatalf("team rows = %d", count)
		}
		for i, team := range []*server.Team{first, second} {
			row := clientRankTeamAt(byte(i))
			if row.ID != uint32(team.ID()) || row.Score != team.Score ||
				row.MaterialColor != byte(team.ColorInd) || alloc.GoString16S(row.DisplayName[:]) != team.Name() {
				t.Fatalf("team row %d = %+v, want %s and score %d", i, *row, team.Name(), team.Score)
			}
		}
	}
}

type rankNameTestClient struct{ Client }

func (rankNameTestClient) R2() Render2 { return rankNameTestRender{} }

type rankNameTestRender struct{ Render2 }

func (rankNameTestRender) GetFonts() *noxrender.RenderFonts { return new(noxrender.RenderFonts) }

const rankTestGlyphWidth = 7

func (rankNameTestRender) GetStringSizeWrapped(_ font.Face, text string, _ int) image.Point {
	return image.Pt(rankTestGlyphWidth*len(text), 11)
}

func TestClientRankNameReservesOriginalColumnMargin(t *testing.T) {
	oldGetClient := GetClient
	GetClient = func() Client { return rankNameTestClient{} }
	columnWidth := memmap.PtrInt32(rankStateBase, rankColumnWidthsOffset_6DD018)
	oldWidth := *columnWidth
	t.Cleanup(func() {
		GetClient = oldGetClient
		*columnWidth = oldWidth
	})
	*columnWidth = 6*rankTestGlyphWidth + 5
	var name [16]uint16
	alloc.StrCopyZero16(name[:], "ABCDEF")
	if got := alloc.GoString16(clipRankNameToColumn_46E170(name[:])); got != "ABCDE" {
		t.Fatalf("name at width %d = %q, want ABCDE", *columnWidth, got)
	}
}
