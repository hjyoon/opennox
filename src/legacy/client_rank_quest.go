package legacy

import (
	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
	"image"
	"math"
	"strconv"
	"unsafe"
)

func clientRankLocalized(id string, _ int32) *uint16 {
	return loadLocalizedString(id, `C:\NoxPost\src\client\Gui\guirank.c`)
}

func clientRankStockText(offset uintptr) *uint16 {
	return (*uint16)(memmap.PtrOff(0x587000, offset))
}

func clientRankList(offset int) *gui.ScrollListBoxData {
	win := clientRankWindow(offset)
	if win == nil {
		return nil
	}
	return (*gui.ScrollListBoxData)(win.WidgetData)
}

func clientRankAddLabel(win *gui.Window, color byte, text *uint16) int32 {
	if text == nil {
		text = (*uint16)(clientRankLocalized("InternalError", 1050))
	}
	return appendRankListRow_46DC00(win, color, text)
}

// Used by the fixed %s, %d and %d%% formats in the rank columns.
func clientRankWriteWideCell(offset int, color byte, text *uint16) int32 {
	buf := memmap.PtrT[[512]uint16](rankStateBase, rankFormattedCellOffset_6DE37C)
	alloc.StrCopyZero16P(buf[:], text)
	return appendRankListRow_46DC00(clientRankWindow(offset), color, (*uint16)(&buf[0]))
}

func clientRankWriteNumberCell(offset int, color byte, number int32, suffix string) int32 {
	buf := memmap.PtrT[[512]uint16](rankStateBase, rankFormattedCellOffset_6DE37C)
	alloc.StrCopyZero16(buf[:], strconv.FormatInt(int64(number), 10)+suffix)
	return appendRankListRow_46DC00(clientRankWindow(offset), color, (*uint16)(&buf[0]))
}

func clientRankAddHeadings(page, emptyRows int32) int32 {
	start := rankColumnWindowOffset(int(page), 0)
	blank := [5]uintptr{147124, 147128, 147132, 147136, 147140}
	for row := int32(0); row < emptyRows; row++ {
		for column, offset := range blank {
			clientRankAddLabel(clientRankWindow(start+8*column), 9, (*uint16)(clientRankStockText(offset)))
		}
	}
	clientRankAddLabel(clientRankWindow(start), 9, (*uint16)(clientRankLocalized("player", 189)))
	clientRankAddLabel(clientRankWindow(start+8), 9, (*uint16)(clientRankStockText(147188)))
	mode := activeRankView_6DE7DC
	classID, classLine := "class", int32(195)
	scoreID, scoreLine := "score", int32(203)
	lastID, lastLine := "ping", int32(209)
	if mode == RankViewQuest {
		classID, classLine = "LivesHeading", 193
		scoreID, scoreLine = "HealthHeading", 201
		lastID, lastLine = "class", 207
	} else if mode == RankViewLadder {
		scoreID, scoreLine = "rank", 199
	}
	clientRankAddLabel(clientRankWindow(start+16), 9, (*uint16)(clientRankLocalized(classID, classLine)))
	clientRankAddLabel(clientRankWindow(start+24), 9, (*uint16)(clientRankLocalized(scoreID, scoreLine)))
	return clientRankAddLabel(clientRankWindow(start+32), 9, (*uint16)(clientRankLocalized(lastID, lastLine)))
}

func clientRankObjectiveLabel(objective int32, color *byte) *uint16 {
	id, line := "", int32(0)
	markerColor := byte(4)
	switch objective {
	case 1:
		id, line = "King", 250
	case 2:
		id, line, markerColor = "Flag", 256, 7
	case 3:
		id, line, markerColor = "Flag", 262, 13
	case 4:
		id, line = "Ball", 244
	default:
		*color = 4
		return clientRankStockText(147724)
	}
	name := clientRankLocalized(id, line)
	output := (*uint16)(memmap.PtrOff(0x5D4594, 1090024))
	buf := unsafe.Slice(output, alloc.StrLen(name)+2)
	buf[0] = '<'
	alloc.StrCopyZero16P(buf[1:], name)
	*color = markerColor
	return output
}

