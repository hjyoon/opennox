package legacy

import (
	"testing"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
)

func TestClientRankPositionsUseSignedScores(t *testing.T) {
	const local = 702
	players := memmap.PtrT[[5]clientRankPlayerRow](0x5D4594, 1084132)
	teams := memmap.PtrT[[5]clientRankTeamRow](0x5D4594, 1087204)
	playerCount := memmap.PtrUint8(0x5D4594, 1090117)
	teamCount := memmap.PtrUint8(0x5D4594, 1090116)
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
		if got := clientRankLocalPosition(); got != tc.want {
			t.Errorf("mode %v player rank = %d, want %d", tc.mode, got, tc.want)
		}
		if got := clientRankTeamPosition(-2); got != tc.want {
			t.Errorf("mode %v team rank = %d, want %d", tc.mode, got, tc.want)
		}
	}
}
