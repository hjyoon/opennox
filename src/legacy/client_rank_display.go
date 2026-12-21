package legacy

import (
	"fmt"
	"math"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	rankPositionTextOffset_6DDA78     = 0x6DDA78 - rankStateBase // 0046F824 selects the local rank label text.
	rankHighlightPageOffset_6DE378    = 0x6DE378 - rankStateBase // 0046FAE3 loads the page containing the local player.
	rankFormattedCellOffset_6DE37C    = 0x6DE37C - rankStateBase // UTF-16 scratch for dispatching formatted cells.
	rankLastRefreshFrameOffset_6DE7E0 = 0x6DE7E0 - rankStateBase // 0046F19F stores the sampled game frame.
	rankPlayersPerPage                = 16                       // 0046F458 and 0046F45B select the second page.
)

// GAME.EXE 0046F080 (PE32 file offset 0x6F080) refreshes and draws the current view.
func drawRankView_46F080(win *gui.Window, draw *gui.WindowData) int32 {
	if win == nil || draw == nil {
		return 0
	}
	if !noxflags.HasGame(noxflags.GameRoundEnded) && rankViewBeforeRoundEnd_5AA904 != rankViewWithoutSavedPage {
		viewBeforeCycle := int32(rankViewBeforeRoundEnd_5AA904) - 1
		if viewBeforeCycle < 0 {
			viewBeforeCycle = RankViewLadder
		}
		activeRankView_6DE7DC = uint32(viewBeforeCycle)
		CycleRankView_4703F0()
		rankViewBeforeRoundEnd_5AA904 = rankViewWithoutSavedPage
		if activeRankView_6DE7DC == RankViewClosed {
			return 1
		}
	}
	pos := win.GlobalPos()
	scoreLimit := scoreLimitForRoundResult(noxflags.HasGame(noxflags.GameHost))
	r := GetClient().R2()
	if win.GetFlags().Has(gui.StatusImage) {
		r.DrawImageAt(r.GetBag().AsImage(draw.BgImageHnd), pos)
	} else if draw.BgColorVal != clientRankTransparent {
		sz := win.Size()
		r.DrawRectFilledAlpha(pos.X, pos.Y, sz.X, sz.Y)
	}
	lastRefreshFrame := memmap.PtrUint32(rankStateBase, rankLastRefreshFrameOffset_6DE7E0)
	currentFrame := gameFrame()
	if rankRefreshPending_5AA900 != 0 || currentFrame > *lastRefreshFrame+gameFPS() {
		GetClient().Cli().GUI.ViewportMarginsDirty_973F78 = 1
		*lastRefreshFrame = currentFrame
		rankHighlightLine_5AA908 = math.MaxUint32
		clearRankListRows_46DB80()
		refreshClientRankRows_46DCC0()
		rankRefreshPending_5AA900 = 0
		fillClientRankView_46F1BC(scoreLimit)
		updateRankTimeRemaining_46FC50()
		updateRankLessonLimit_46FD80()
	}
	if int32(rankHighlightLine_5AA908) >= 0 {
		drawLocalPlayerRankMarker_46FAE0()
	}
	return 1
}

// GAME.EXE 0046F1BC (PE32 0x06F1BC) resolves the local player and team after
// refreshing the ranked rows and before building the window contents.
func fillClientRankView_46F1BC(limit int32) {
	local := uint32(ClientPlayerNetCode())
	var team *server.Team
	if member := teamObjectByNetCode418C80(local); member != nil {
		team = GetServer().S().Teams.ByID(member.ID)
	}
	player := LocalClientPlayer_853BB0()
	showRank := player != nil && !clientRankObserver(player)
	fillClientRankColumns_46F204(limit)
	updateClientRankTitleAndPosition_46F66A(team, showRank)
}

