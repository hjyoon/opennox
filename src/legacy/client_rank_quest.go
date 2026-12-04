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
	return clientRankAddRow(win, color, text)
}

// Used by the fixed %s, %d and %d%% formats in the rank columns.
func clientRankWriteWideCell(offset int, color byte, text *uint16) int32 {
	buf := memmap.PtrT[[512]uint16](0x5D4594, 1089000)
	alloc.StrCopyZero16P(buf[:], text)
	return clientRankAddRow(clientRankWindow(offset), color, (*uint16)(&buf[0]))
}

func clientRankWriteNumberCell(offset int, color byte, number int32, suffix string) int32 {
	buf := memmap.PtrT[[512]uint16](0x5D4594, 1089000)
	alloc.StrCopyZero16(buf[:], strconv.FormatInt(int64(number), 10)+suffix)
	return clientRankAddRow(clientRankWindow(offset), color, (*uint16)(&buf[0]))
}

func clientRankAddHeadings(page, emptyRows int32) int32 {
	start := 1090060 + 4*int(page)
	blank := [5]uintptr{147124, 147128, 147132, 147136, 147140}
	for row := int32(0); row < emptyRows; row++ {
		for column, offset := range blank {
			clientRankAddLabel(clientRankWindow(start+8*column), 9, (*uint16)(clientRankStockText(offset)))
		}
	}
	clientRankAddLabel(clientRankWindow(start), 9, (*uint16)(clientRankLocalized("player", 189)))
	clientRankAddLabel(clientRankWindow(start+8), 9, (*uint16)(clientRankStockText(147188)))
	mode := clientRankViewMode
	classID, classLine := "class", int32(195)
	scoreID, scoreLine := "score", int32(203)
	lastID, lastLine := "ping", int32(209)
	if mode == 1 {
		classID, classLine = "LivesHeading", 193
		scoreID, scoreLine = "HealthHeading", 201
		lastID, lastLine = "class", 207
	} else if mode == 5 {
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
	clientRankClearRows()
	clientRankAddHeadings(0, 0)
	count := memmap.Uint8(0x5D4594, 1090117)
	displayRow := int32(1)
	local := uint32(ClientPlayerNetCode())
	for i := range count {
		row := clientRankPlayerAt(i)
		player := lookupPlayerByNetCode417040(row.NetCode)
		if player == nil || player.QuestParticipation == 0 {
			continue
		}
		color := byte(9)
		if row.Status&1 == 0 {
			color = 4
			if row.TeamID != -1 {
				color = clientRankTeamColor(clientRankTeamIndex(int32(row.TeamID)))
			}
		}
		if row.NetCode == local {
			clientRankHighlightRow = math.MaxUint32
			if data := clientRankList(1090060); data != nil {
				clientRankHighlightRow = uint32(data.InsertIndex)
			}
			*memmap.PtrUint32(0x5D4594, 1088996) = 0
		}
		clientRankWriteWideCell(1090060, color, (*uint16)(&row.Name[0]))
		clientRankWriteNumberCell(1090076, color, int32(uint8(player.QuestClientRank)), "")
		health := int32(uint8(player.TeamHealthReportWord))
		if row.NetCode == local {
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
		clientRankWriteNumberCell(1090084, healthColor, health, "%")
		clientRankWriteWideCell(1090092, color, clientRankClassName(uint32(row.Class)))

		var markerColor byte
		marker := clientRankObjectiveLabel(int32(row.Objective), &markerColor)
		clientRankAddLabel(clientRankWindow(1090068), byte(markerColor), (*uint16)(marker))
		clientRankDrawQuestKeys(displayRow, Nox_client_playerQuestKeysReceived(player))
		displayRow++
	}
	clientRankDirty = 1
	return byte(count)
}

func clientRankDrawQuestKeys(row int32, keys [2]byte) {
	list := clientRankWindow(1090068)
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
