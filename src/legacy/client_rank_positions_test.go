package legacy

import (
	"bytes"
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func TestClientRankPositionsUseSignedScores(t *testing.T) {
	const local = 702
	players := memmap.PtrT[[5]clientRankPlayerRow](rankStateBase, rankPlayerRowsOffset_6DD078)
	teams := memmap.PtrT[[5]clientRankTeamRow](rankStateBase, rankTeamRowsOffset_6DDC78)
	playerCount := memmap.PtrUint8(rankStateBase, rankPlayerCountOffset_6DE7D9)
	teamCount := memmap.PtrUint8(rankStateBase, rankTeamCountOffset_6DE7D8)
	oldPlayers, oldTeams, oldPlayerCount, oldTeamCount := *players, *teams, *playerCount, *teamCount
	oldCode, oldGame := ClientPlayerNetCode(), noxflags.GetGame()
	t.Cleanup(func() {
		*players, *teams, *playerCount, *teamCount = oldPlayers, oldTeams, oldPlayerCount, oldTeamCount
		ClientSetPlayerNetCode(oldCode)
		noxflags.ResetGame()
		noxflags.SetGame(oldGame)
	})

	scores := [...]int32{6, 0, -2, -2, -7}
	*playerCount, *teamCount = byte(len(scores)), byte(len(scores))
	ClientSetPlayerNetCode(local)
	for i, score := range scores {
		players[i].NetCode, players[i].Score = uint32(700+i), uint32(score)
		teams[i].Score = score
	}
	for _, tc := range []struct {
		mode noxflags.GameFlag
		want byte
	}{
		{noxflags.GameModeArena, 3},
		{noxflags.GameModeElimination, 2},
	} {
		noxflags.ResetGame()
		noxflags.SetGame(tc.mode)
		if got := localPlayerRankPlace_46FEE0(); got != tc.want {
			t.Errorf("mode %v player rank = %d, want %d", tc.mode, got, tc.want)
		}
		if got := teamRankPlaceForScore_46FF70(-2); got != tc.want {
			t.Errorf("mode %v team rank = %d, want %d", tc.mode, got, tc.want)
		}
	}
}

func TestRankPageInputPreservesColumnFlags(t *testing.T) {
	handles.InitHigh()
	ui := gui.NewHigh(nil)
	t.Cleanup(ui.DestroyAll)
	oldWindows := clientRankWindows
	t.Cleanup(func() { clientRankWindows = oldWindows })

	var columns [rankPageCount]*gui.Window
	for page := range columns {
		pageWindow := ui.NewWindowRaw(nil, 0, 0, 0, 80, 80, nil)
		clientRankStoreWindow(rankFirstPageWindowOffset_6DE798+page*rankWindowSlotSizePE32, pageWindow)
		columns[page] = ui.NewWindowRaw(pageWindow, gui.StatusHidden, 0, 0, 80, 80, nil)
	}
	columns[1].Flags |= gui.StatusEnabled
	columnFlags := [rankPageCount]gui.StatusFlags{columns[0].Flags, columns[1].Flags}

	for _, enabled := range []bool{true, false} {
		SetRankPageInputEnabled_4704D1(enabled)
		for page, column := range columns {
			if got := column.Parent().Flags.Has(gui.StatusEnabled); got != enabled {
				t.Errorf("page %d enabled = %t, want %t", page, got, enabled)
			}
			if got := column.Flags; got != columnFlags[page] {
				t.Errorf("column flags on page %d = %v, want %v", page, got, columnFlags[page])
			}
		}
	}
}

func TestRankWestwoodAccountColumn(t *testing.T) {
	handles.InitHigh()
	ui := gui.NewHigh(nil)
	t.Cleanup(ui.DestroyAll)
	world := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(world.Close)
	oldClient, oldServer, oldMode := GetClient, GetServer, activeRankView_6DE7DC
	oldWindows, oldInternet := clientRankWindows, InternetGameFlag_85B7B0()
	widths := memmap.PtrT[[rankColumnCount]int32](rankStateBase, rankColumnWidthsOffset_6DD018)
	scratch := memmap.PtrT[[512]uint16](rankStateBase, rankFormattedCellOffset_6DE37C)
	oldWidths, oldScratch := *widths, *scratch
	t.Cleanup(func() {
		GetClient, GetServer, activeRankView_6DE7DC = oldClient, oldServer, oldMode
		clientRankWindows, *widths, *scratch = oldWindows, oldWidths, oldScratch
		SetInternetGameFlag_85B7B0(oldInternet)
	})
	GetClient = func() Client { return rankNameTestClient{} }
	GetServer = func() Server { return clientInformTestServer{core: world} }
	clientRankWindows = [len(clientRankWindows)]*gui.Window{}
	activeRankView_6DE7DC = RankViewLadder
	const code = 0x1234
	player := world.Players.NewRaw(code)
	row := clientRankPlayerRow{NetCode: code, TeamID: -1, Score: 1}
	for page := range rankPageCount {
		win := ui.NewWindowRaw(nil, 0, 0, 0, 100, 80, nil)
		var lines []string
		win.SetMessageProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
			if event.EventCode() == gui.EventListAddText {
				ptr, _ := event.EventArgsC()
				lines = append(lines, alloc.GoString16((*uint16)(alloc.PointerFromNativeWord(ptr))))
			}
			return nil
		})
		clientRankStoreWindow(rankColumnWindowOffset(page, 1), win)
		SetInternetGameFlag_85B7B0(page)
		world.Announce = page == 0
		const wantWidth = 11*rankTestGlyphWidth + 14
		if got := clientRankMeasureColumns()[1]; got != wantWidth {
			t.Fatalf("account column width %d, want %d", got, wantWidth)
		}
		for i, name := range []string{"probe00ff", "Alice", "Bob"} {
			player.SetWOLLoginName(name)
			clientRankDisplayPlayer_46F46E(0, page, &row)
			if len(lines) != i+1 || lines[i] != "("+name+")" {
				t.Fatalf("page %d, account %q: rows %q", page, name, lines)
			}
		}
	}
}