// GAME.EXE 0046F204–0046F665 (PE32 0x06F204–0x06F665) writes the team rows
// before reading the left column's insertion row for the second page.
func fillClientRankColumns_46F204(limit int32) {
	teamCount := memmap.Uint8(rankStateBase, rankTeamCountOffset_6DE7D8)
	mode := activeRankView_6DE7DC
	if teamCount != 0 && (mode == RankViewTeamsAndPlayers || mode == RankViewTeams) {
		clientRankDisplayTeams_46F224()
	}
	secondPagePadding, _ := clientRankInsertionRow(rankNameColumnWindowOffset_6DE7A0)
	playerCount := memmap.Uint8(rankStateBase, rankPlayerCountOffset_6DE7D9)
	mode = activeRankView_6DE7DC
	if playerCount != 0 && (mode == RankViewTeamsAndPlayers || mode == RankViewTopThree || mode == RankViewLadder) {
		addRankColumnHeadings_46F8F0(0, 0)
		// 0046F406 samples the mode and roster count after the heading events.
		playerCount = memmap.Uint8(rankStateBase, rankPlayerCountOffset_6DE7D9)
		if activeRankView_6DE7DC == RankViewTopThree {
			playerCount = min(playerCount, 3)
		}
		for i := range playerCount {
			if i == rankPlayersPerPage {
				addRankColumnHeadings_46F8F0(1, secondPagePadding)
			}
			clientRankDisplayPlayer_46F46E(limit, int(i)/rankPlayersPerPage, clientRankPlayerAt(i))
		}
	} else if mode == RankViewQuest {
		displayQuestRank_46FFD0()
	}
}

// GAME.EXE 0046F66A–0046F8A9 (PE32 0x06F66A–0x06F8A9) updates the title
// and the local rank or stage after the columns have been populated.
func updateClientRankTitleAndPosition_46F66A(team *server.Team, showRank bool) {
	title := clientRankStockText(147724)
	view := activeRankView_6DE7DC
	var teamPosition uint8
	switch view {
	case RankViewQuest:
		title = rankLocalizedText_40F1D0("Noxworld.c:Quest")
	case RankViewTeamsAndPlayers:
		title = rankLocalizedText_40F1D0("TeamPlayerRank")
	case RankViewTeams:
		if team != nil {
			teamPosition = uint8(teamRankPlaceForScore_46FF70(int32(team.Score)))
			showRank = true
		}
		title = rankLocalizedText_40F1D0("Teams")
	case RankViewTopThree:
		title = rankLocalizedText_40F1D0("Top3")
	case RankViewLadder:
		title = rankLocalizedText_40F1D0("WolRank")
	}
	label := memmap.PtrT[[256]uint16](rankStateBase, rankPositionTextOffset_6DDA78)
	if !noxflags.HasGame(noxflags.GameHost) || !noxflags.HasEngine(noxflags.EngineNoRendering) {
		switch view {
		case RankViewQuest, RankViewTeamsAndPlayers, RankViewTopThree, RankViewLadder:
			if activeRankView_6DE7DC == RankViewQuest {
				stage := int32(memmap.Uint32(rankStateBase, questBriefingStageOffset_69F968))
				text := alloc.GoString16(rankLocalizedText_40F1D0("Noxworld.c:Stage"))
				alloc.StrCopyZero16(label[:], fmt.Sprintf("%s %d", text, stage))
			} else {
				count := memmap.Uint8(rankStateBase, rankCompetitorCountOffset_6DE7DA)
				position := localPlayerRankPlace_46FEE0()
				text := alloc.GoString16(rankLocalizedText_40F1D0("yourrank"))
				alloc.StrCopyZero16(label[:], fmt.Sprintf("%s %d / %d", text, position, count))
			}
		case RankViewTeams:
			count := memmap.Uint8(rankStateBase, rankTeamCountOffset_6DE7D8)
			text := alloc.GoString16(rankLocalizedText_40F1D0("yourteamrank"))
			alloc.StrCopyZero16(label[:], fmt.Sprintf("%s %d / %d", text, teamPosition, count))
		}
	}
	labelWindow := clientRankWindow(playerRankLabelOffset_6DE7C8)
	if showRank {
		if labelWindow != nil && labelWindow.GetFlags().IsHidden() {
			labelWindow.Show()
		}
		clientRankSetText(labelWindow, (*uint16)(&label[0]))
	} else if labelWindow != nil && !labelWindow.GetFlags().IsHidden() {
		labelWindow.Hide()
	}
	clientRankSetText(clientRankWindow(rankTitleWindowOffset_6DE7CC), title)
}

func clientRankInsertionRow(offset int) (int32, bool) {
	if list := clientRankList(offset); list != nil {
		// 0046F3D4, 0046F517 and 0047006E sign-extend the PE32 WORD at +0x2E.
		return int32(int16(list.InsertIndex)), true
	}
	return 0, false
}

func clientRankSetText(win *gui.Window, text *uint16) uintptr {
	return clientRankDispatchRow(win, 16385, text, 0)
}

