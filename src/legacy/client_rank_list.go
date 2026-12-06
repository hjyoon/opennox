package legacy

import (
	"math"
	"runtime"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	rankPlayerRowsOffset_6DD078      = 0x6DD078 - rankStateBase
	rankTeamRowsOffset_6DDC78        = 0x6DDC78 - rankStateBase
	rankTeamCountOffset_6DE7D8       = 0x6DE7D8 - rankStateBase
	rankPlayerCountOffset_6DE7D9     = 0x6DE7D9 - rankStateBase
	rankCompetitorCountOffset_6DE7DA = 0x6DE7DA - rankStateBase
	rankPlayerRowSizePE32            = 0x50
	rankTeamRowSizePE32              = 0x38
)

// clientRankPlayerRow is the fixed PE32 row populated by all three rank modes.
type clientRankPlayerRow struct {
	DisplayName     [26]uint16 // +0x00. 0046DF63 selects the destination for the player name.
	TeamID          int32      // +0x34. 0046DFEA stores the resolved team or -1.
	PlayerClass     byte       // +0x38. 0046DF9C copies the player's class byte.
	_               [3]byte
	NetCode         uint32 // +0x3C. 0046DEE8 writes the full player network code.
	Score           uint32 // +0x40. 0046DF18 stores deaths in Elimination. Other views store lessons or ladder rank.
	LatencyMillis   uint32 // +0x44. 0046DF2F zero-extends the player's latency word.
	ObjectiveMarker uint32 // +0x48. 0046DF57 stores the crown, flag or ball marker.
	StatusFlags     uint32 // +0x4C. 0046DF42 copies the player status DWORD.
}

type clientRankTeamRow struct {
	DisplayName   [22]uint16 // +0x00. 0046E5C5 selects the destination for the team name.
	ID            uint32     // +0x2C. 0046E5B6 stores the zero-extended team ID.
	Score         int32      // +0x30. 0046E5AD stores the signed team score.
	MaterialColor byte       // +0x34. 0046E5BF stores the team material byte.
	_             [3]byte
}

func clientRankPlayerAt(index byte) *clientRankPlayerRow {
	return memmap.PtrT[clientRankPlayerRow](rankStateBase, rankPlayerRowsOffset_6DD078+rankPlayerRowSizePE32*uintptr(index))
}

func clientRankTeamAt(index byte) *clientRankTeamRow {
	return memmap.PtrT[clientRankTeamRow](rankStateBase, rankTeamRowsOffset_6DDC78+rankTeamRowSizePE32*uintptr(index))
}

// GAME.EXE 0046DB80 (PE32 file offset 0x6DB80) clears the column list widgets.
func clearRankListRows_46DB80() int32 {
	var lastResponse int32
	for page := range rankPageCount {
		for column := range rankColumnCount {
			if window := clientRankWindow(rankColumnWindowOffset(page, column)); window != nil {
				lastResponse = int32(gui.EventRespInt(window.DispatchWindowMessage(gui.AsWindowEvent(16399, 1, 0))))
			}
		}
	}
	return lastResponse
}

func appendRankListRow_46DC00(win *gui.Window, color byte, text *uint16) int32 {
	if win == nil || text == nil {
		return 0
	}
	clientRankDispatchRow(win, 16397, text, color)
	return 1
}

func refreshClientRankRows_46DCC0() *byte {
	switch {
	case activeRankView_6DE7DC == RankViewLadder:
		refreshRankLadder_46E210()
	case noxflags.HasGame(noxflags.GameModeElimination):
		refreshRankElimination_46DCF0()
	default:
		return refreshRankLessons_46E4E0()
	}
	return nil
}

// GAME.EXE 0046DCF0 (PE32 file offset 0x6DCF0) ranks by the lowest death count.
func refreshRankElimination_46DCF0() {
	playerCount := clientRankPlayerCount()
	clientRankStoreTeams(true)
	clientRankStorePlayers(clientRankElimination, playerCount)
}

// GAME.EXE 0046E210 (PE32 file offset 0x6E210) ranks the unsigned Westwood ladder words.
func refreshRankLadder_46E210() {
	clientRankStorePlayers(clientRankLadder, clientRankPlayerCount())
}

