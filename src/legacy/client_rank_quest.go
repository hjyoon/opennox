package legacy

import (
	"image"
	"math"
	"strconv"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

const (
	rankStringsFile                = `C:\NoxPost\src\client\Gui\guirank.c`
	rankObjectiveTextOffset_6DE77C = 0x6DE77C - rankStateBase
	rankObjectiveTextUnits         = (0x6DE78C - 0x6DE77C) / 2 // The original page width follows this buffer.
)

func rankLocalizedText_40F1D0(key string) *uint16 {
	return loadOriginalLocalizedString_40F1D0(key, rankStringsFile)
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

func addRankLabel_46DC60(win *gui.Window, color byte, text *uint16) int32 {
	if text == nil {
		text = rankLocalizedText_40F1D0("InternalError")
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

func addRankColumnHeadings_46F8F0(page, emptyRows int32) int32 {
	window := func(column int) *gui.Window {
		return clientRankWindow(rankColumnWindowOffset(int(page), column))
	}
	addHeading := func(column int, key string) int32 {
		text := rankLocalizedText_40F1D0(key)
		return addRankLabel_46DC60(window(column), 9, text)
	}
	blank := [rankColumnCount]uintptr{147124, 147128, 147132, 147136, 147140}
	for row := int32(0); row < emptyRows; row++ {
		for column, offset := range blank {
			addRankLabel_46DC60(window(column), 9, clientRankStockText(offset))
		}
	}
	addHeading(0, "player")
	addRankLabel_46DC60(window(1), 9, clientRankStockText(147188))
	// 0046F9A2, 0046F9FC and 0046FA79 read the live mode after each row event.
	class := "class"
	if activeRankView_6DE7DC == RankViewQuest {
		class = "LivesHeading"
	}
	addHeading(2, class)
	score := "score"
	switch activeRankView_6DE7DC {
	case RankViewQuest:
		score = "HealthHeading"
	case RankViewLadder:
		score = "rank"
	}
	addHeading(3, score)
	last := "ping"
	if activeRankView_6DE7DC == RankViewQuest {
		last = "class"
	}
	return addHeading(4, last)
}

func rankObjectiveLabel_46FB50(objective int32, color *byte) *uint16 {
	var key string
	markerColor := byte(4)
	switch objective {
	case 1:
		key = "King"
	case 2:
		key, markerColor = "Flag", 7
	case 3:
		key, markerColor = "Flag", 13
	case 4:
		key = "Ball"
	default:
		*color = 4
		return clientRankStockText(147724)
	}
	name := rankLocalizedText_40F1D0(key)
	buf := memmap.PtrT[[rankObjectiveTextUnits]uint16](rankStateBase, rankObjectiveTextOffset_6DE77C)
	var output *uint16
	if alloc.StrLen(name)+2 <= len(buf) {
		buf[0] = '<'
		alloc.StrCopyZero16P(buf[1:], name)
		output = &buf[0]
	} else {
		// The marker's return address can be passed to a native ABI caller.
		output = alloc.InternCString16("<" + alloc.GoString16(name))
	}
	*color = markerColor
	return output
}

func displayQuestRank_46FFD0() byte {
	clearRankListRows_46DB80()
	addRankColumnHeadings_46F8F0(0, 0)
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
		marker := rankObjectiveLabel_46FB50(int32(row.ObjectiveMarker), &markerColor)
		addRankLabel_46DC60(clientRankWindow(rankMarkerColumnWindowOffset_6DE7A8), markerColor, marker)
		clientRankDrawQuestKeys_47016E(displayRow, player)
		displayRow++
	}
	rankRefreshPending_5AA900 = 1
	return playerIndex
}

func clientRankDrawQuestKeys_47016E(row int32, player *server.Player) {
	for index := 0; index < 2; index++ {
		// GAME.EXE 00470284 reads the gold report after drawing the silver key.
		if Nox_client_playerQuestKeysReceived(player)[index] == 0 {
			continue
		}
		window := clientRankWindow(rankMarkerColumnWindowOffset_6DE7A8)
		if window == nil {
			return
		}
		pos := window.GlobalPos()
		list := clientRankList(rankMarkerColumnWindowOffset_6DE7A8)
		if list == nil {
			return
		}
		height := int32(int16(list.LineHeight))
		markerY := int32(pos.Y) + height/2 + height*row - 1
		markerX := int32(pos.X) + 5
		ink := clientRenderColors.white
		if index == 1 {
			ink = clientRenderColors.yellow
			if Nox_client_playerQuestKeysReceived(player)[0] == 1 {
				markerX += 15
			}
		}
		r := GetClient().R2()
		r.Data().SetColor2Packed(ink)
		r.DrawCircle(int(markerX), int(markerY), 2, noxcolor.RGBA5551(ink))
		for _, edge := range [...][4]int32{{2, 0, 9, 0}, {9, 0, 9, 3}, {7, 0, 7, 2}} {
			r.AddPoint(image.Pt(int(markerX+edge[0]), int(markerY+edge[1])))
			r.AddPoint(image.Pt(int(markerX+edge[2]), int(markerY+edge[3])))
			r.DrawLineFromPointsPacked(r.Data().Color2Packed())
		}
	}
}
