package legacy

import (
	"fmt"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
	"math"
)

func clientRankDraw(win *gui.Window, draw *gui.WindowData) int32 {
	if win == nil || draw == nil {
		return 0
	}
	if !noxflags.HasGame(noxflags.GameRoundEnded) && clientRankPendingMode != 6 {
		next := clientRankPendingMode
		if next == 0 {
			next = 6
		}
		clientRankViewMode = next - 1
		CycleRankView_4703F0()
		clientRankPendingMode = 6
		if clientRankViewMode == 0 {
			return 1
		}
	}
	pos := win.GlobalPos()
	limit := clientRankGameLimit()
	r := GetClient().R2()
	if win.GetFlags().Has(gui.StatusImage) {
		r.DrawImageAt(r.GetBag().AsImage(draw.BgImageHnd), pos)
	} else if draw.BgColorVal != clientRankTransparent {
		sz := win.Size()
		r.DrawRectFilledAlpha(pos.X, pos.Y, sz.X, sz.Y)
	}
	lastFrame := memmap.PtrUint32(0x5D4594, 1090124)
	if clientRankDirty != 0 || gameFrame() > *lastFrame+gameFPS() {
		GetClient().Cli().GUI.ViewportMarginsDirty_973F78 = 1
		*lastFrame = gameFrame()
		clientRankHighlightRow = math.MaxUint32
		clientRankClearRows()
		refreshClientRankRows_46DCC0()
		clientRankDirty = 0
		clientRankFillDisplay(int(clientRankViewMode), limit)
		updateRankTimeRemaining_46FC50()
		clientRankUpdateLimit()
	}
	if int32(clientRankHighlightRow) >= 0 {
		clientRankDrawHighlight()
	}
	return 1
}

func clientRankGameLimit() int32 {
	if noxflags.HasGame(noxflags.GameHost) {
		return int32(uint16(gameModeScoreLimit_40A020(int16(noxflags.GetGame()))))
	}
	return int32((*server.Settings2)(gameSettingsRecordPointer_416590(0)).ScoreLimit)
}