func TestRankColumnsUseSignedInsertionRowAndLiveView_46F3CB(t *testing.T) {
	handles.InitHigh()
	ui := gui.NewHigh(nil)
	t.Cleanup(ui.DestroyAll)
	world := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(world.Close)
	oldServer, oldWindows, oldMode := GetServer, clientRankWindows, activeRankView_6DE7DC
	GetServer = func() Server { return clientInformTestServer{core: world} }
	clientRankWindows = [len(clientRankWindows)]*gui.Window{}
	oldLocal, oldHighlight := ClientPlayerNetCode(), rankHighlightLine_5AA908
	t.Cleanup(func() {
		GetServer, clientRankWindows, activeRankView_6DE7DC = oldServer, oldWindows, oldMode
		ClientSetPlayerNetCode(oldLocal)
		rankHighlightLine_5AA908 = oldHighlight
	})
	const playerCount = rankPlayersPerPage + 1
	for _, region := range [][]byte{
		memmap.Slice(rankStateBase, rankPlayerRowsOffset_6DD078)[:playerCount*80],
		memmap.Slice(rankStateBase, rankTeamCountOffset_6DE7D8)[:2],
		memmap.Slice(rankStateBase, rankHighlightPageOffset_6DE378)[:4+1024],
	} {
		old := bytes.Clone(region)
		t.Cleanup(func() { copy(region, old) })
	}
	*memmap.PtrUint8(rankStateBase, rankTeamCountOffset_6DE7D8) = 0
	count := memmap.PtrUint8(rankStateBase, rankPlayerCountOffset_6DE7D9)
	highlightPage := memmap.PtrUint32(rankStateBase, rankHighlightPageOffset_6DE378)
	ClientSetPlayerNetCode(playerCount)
	for index := range playerCount {
		*clientRankPlayerAt(byte(index)) = clientRankPlayerRow{NetCode: uint32(index + 1), TeamID: -1}
	}

	for _, tc := range []struct {
		name      string
		leftRow   uint16
		rightRow  uint16
		onHeading func()
		wantRows  [rankPageCount]int
		wantLine  int32
	}{
		{name: "seventeenth player", leftRow: 2, wantRows: [2]int{17, 4}, wantLine: 3},
		{name: "signed insertion rows", leftRow: 0xffff, rightRow: 0xfffd, wantRows: [2]int{17, 2}, wantLine: -2},
		{name: "headings can change view and count", onHeading: func() {
			activeRankView_6DE7DC, *count = RankViewTopThree, 2
		}, wantRows: [2]int{3, 0}, wantLine: -1},
		{name: "top three limit after headings", onHeading: func() {
			activeRankView_6DE7DC = RankViewTopThree
		}, wantRows: [2]int{4, 0}, wantLine: -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			*count, activeRankView_6DE7DC = playerCount, RankViewTeamsAndPlayers
			rankHighlightLine_5AA908 = math.MaxUint32
			*highlightPage = 0
			var rows [rankPageCount]int
			for page, insertionRow := range [rankPageCount]uint16{tc.leftRow, tc.rightRow} {
				win := ui.NewWindowRaw(nil, 0, 0, 0, 80, 80, nil)
				data := &gui.ScrollListBoxData{InsertIndex: insertionRow}
				win.WidgetData = unsafe.Pointer(data)
				win.SetMessageProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					if event.EventCode() == gui.EventListAddText {
						rows[page]++
						data.InsertIndex++
						if page == 0 && rows[page] == 1 && tc.onHeading != nil {
							tc.onHeading()
						}
					}
					return nil
				})
				clientRankStoreWindow(rankColumnWindowOffset(page, 0), win)
			}
			fillClientRankColumns_46F204(0)
			if rows != tc.wantRows || int32(rankHighlightLine_5AA908) != tc.wantLine {
				t.Fatalf("rows = %v, highlight = %d, want %v at %d", rows, int32(rankHighlightLine_5AA908), tc.wantRows, tc.wantLine)
			}
			if rows[1] != 0 && *highlightPage != 1 {
				t.Fatalf("highlight page = %d, want 1", *highlightPage)
			}
		})
	}
}
