package legacy

import (
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
	"math"
	"runtime"
	"unsafe"
)

// These fixed-size rows are also read by the legacy rank widget.
type clientRankPlayerRow struct {
	Name      [26]uint16
	TeamID    int32
	Class     byte
	_         [3]byte
	NetCode   uint32
	Score     uint32
	Ping      uint32
	Objective uint32
	Status    uint32
}

type clientRankTeamRow struct {
	Name  [22]uint16
	ID    uint32
	Score int32
	Color byte
	_     [3]byte
}

func clientRankPlayerAt(index byte) *clientRankPlayerRow {
	return memmap.PtrT[clientRankPlayerRow](0x5D4594, 1084132+80*uintptr(index))
}

func clientRankTeamAt(index byte) *clientRankTeamRow {
	return memmap.PtrT[clientRankTeamRow](0x5D4594, 1087204+56*uintptr(index))
}

func clientRankClearRows() int32 {
	var result int32

	for page := 0; page < 2; page++ {
		for offset := 1090060; offset <= 1090092; offset += 8 {
			if win := clientRankWindow(offset + 4*page); win != nil {
				result = int32(gui.EventRespInt(win.DispatchWindowMessage(gui.AsWindowEvent(16399, 1, 0))))
			}
		}
	}
	return result
}

func clientRankAddRow(win *gui.Window, color byte, text *uint16) int32 {
	if win == nil || text == nil {
		return 0
	}
	clientRankDispatchRow(win, 16397, text, color)
	return 1
}

func refreshClientRankRows_46DCC0() *byte {
	*memmap.PtrUint8(0x5D4594, 1090117) = 0
	*memmap.PtrUint8(0x5D4594, 1090118) = 0
	count := clientRankPlayerCount()
	switch {
	case clientRankViewMode == 5:
		clientRankStorePlayers(clientRankLadder, count)
	case noxflags.HasGame(noxflags.GameModeElimination):
		clientRankStoreTeams(true)
		clientRankStorePlayers(clientRankElimination, count)
	default:
		return clientRankUpdateLessons()
	}
	return nil
}

func clientRankObjective(player *server.Player) int32 {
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

func clientRankHasTeam(id int32) int32 {
	for i := range memmap.Uint8(0x5D4594, 1090116) {
		if clientRankTeamAt(i).ID == uint32(id) {
			return 1
		}
	}
	return 0
}

func clientRankClipName(name *uint16) *uint16 {
	limit := memmap.Int32(0x5D4594, 1084036)
	if name == nil || limit == 0 {
		return nil
	}
	width := clientRankTextWidth(name, 0)
	if width == 0 {
		return nil
	}
	chars := unsafe.Slice(name, alloc.StrLen(name))
	for length := len(chars); length > 0 && int32(width)+5 > limit; {
		length--
		chars[length] = 0
		width = clientRankTextWidth(name, 0)
	}
	return (*uint16)(name)
}

func clientRankHasPlayer(code int32) int32 {
	for i := range memmap.Uint8(0x5D4594, 1090117) {
		if clientRankPlayerAt(i).NetCode == uint32(code) {
			return 1
		}
	}
	return 0
}

func clientRankUpdateLessons() *byte {
	clientRankStoreTeams(false)
	clientRankStorePlayers(clientRankLessons, clientRankPlayerCount())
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
	row.Class = byte(player.PlayerClass())
	row.NetCode, row.Score = player.NetCodeVal, score
	row.Ping = uint32(player.ClientLatency())
	row.Objective = uint32(clientRankObjective(player))
	row.Status = player.StatusFlags
	alloc.StrCopyZero16S(row.Name[:], player.NameFinal[:])
	clientRankClipName((*uint16)(&row.Name[0]))
}

func clientRankStoreTeams(ascending bool) {
	teams := &GetServer().S().Teams
	limit := teams.Count()
	count := memmap.PtrUint8(0x5D4594, 1090116)
	*count = 0
	previous, boundary := clientRankBounds(ascending, math.MinInt32, math.MaxInt32)
	for int(*count) < limit {
		var next *server.Team
		nextScore := boundary
		for team := teams.First(); team != nil; team = teams.Next(team) {
			score := int64(team.Lessons)
			if clientRankHasTeam(int32(team.ID())) == 0 && clientRankScoreInRange(ascending, score, previous, nextScore) {
				next, nextScore = team, score
			}
		}
		if next == nil {
			break
		}
		row := clientRankTeamAt(*count)
		row.ID, row.Score, row.Color = uint32(next.ID()), next.Lessons, byte(next.ColorInd)
		alloc.StrCopyZero16P(row.Name[:], (*uint16)(next.C()))
		clientRankClipName((*uint16)(&row.Name[0]))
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
	return player.StatusFlags&1 != 0 && player.StatusFlags&0x20 == 0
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
				player.Lessons -= rankObserverPenalty
			} else {
				player.Lessons += rankObserverPenalty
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
		return int64(player.Lessons)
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
		score := uint32(player.Lessons)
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
	rows := memmap.PtrUint8(0x5D4594, 1090117)
	playing := memmap.PtrUint8(0x5D4594, 1090118)
	for int(*rows) < limit {
		var next *server.Player
		nextScore := boundary
		for player := players.First(); player != nil; player = players.Next(player) {
			if player.PlayerInd == server.HostPlayerIndex && noxflags.HasEngine(noxflags.EngineNoRendering) {
				continue
			}
			score := mode.sortScore(player)
			if clientRankScoreInRange(ascending, score, previous, nextScore) && clientRankHasPlayer(int32(player.NetCodeVal)) == 0 {
				next, nextScore = player, score
			}
		}
		if next == nil {
			break
		}
		score, counted := mode.displayScore(next)
		if counted {
			(*playing)++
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