func clientRankFillDisplay(mode int, limit int32) {
	local := uint32(ClientPlayerNetCode())
	var team *server.Team
	if member := teamObjectByNetCode418C80(local); member != nil {
		team = GetServer().S().Teams.ByID(member.ID)
	}
	player := LocalClientPlayer_853BB0()
	showRank := player != nil && !clientRankObserver(player)
	teamCount := memmap.Uint8(0x5D4594, 1090116)
	if teamCount != 0 && (mode == 2 || mode == 3) {
		clientRankDisplayTeams(teamCount)
	}
	secondPagePadding := clientRankListRows(1090060)
	playerCount := memmap.Uint8(0x5D4594, 1090117)
	if playerCount != 0 && (mode == 2 || mode == 4 || mode == 5) {
		clientRankAddHeadings(0, 0)
		if mode == 4 {
			playerCount = min(playerCount, 3)
		}
		for i := range playerCount {
			page := int32(i >> 4)
			if i == 16 {
				clientRankAddHeadings(1, int32(secondPagePadding))
			}
			clientRankDisplayPlayer(mode, limit, int(page), clientRankPlayerAt(i), local)
		}
	} else if mode == 1 {
		clientRankDisplayQuest()
	}

	title := clientRankStockText(147724)
	switch mode {
	case 1:
		title = clientRankLocalized("Noxworld.c:Quest", 1487)
	case 2:
		title = clientRankLocalized("TeamPlayerRank", 1475)
	case 3:
		title = clientRankLocalized("Teams", 1519)
		showRank = showRank || team != nil
	case 4:
		title = clientRankLocalized("Top3", 1479)
	case 5:
		title = clientRankLocalized("WolRank", 1483)
	}
	label := memmap.PtrT[[256]uint16](0x5D4594, 1086692)
	if !noxflags.HasGame(noxflags.GameHost) || !noxflags.HasEngine(noxflags.EngineNoRendering) {
		switch mode {
		case 1:
			text := alloc.GoString16(clientRankLocalized("Noxworld.c:Stage", 1499))
			alloc.StrCopyZero16(label[:], fmt.Sprintf("%s %d", text, int32(memmap.Uint32(0x5D4594, questBriefingStageOffset_69F968))))
		case 3:
			var position uint8
			if team != nil {
				position = uint8(clientRankTeamPosition(int32(team.Score)))
			}
			text := alloc.GoString16(clientRankLocalized("yourteamrank", 1525))
			alloc.StrCopyZero16(label[:], fmt.Sprintf("%s %d / %d", text, position, memmap.Uint8(0x5D4594, 1090116)))
		case 2, 4, 5:
			text := alloc.GoString16(clientRankLocalized("yourrank", 1501))
			alloc.StrCopyZero16(label[:], fmt.Sprintf("%s %d / %d", text, uint8(clientRankLocalPosition()), memmap.Uint8(0x5D4594, 1090118)))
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
	clientRankSetText(clientRankWindow(1090104), title)
}

func clientRankListRows(offset int) uint16 {
	if list := clientRankList(offset); list != nil {
		return uint16(list.InsertIndex)
	}
	return 0
}

func clientRankSetText(win *gui.Window, text *uint16) uintptr {
	return clientRankDispatchRow(win, 16385, text, 0)
}

func clientRankDisplayTeams(count byte) {
	clientRankAddLabel(clientRankWindow(1090060), 9, (*uint16)(clientRankLocalized("team", 1338)))
	clientRankAddLabel(clientRankWindow(1090068), 9, (*uint16)(clientRankStockText(146512)))
	clientRankAddLabel(clientRankWindow(1090076), 9, (*uint16)(clientRankStockText(146516)))
	clientRankAddLabel(clientRankWindow(1090084), 9, (*uint16)(clientRankLocalized("score", 1341)))
	clientRankAddLabel(clientRankWindow(1090092), 9, (*uint16)(clientRankStockText(146564)))
	color := byte(9)
	for i := range count {
		row := clientRankTeamAt(i)
		color = clientRankTeamColor(byte(i))
		clientRankWriteWideCell(1090060, color, (*uint16)(&row.Name[0]))
		clientRankWriteWideCell(1090068, color, clientRankStockText(146576))
		clientRankWriteWideCell(1090076, color, clientRankStockText(146580))
		clientRankWriteNumberCell(1090084, color, row.Score, "")
		clientRankWriteWideCell(1090092, color, clientRankStockText(146592))
	}
	for i, offset := range [5]uintptr{146596, 146600, 146604, 146608, 146612} {
		clientRankWriteWideCell(1090060+8*i, color, clientRankStockText(offset))
	}
}

func clientRankDisplayPlayer(mode int, limit int32, page int, row *clientRankPlayerRow, local uint32) {
	start := 1090060 + 4*page
	score := int32(row.Score)
	overLimit := noxflags.HasGame(noxflags.GameModeElimination) && limit > 0 && score >= limit
	color := byte(9)
	if row.Status&1 == 0 || row.Status&0x20 != 0 || overLimit {
		dim := row.Status&0x20 != 0 || overLimit
		if row.TeamID == -1 {
			color = 3
			if dim {
				color = 2
			}
		} else {
			color = clientRankTeamColor(clientRankTeamIndex(int32(row.TeamID)))
			if dim {
				color -= 2
			}
		}
	}
	if row.NetCode == local {
		clientRankHighlightRow = uint32(clientRankListRows(start))
		*memmap.PtrUint32(0x5D4594, 1088996) = uint32(page)
	}
	clientRankWriteWideCell(start, color, (*uint16)(&row.Name[0]))
	clientRankWriteWideCell(start+16, color, clientRankClassName(uint32(row.Class)))
	if mode != 5 || score > 0 {
		clientRankWriteNumberCell(start+24, color, score, "")
	} else {
		clientRankWriteWideCell(start+24, color, clientRankStockText(146640))
	}
	clientRankWriteNumberCell(start+32, color, int32(row.Ping), "")
	if mode == 5 {
		if player := lookupPlayerByNetCode417040(row.NetCode); player != nil {
			buf := memmap.PtrT[[512]uint16](0x5D4594, 1089000)
			name := player.WOLLoginNameBuf[:alloc.StrLenS(player.WOLLoginNameBuf[:])]
			buf[0] = '('
			for i, ch := range name {
				buf[i+1] = uint16(ch)
			}
			buf[len(name)+1], buf[len(name)+2] = ')', 0
			clientRankAddRow(clientRankWindow(start+8), color, (*uint16)(&buf[0]))
		}
	} else {
		var markerColor byte
		marker := clientRankObjectiveLabel(int32(row.Objective), &markerColor)
		clientRankAddLabel(clientRankWindow(start+8), byte(markerColor), (*uint16)(marker))
	}
}
