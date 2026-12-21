package legacy

import (
	"image"
	"strconv"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var briefingPairFormat = alloc.InternCString16("%s - %s")
var briefingPlayerFormat = alloc.InternCString16("%d) %s")

const questScoreLayoutOffset_5A5050 = 0x5A5050 - 0x587000

func briefingLocalizedText_40F1D0(key string) *uint16 {
	return loadOriginalLocalizedString_40F1D0(key, briefingStringsFile)
}

func briefingMeasure(font unsafe.Pointer, text *uint16) (int32, int32) {
	renderer := GetClient().R2()
	face := renderer.GetFonts().AsFont(font)
	size, _ := measureWrappedTextNative_43F840(renderer, face, text, 0, noxrender.TextPlain)
	return int32(size.X), int32(size.Y)
}

func setBriefingTextColor(color uint32) {
	GetClient().R2().Data().SetTextColorPacked(color)
}

func drawBriefingText(font unsafe.Pointer, text *uint16, x, y int32) int32 {
	renderer := GetClient().R2()
	return drawStringNative_43F6E0(renderer, renderer.GetFonts().AsFont(font), text, image.Pt(int(x), int(y)), noxrender.TextPlain)
}

func drawBriefingWrappedText(font unsafe.Pointer, text *uint16, x, y, width, height int32) int32 {
	renderer := GetClient().R2()
	face := renderer.GetFonts().AsFont(font)
	return drawWrappedTextNative_43FAF0(renderer, face, text, wrappedTextRect(x, y, width, height), noxrender.TextPlain)
}

func formatBriefingText(dst, format *uint16, values ...formatValue) {
	formatWithArgs(dst, 0x3fffffff, format, formatArguments{values: values})
}

func briefingContinue(draw *gui.WindowData, blink *uint32, centerX, y int32) int32 {
	frame := gameFrame()
	if frame%30 == 0 {
		if *blink == 1 {
			*blink = 0
			return 1
		}
		*blink = 1
	} else if *blink != 1 {
		return int32(frame / 30)
	}
	// GAME.EXE 0044F077 and 0044F262 save the color before looking up the prompt.
	color := Get_nox_color_white_2523948()
	text := briefingLocalizedText_40F1D0("GeneralPrint:QuestSplash12")
	width, _ := briefingMeasure(draw.FontC(), text)
	setBriefingTextColor(color)
	return drawBriefingText(draw.FontC(), text, centerX-width/2, y)
}

func drawQuestScoreRow(draw *gui.WindowData, row *questWinRow450770, rank int, x, y, width, lineHeight, spacing int32) {
	var text [256]uint16
	setBriefingTextColor(Get_nox_color_orange_2614256())
	name := &row.Player.NameFinal[0]
	formatBriefingText(&text[0], briefingPlayerFormat, formatValue{number: int32(rank)}, formatValue{text: unsafe.Pointer(name)})
	firstX := memmap.Int32(0x587000, questScoreLayoutOffset_5A5050)
	nextX := memmap.Int32(0x587000, questScoreLayoutOffset_5A5050+8)
	nameWidth := nextX - firstX - 16
	measured, _ := briefingMeasure(draw.FontC(), &text[0])
	for measured >= nameWidth {
		length := alloc.StrLenN(&text[0], len(text))
		if length <= 5 {
			break
		}
		text[length-1] = 0
		measured, _ = briefingMeasure(draw.FontC(), &text[0])
	}
	drawBriefingWrappedText(draw.FontC(), &text[0], x, y, width, lineHeight)

	format := alloc.InternCString16(" %d")
	y += spacing + spacing/2
	labelWidth := questWinStatLabelWidthSlot_69F970()
	drawLabel := func(key string) {
		setBriefingTextColor(Get_nox_color_white_2523948())
		label := briefingLocalizedText_40F1D0(key)
		drawBriefingWrappedText(draw.FontC(), label, x, y, int32(*labelWidth), lineHeight)
	}
	drawValue := func(value int32, color uint32) {
		formatBriefingText(&text[0], format, formatValue{number: value})
		setBriefingTextColor(color)
		usedWidth := int32(*labelWidth)
		drawBriefingWrappedText(draw.FontC(), &text[0], x+usedWidth, y, width-usedWidth, lineHeight)
		y += spacing
	}
	// GAME.EXE draws each label before reading that field's value and color.
	drawLabel("GUIBrief.c:GeneratorsDestroyed")
	drawValue(int32(row.Generators), Get_nox_color_green_2614268())
	drawLabel("GUIBrief.c:numSecretsFound")
	drawValue(int32(row.Secrets), Get_nox_color_green_2614268())
	drawLabel("GUIBrief.c:Kills")
	drawValue(int32(row.Kills), Get_nox_color_green_2614268())
	drawLabel("GUIBrief.c:TotalScore")
	drawValue(int32(row.Score), Get_nox_color_blue_2650684())
}

func drawQuestBriefingScore_44E8E0(draw *gui.WindowData) int32 {
	width, height := int32(clientDisplayStorageNative.width), int32(clientDisplayStorageNative.height)
	originX := (width - 640) / 2
	originY := (height - 480) / 2
	var title, details, text [256]uint16

	setBriefingTextColor(Get_nox_color_white_2523948())
	copyLegacyWide(&title[0], briefingLocalizedText_40F1D0("GUIBrief.c:GauntletStatTitle"))
	copyLegacyWide(&details[0], briefingLocalizedText_40F1D0("Noxworld.c:Stage"))
	appendLegacyWide(&details[0], alloc.InternCString16(" "))
	appendLegacyWide(&details[0], alloc.InternCString16(strconv.FormatInt(int64(memmap.Int32(0x5D4594, questWinStageOffset_69F490)), 10)))
	formatBriefingText(&text[0], briefingPairFormat, formatValue{text: unsafe.Pointer(&title[0])}, formatValue{text: unsafe.Pointer(&details[0])})
	tw, lineHeight := briefingMeasure(draw.FontC(), &text[0])
	setBriefingTextColor(Get_nox_color_white_2523948())
	drawBriefingText(draw.FontC(), &text[0], width/2-tw/2, height/2-240+lineHeight)

	firstY := memmap.Int32(0x587000, questScoreLayoutOffset_5A5050+4)
	nextX := memmap.Int32(0x587000, questScoreLayoutOffset_5A5050+8)
	rowWidth := nextX - firstY - 8 // GAME.EXE 0044EA4E uses the first row's Y offset.
	spacing := server.X87TruncateSignedDWORD419A70(float32(float64(lineHeight) * 1.5))
	rows := questWinRows450770()
	var players, mySecrets, friendsSecrets int
	for i := range rows {
		row := &rows[i]
		if row.Player == nil {
			continue
		}
		players++
		if uintptr(unsafe.Pointer(row.Player)) == worldOwnerStorage.localClientPlayerWord_853BB0 {
			mySecrets = int(row.CoopSecrets)
		} else {
			friendsSecrets += int(row.CoopSecrets)
		}
		offset := questScoreLayoutOffset_5A5050 + 8*uintptr(i)
		x := width/2 - 320 + memmap.Int32(0x587000, offset)
		y := height/2 - 240 + memmap.Int32(0x587000, offset+4)
		drawQuestScoreRow(draw, row, i+1, x, y, rowWidth, lineHeight, spacing)
	}

	totalFormat := briefingLocalizedText_40F1D0("GeneralPrint:SecretsTotal")
	total := int32(memmap.Uint32(0x5D4594, questWinTotalSecretsOffset_69F8F8))
	formatBriefingText(&title[0], totalFormat, formatValue{number: total})
	tw, th := briefingMeasure(draw.FontC(), &title[0])
	setBriefingTextColor(Get_nox_color_orange_2614256())
	drawBriefingText(draw.FontC(), &title[0], originX+320-tw/2, originY+3*(150-th))

	if mySecrets != 0 {
		formatBriefingText(&title[0], briefingLocalizedText_40F1D0("GeneralPrint:SecretsFound"), formatValue{number: int32(mySecrets)})
	} else {
		formatBriefingText(&title[0], briefingLocalizedText_40F1D0("GeneralPrint:SecretsNoneFound"))
	}
	if players <= 1 {
		copyLegacyWide(&text[0], &title[0])
	} else {
		if friendsSecrets != 0 {
			if format := briefingLocalizedText_40F1D0("GeneralPrint:SecretsFoundByFriends"); format != nil {
				formatBriefingText(&details[0], format, formatValue{number: int32(friendsSecrets)})
			}
		} else {
			copyLegacyWide(&details[0], briefingLocalizedText_40F1D0("GeneralPrint:SecretsNoneFoundByFriends"))
		}
		formatBriefingText(&text[0], briefingPairFormat, formatValue{text: unsafe.Pointer(&title[0])}, formatValue{text: unsafe.Pointer(&details[0])})
	}
	tw, th = briefingMeasure(draw.FontC(), &text[0])
	setBriefingTextColor(Get_nox_color_orange_2614256())
	drawBriefingText(draw.FontC(), &text[0], originX+320-tw/2, originY+2*(225-th))
	return briefingContinue(draw, &legacyAddressableWords.questWinContinueVisible_5A504C, originX+320, originY+450)
}

func drawQuestBriefingStage_44F0F0(draw *gui.WindowData) int32 {
	width, height := int32(clientDisplayStorageNative.width), int32(clientDisplayStorageNative.height)
	var format, stage [256]uint16
	setBriefingTextColor(Get_nox_color_white_2523948())
	copyLegacyWide(&format[0], briefingLocalizedText_40F1D0("Noxworld.c:Stage"))
	appendLegacyWide(&format[0], alloc.InternCString16(" %d"))
	formatBriefingText(&stage[0], &format[0], formatValue{number: memmap.Int32(0x5D4594, questBriefingStageOffset_69F968)})
	tw, th := briefingMeasure(draw.FontC(), &stage[0])
	drawBriefingText(draw.FontC(), &stage[0], width/2-tw/2, height/2+3*(th-80))
	message := memmap.PtrPtr(0x5D4594, questBriefingTextOffset_69F964)
	if *message != nil {
		tw, th = briefingMeasure(draw.FontC(), (*uint16)(*message))
		// GAME.EXE 0044F1FB reads the message pointer again for drawing.
		drawBriefingText(draw.FontC(), (*uint16)(*message), width/2-tw/2, height/2+3*(80-th))
	}
	display := clientDisplayStorageNative
	centerX, y := (display.width-640)/2+320, (display.height-480)/2+462
	return briefingContinue(draw, &legacyAddressableWords.questStageContinueVisible_5A5080, centerX, y)
}
