package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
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