func clientRankDisplayTeams_46F224() {
	team := rankLocalizedText_40F1D0("team")
	addRankLabel_46DC60(clientRankWindow(rankNameColumnWindowOffset_6DE7A0), 9, team)
	addRankLabel_46DC60(clientRankWindow(rankMarkerColumnWindowOffset_6DE7A8), 9, clientRankStockText(146512))
	addRankLabel_46DC60(clientRankWindow(rankClassColumnWindowOffset_6DE7B0), 9, clientRankStockText(146516))
	score := rankLocalizedText_40F1D0("score")
	addRankLabel_46DC60(clientRankWindow(rankScoreColumnWindowOffset_6DE7B8), 9, score)
	addRankLabel_46DC60(clientRankWindow(rankPingColumnWindowOffset_6DE7C0), 9, clientRankStockText(146564))
	color := byte(9)
	count := memmap.PtrUint8(rankStateBase, rankTeamCountOffset_6DE7D8)
	for i := byte(0); i < *count; i++ {
		row := clientRankTeamAt(i)
		color = rankTeamRowColor_46FEB0(byte(i))
		clientRankWriteWideCell(rankNameColumnWindowOffset_6DE7A0, color, (*uint16)(&row.DisplayName[0]))
		clientRankWriteWideCell(rankMarkerColumnWindowOffset_6DE7A8, color, clientRankStockText(146576))
		clientRankWriteWideCell(rankClassColumnWindowOffset_6DE7B0, color, clientRankStockText(146580))
		clientRankWriteNumberCell(rankScoreColumnWindowOffset_6DE7B8, color, row.Score, "")
		clientRankWriteWideCell(rankPingColumnWindowOffset_6DE7C0, color, clientRankStockText(146592))
	}
	for i, offset := range [5]uintptr{146596, 146600, 146604, 146608, 146612} {
		clientRankWriteWideCell(rankNameColumnWindowOffset_6DE7A0+8*i, color, clientRankStockText(offset))
	}
}

func clientRankDisplayPlayer_46F46E(limit int32, page int, row *clientRankPlayerRow) {
	start := rankColumnWindowOffset(page, 0)
	score := int32(row.Score)
	overLimit := noxflags.HasGame(noxflags.GameModeElimination) && limit > 0 && score >= limit
	color := byte(9)
	if row.StatusFlags&server.PlayerStatusObserver == 0 || row.StatusFlags&server.PlayerStatusEliminated != 0 || overLimit {
		dim := row.StatusFlags&server.PlayerStatusEliminated != 0 || overLimit
		if row.TeamID == -1 {
			color = 3
			if dim {
				color = 2
			}
		} else {
			color = rankTeamRowColor_46FEB0(rankTeamRowIndex_46FE60(int32(row.TeamID)))
			if dim {
				color -= 2
			}
		}
	}
	if row.NetCode == uint32(ClientPlayerNetCode()) {
		line, _ := clientRankInsertionRow(start)
		rankHighlightLine_5AA908 = uint32(line)
		*memmap.PtrUint32(rankStateBase, rankHighlightPageOffset_6DE378) = uint32(page)
	}
	clientRankWriteWideCell(start, color, (*uint16)(&row.DisplayName[0]))
	clientRankWriteWideCell(start+16, color, clientRankClassName(uint32(row.PlayerClass)))
	score = int32(row.Score)
	if activeRankView_6DE7DC != RankViewLadder || score > 0 {
		clientRankWriteNumberCell(start+24, color, score, "")
	} else {
		clientRankWriteWideCell(start+24, color, clientRankStockText(146640))
	}
	clientRankWriteNumberCell(start+32, color, int32(row.LatencyMillis), "")
	if activeRankView_6DE7DC == RankViewLadder {
		if player := lookupPlayerByNetCode417040(row.NetCode); player != nil {
			buf := memmap.PtrT[[512]uint16](rankStateBase, rankFormattedCellOffset_6DE37C)
			name := player.WOLLoginNameBuf[:alloc.StrLenS(player.WOLLoginNameBuf[:])]
			buf[0] = '('
			for i, ch := range name {
				buf[i+1] = uint16(ch)
			}
			buf[len(name)+1], buf[len(name)+2] = ')', 0
			appendRankListRow_46DC00(clientRankWindow(start+8), color, (*uint16)(&buf[0]))
		}
	} else {
		var markerColor byte
		marker := rankObjectiveLabel_46FB50(int32(row.ObjectiveMarker), &markerColor)
		addRankLabel_46DC60(clientRankWindow(start+8), markerColor, marker)
	}
}