func clientRankDisplayQuest() byte {
	clearRankListRows_46DB80()
	clientRankAddHeadings(0, 0)
	count := memmap.PtrUint8(rankStateBase, rankPlayerCountOffset_6DE7D9)
	displayRow := int32(1)
	var playerIndex byte
	for ; playerIndex < *count; playerIndex++ {
		row := clientRankPlayerAt(playerIndex)
		player := lookupPlayerByNetCode417040(row.NetCode)
		if player == nil || player.QuestParticipation == 0 {
			continue
		}
		color := byte(9)
		if row.StatusFlags&1 == 0 {
			color = 4
			if row.TeamID != -1 {
				color = rankTeamRowColor_46FEB0(rankTeamRowIndex_46FE60(int32(row.TeamID)))
			}
		}
		if row.NetCode == uint32(ClientPlayerNetCode()) {
			rankHighlightLine_5AA908 = math.MaxUint32
			if line, ok := clientRankInsertionRow(rankNameColumnWindowOffset_6DE7A0); ok {
				rankHighlightLine_5AA908 = uint32(line)
			}
			*memmap.PtrUint32(rankStateBase, rankHighlightPageOffset_6DE378) = 0
		}
		clientRankWriteWideCell(rankNameColumnWindowOffset_6DE7A0, color, (*uint16)(&row.DisplayName[0]))
		clientRankWriteNumberCell(rankClassColumnWindowOffset_6DE7B0, color, int32(uint8(player.QuestClientRank)), "")
		health := int32(uint8(player.TeamHealthReportWord))
		if row.NetCode == uint32(ClientPlayerNetCode()) {
			health = 0
			if total := int32(clientTubeMeters[0].maximum); total > 0 {
				health = server.X87TruncateSignedDWORD419A70(float32(float64(int32(clientTubeMeters[0].current)) / float64(total) * 100))
			}
		}
		healthColor := byte(4)
		switch {
		case health <= 25:
			healthColor = 6
		case health <= 50:
			healthColor = 15
		}
		clientRankWriteNumberCell(rankScoreColumnWindowOffset_6DE7B8, healthColor, health, "%")
		clientRankWriteWideCell(rankPingColumnWindowOffset_6DE7C0, color, clientRankClassName(uint32(row.PlayerClass)))

		var markerColor byte
		marker := clientRankObjectiveLabel(int32(row.ObjectiveMarker), &markerColor)
		clientRankAddLabel(clientRankWindow(rankMarkerColumnWindowOffset_6DE7A8), byte(markerColor), (*uint16)(marker))
		clientRankDrawQuestKeys(displayRow, Nox_client_playerQuestKeysReceived(player))
		displayRow++
	}
	rankRefreshPending_5AA900 = 1
	return playerIndex
}

func clientRankDrawQuestKeys(row int32, keys [2]byte) {
	list := clientRankWindow(rankMarkerColumnWindowOffset_6DE7A8)
	if list == nil || list.WidgetData == nil || keys == [2]byte{} {
		return
	}
	data := (*gui.ScrollListBoxData)(list.WidgetData)
	pos := list.GlobalPos()
	height := int32(data.LineHeight)
	markerY := int32(pos.Y) + height/2 + height*row - 1
	for index, count := range keys {
		if count == 0 {
			continue
		}
		markerX := int32(pos.X) + 5
		color := noxcolor.RGBA5551(int32(clientRenderColors.white))
		if index == 1 {
			color = noxcolor.RGBA5551(int32(clientRenderColors.yellow))
			if keys[0] == 1 {
				markerX += 15
			}
		}
		r := GetClient().R2()
		r.Data().SetColor2(color)
		r.DrawCircle(int(markerX), int(markerY), 2, color)
		r.AddPoint(image.Pt(int(markerX+2), int(markerY)))
		r.AddPoint(image.Pt(int(markerX+9), int(markerY)))
		r.DrawLineFromPoints(color)
		r.AddPoint(image.Pt(int(markerX+9), int(markerY)))
		r.AddPoint(image.Pt(int(markerX+9), int(markerY+3)))
		r.DrawLineFromPoints(color)
		r.AddPoint(image.Pt(int(markerX+7), int(markerY)))
		r.AddPoint(image.Pt(int(markerX+7), int(markerY+2)))
		r.DrawLineFromPoints(color)
	}
}