// GAME.EXE 0046E080 (PE32 file offset 0x6E080) selects the objective the player holds.
func rankObjectiveMarker_46E080(player *server.Player) int32 {
	if player == nil {
		return 0
	}
	netCode := player.NetCodeVal
	switch {
	case noxflags.HasGame(noxflags.GameModeCTF):
		if netCode == uint32(memmap.Uint16(0x5D4594, rankFlagCarriersOffset_6DE7E4)) {
			return 2
		}
		if netCode == uint32(memmap.Uint16(0x5D4594, rankFlagCarriersOffset_6DE7E4+2)) {
			return 3
		}
	case noxflags.HasGame(noxflags.GameModeFlagBall):
		if netCode == uint32(memmap.Uint16(0x5D4594, rankBallCarrierOffset_6DE7E8)) {
			return 4
		}
	case noxflags.HasGame(noxflags.GameModeKOTR):
		drawable := GetClient().Cli().Objs.ByNetCodeDynamic(int(int32(netCode)))
		if drawable != nil && drawable.HasEnchant(30) {
			return 1
		}
	}
	return 0
}

func rankTableIncludesTeam_46E130(id int32) int32 {
	for i := range memmap.Uint8(rankStateBase, rankTeamCountOffset_6DE7D8) {
		if clientRankTeamAt(i).ID == uint32(id) {
			return 1
		}
	}
	return 0
}

// GAME.EXE 0046E170 (PE32 file offset 0x6E170) trims the name to the column width.
func clipRankNameToColumn_46E170(name []uint16) *uint16 {
	columnWidth := memmap.Int32(rankStateBase, rankColumnWidthsOffset_6DD018)
	if len(name) == 0 || columnWidth == 0 {
		return nil
	}
	nameWidth := clientRankTextWidth(&name[0], 0)
	const nameMargin = 10 // GAME.EXE 0046E198 and 0046E1C8.
	for length := alloc.StrLenS(name); length > 0 && nameWidth+nameMargin > columnWidth; {
		length--
		name[length] = 0
		nameWidth = clientRankTextWidth(&name[0], 0)
	}
	return &name[0]
}

func rankTableIncludesPlayer_46E1E0(code int32) int32 {
	for i := range memmap.Uint8(rankStateBase, rankPlayerCountOffset_6DE7D9) {
		if clientRankPlayerAt(i).NetCode == uint32(code) {
			return 1
		}
	}
	return 0
}

func refreshRankLessons_46E4E0() *byte {
	playerCount := clientRankPlayerCount()
	clientRankStoreTeams(false)
	clientRankStorePlayers(clientRankLessons, playerCount)
	return nil
}

func clientRankPlayerCount() int {
	count := GetServer().S().Players.Count()
	if count != 0 && noxflags.HasGame(noxflags.GameHost) && noxflags.HasEngine(noxflags.EngineNoRendering) {
		count--
	}
	return count
}

func clientRankTeamID(code uint32) int32 {
	membership := teamObjectByNetCode418C80(code)
	if membership != nil && membership.Has() {
		if team := GetServer().S().Teams.ByID(membership.ID); team != nil {
			return int32(team.ID())
		}
	}
	return -1
}

func clientRankStorePlayer(row *clientRankPlayerRow, player *server.Player, score uint32) {
	row.TeamID = clientRankTeamID(player.NetCodeVal)
	row.PlayerClass = byte(player.PlayerClass())
	row.NetCode, row.Score = player.NetCodeVal, score
	row.LatencyMillis = uint32(player.ClientLatency())
	row.ObjectiveMarker = uint32(rankObjectiveMarker_46E080(player))
	row.StatusFlags = player.StatusFlags
	alloc.StrCopyZero16S(row.DisplayName[:], player.NameFinal[:])
	clipRankNameToColumn_46E170(row.DisplayName[:])
}

func clientRankStoreTeams(ascending bool) {
	teams := &GetServer().S().Teams
	limit := teams.Count()
	count := memmap.PtrUint8(rankStateBase, rankTeamCountOffset_6DE7D8)
	*count = 0
	previous, boundary := clientRankBounds(ascending, math.MinInt32, math.MaxInt32)
	for int(*count) < limit {
		var next *server.Team
		nextScore := boundary
		for team := teams.First(); team != nil; team = teams.Next(team) {
			score := int64(team.Score)
			if rankTableIncludesTeam_46E130(int32(team.ID())) == 0 && clientRankScoreInRange(ascending, score, previous, nextScore) {
				next, nextScore = team, score
			}
		}
		if next == nil {
			break
		}
		row := clientRankTeamAt(*count)
		row.ID, row.Score, row.MaterialColor = uint32(next.ID()), next.Score, byte(next.ColorInd)
		alloc.StrCopyZero16P(row.DisplayName[:], next.NameUTF16())
		clipRankNameToColumn_46E170(row.DisplayName[:])
		(*count)++
		previous = nextScore
	}
}

type clientRankMode byte

const (
	clientRankLessons clientRankMode = iota
	clientRankElimination
	clientRankLadder
	rankObserverPenalty = 0xffff
	rankUnrankedLadder  = 0x08000000
	rankObserverLadder  = 0x80000000
)

func clientRankObserver(player *server.Player) bool {
	return player.StatusFlags&server.PlayerStatusObserver != 0 && player.StatusFlags&server.PlayerStatusEliminated == 0
}

func (mode clientRankMode) adjust(player *server.Player, entering bool) {
	switch mode {
	case clientRankLadder:
		if clientRankObserver(player) {
			if entering {
				player.WOLLadderRankWord |= rankObserverLadder
			} else {
				player.WOLLadderRankWord &^= rankObserverLadder
			}
		} else if entering && player.WOLLadderRankWord == 0 {
			player.WOLLadderRankWord = rankUnrankedLadder
		} else if !entering && player.WOLLadderRankWord == rankUnrankedLadder {
			player.WOLLadderRankWord = 0
		}
	case clientRankElimination:
		if clientRankObserver(player) {
			if entering {
				player.DeathCount += rankObserverPenalty
			} else {
				player.DeathCount -= rankObserverPenalty
			}
		}
	case clientRankLessons:
		if clientRankObserver(player) {
			if entering {
				player.Score -= rankObserverPenalty
			} else {
				player.Score += rankObserverPenalty
			}
		}
	}
}

func (mode clientRankMode) sortScore(player *server.Player) int64 {
	switch mode {
	case clientRankLadder:
		return int64(player.WOLLadderRankWord)
	case clientRankElimination:
		return int64(int32(player.DeathCount))
	default:
		return int64(player.Score)
	}
}

func (mode clientRankMode) displayScore(player *server.Player) (uint32, bool) {
	observer := clientRankObserver(player)
	switch mode {
	case clientRankLadder:
		score := player.WOLLadderRankWord
		if observer {
			return score + rankObserverLadder, false
		}
		if score == rankUnrankedLadder {
			return 0, false
		}
		return score, true
	case clientRankElimination:
		score := player.DeathCount
		if observer {
			score -= rankObserverPenalty
		}
		return score, !observer
	default:
		score := uint32(player.Score)
		if observer {
			score += rankObserverPenalty
		}
		return score, !observer
	}
}

func clientRankBounds(ascending bool, minimum, maximum int64) (int64, int64) {
	if ascending {
		return minimum, maximum
	}
	return maximum, minimum
}

func clientRankScoreInRange(ascending bool, score, previous, next int64) bool {
	if ascending {
		return score >= previous && score < next
	}
	return score <= previous && score > next
}

func clientRankStorePlayers(mode clientRankMode, limit int) {
	players := &GetServer().S().Players
	rows := memmap.PtrUint8(rankStateBase, rankPlayerCountOffset_6DE7D9)
	competitors := memmap.PtrUint8(rankStateBase, rankCompetitorCountOffset_6DE7DA)
	*rows, *competitors = 0, 0
	for player := players.First(); player != nil; player = players.Next(player) {
		mode.adjust(player, true)
	}
	// The original scan compares ladder ranks unsigned and the two game
	// scores signed. The strict upper/lower bound also preserves tie order.
	ascending := mode != clientRankLessons
	previous, boundary := clientRankBounds(ascending, math.MinInt32, math.MaxInt32)
	if mode == clientRankLadder {
		previous, boundary = 0, math.MaxUint32
	} else if mode == clientRankElimination {
		previous = -1
	}
	for int(*rows) < limit {
		var next *server.Player
		nextScore := boundary
		for player := players.First(); player != nil; player = players.Next(player) {
			if player.PlayerInd == server.HostPlayerIndex && noxflags.HasEngine(noxflags.EngineNoRendering) {
				continue
			}
			score := mode.sortScore(player)
			if clientRankScoreInRange(ascending, score, previous, nextScore) && rankTableIncludesPlayer_46E1E0(int32(player.NetCodeVal)) == 0 {
				next, nextScore = player, score
			}
		}
		if next == nil {
			break
		}
		score, counted := mode.displayScore(next)
		if counted {
			(*competitors)++
		}
		clientRankStorePlayer(clientRankPlayerAt(*rows), next, score)
		(*rows)++
		previous = nextScore
	}
	for player := players.First(); player != nil; player = players.Next(player) {
		mode.adjust(player, false)
	}
}

func clientRankDispatchRow(win *gui.Window, event int, text *uint16, color byte) uintptr {
	if win == nil {
		return 0
	}
	resp := win.DispatchWindowMessage(gui.AsWindowPointerEvent(event, unsafe.Pointer(text), uintptr(color)))
	runtime.KeepAlive(text)
	if resp == nil {
		return 0
	}
	return resp.EventRespC()
}

func RefreshClientRankRows_46DCC0() {
	refreshClientRankRows_46DCC0()
}
