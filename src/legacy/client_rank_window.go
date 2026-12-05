package legacy

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	clientRankFirstWindow                = 1090052
	playerRankLabelOffset_6DE7C8         = 1090100
	rankTimeRemainingWindowOffset_6DE7D0 = 0x6DE7D0 - 0x5D4594 // GAME.EXE 0046FCB7 loads the timer label.
	rankTimeRemainingTextOffset_6DD038   = 0x6DD038 - 0x5D4594 // 0046FD28 selects the formatted text buffer.
	clientRankLimitOffset                = 1090112
	clientRankLastWindow                 = clientRankLimitOffset
	clientRankTransparent                = 0x80000000
)

var (
	clientRankRoot         *gui.Window     // PE32 006DE794. Main rank window.
	clientRankViewMode     uint32          // PE32 006DE7DC. Read at 0046DCC0.
	clientRankDirty        uint32      = 1 // PE32 005AA900.
	clientRankPendingMode  uint32      = 6 // PE32 005AA904.
	clientRankHighlightRow uint32      = math.MaxUint32
)

var clientRankWindows [1 + (clientRankLastWindow-clientRankFirstWindow)/4]*gui.Window
var clientRankClassNames [3]*uint16

func clientRankWindow(offset int) *gui.Window {
	if offset < clientRankFirstWindow || offset > clientRankLastWindow || (offset-clientRankFirstWindow)%4 != 0 {
		return nil
	}
	return clientRankWindows[(offset-clientRankFirstWindow)/4]
}

func clientRankStoreWindow(offset int, window *gui.Window) {
	clientRankWindows[(offset-clientRankFirstWindow)/4] = window
}

func clientRankClassName(class uint32) *uint16 {
	if class < uint32(len(clientRankClassNames)) && clientRankClassNames[class] != nil {
		return clientRankClassNames[class]
	}
	return clientRankLocalized("InternalError", 1050)
}

func clientRankLoadClassNames() *uint16 {
	var name *uint16

	for i := range clientRankClassNames {
		id := GoStringP(*memmap.PtrPtr(0x587000, 145676+4*uintptr(i)))
		name = clientRankLocalized(id, 167)
		clientRankClassNames[i] = name
	}
	return name
}

func newClientRankWindow() *gui.Window {
	clientRankViewMode = 0
	clientRankPendingMode = 6
	clientRankLoadClassNames()
	g := GetClient().Cli().GUI
	render := GetClient().R2()
	height := render.FontHeight(render.GetFonts().AsFont(nil))
	columns := clientRankMeasureColumns()
	var width int
	for _, value := range columns {
		width += int(value)
	}
	root := g.NewWindowRaw(nil, 1560, 0, height+40, 1, 1, nil)
	clientRankRoot = root
	clear(clientRankWindows[:])
	if root == nil {
		return nil
	}
	root.AddCleanup(func() {
		if clientRankRoot == root {
			clientRankRoot = nil
			clear(clientRankWindows[:])
		}
	})
	root.SetInputProcC(clientRankProc.event)
	root.SetDrawC(clientRankProc.draw)
	clientRankSetTransparentColors(root.DrawData())
	draw := gui.WindowData{Style: 32, TextColorVal: memmap.Uint32(0x85B3FC, 940)}
	clientRankSetTransparentColors(&draw)
	text := (*uint16)(memmap.PtrOff(0x5D4594, 1090136))
	draw.SetTextUTF16(text)
	options := gui.ScrollListBoxData{Capacity: 64, LineHeight: uint16(height + 1), OverwriteWhenFull: 1}
	listHeight := 439 - height - 2*(height+1)
	for page := 0; page < 2; page++ {
		container := Nox_gui_newScrollListBox_4A4310(root, 1088, page*width, 3*height+1, width, listHeight, &draw, &options)
		clientRankStoreWindow(1090052+4*page, container)
		var x int
		for column, span := range columns {
			win := Nox_gui_newScrollListBox_4A4310(container, 1088, x, 2*height, int(span), listHeight, &draw, &options)
			clientRankStoreWindow(1090060+8*column+4*page, win)
			x += int(span)
		}
		container.SetMessageProcC(clientRankProc.list)
		for column := range columns {
			clientRankWindow(1090060 + 8*column + 4*page).SetParent(container)
		}
	}
	draw.Style = gui.StyleStaticText
	textData := gui.StaticTextData{}
	labels := []struct {
		offset int
		y      int
		color  uint32
		id     string
		line   int32
	}{
		{playerRankLabelOffset_6DE7C8, height, clientRenderColors.yellow, "yourrank", 1772},
		{clientRankLimitOffset, 2 * height, clientRenderColors.white, "WindowDir:Empty", 1782},
		{rankTimeRemainingWindowOffset_6DE7D0, 3 * height, uint32(memmap.Uint32(0x85B3FC, 940)), "WindowDir:Empty", 1790},
		{1090104, 0, uint32(worldWordStorage.clientHighlightColor_853BAC), "TeamPlayerRank", 1798},
	}
	for _, label := range labels {
		draw.TextColorVal = label.color
		textData.Text = clientRankLocalized(label.id, label.line)
		win := g.NewStaticTextRaw(root, 1088, 0, label.y, width, height+1, &draw, &textData)
		clientRankStoreWindow(label.offset, win)
	}
	clientRankDirty = 1
	return root
}

func clientRankSetTransparentColors(draw *gui.WindowData) {
	draw.BgColorVal = clientRankTransparent
	draw.EnColorVal = clientRankTransparent
	draw.HlColorVal = clientRankTransparent
	draw.DisColorVal = clientRankTransparent
	draw.SelColorVal = clientRankTransparent
}

func clientRankMeasureColumns() *[5]int32 {
	columns := memmap.PtrT[[5]int32](0x5D4594, 1084036)
	measure := func(text *uint16) int32 {
		return clientRankTextWidth(text, int(clientDisplayStorageNative.width))
	}
	columns[0] = 80
	// GAME.EXE 46E8A4 measures a full nine-character account name in
	// Westwood mode. Go's Westwood browser also uses the Network transport.
	var secondary *uint16
	if InternetGameFlag_85B7B0() != 0 || GetServer().S().Announce {
		secondary = alloc.InternCString16("(wwwwwwwww)")
	} else {
		secondary = clientRankLocalized("Flag", 1641)
	}
	columns[1] = max(18, measure(secondary)) + 14
	columns[3] = max(measure(clientRankLocalized("Score", 1649)), measure(clientRankLocalized("HealthHeading", 1650))) + 7
	columns[4] = max(measure(clientRankLocalized("Ping", 1657)), measure(clientRankStockText(145972))) + 7
	columns[2] = max(
		measure(clientRankLocalized("Class", 1667)),
		measure(clientRankLocalized("Warrior", 1668)),
		measure(clientRankLocalized("Wizard", 1671)),
		measure(clientRankLocalized("Conjurer", 1674)),
		measure(clientRankLocalized("LivesHeading", 1677)),
	) + 7
	return columns
}

// GAME.EXE 0046FC50 (PE32 file offset 0x6FC50) refreshes the rank window timer label.
func updateRankTimeRemaining_46FC50() byte {
	win := clientRankWindow(rankTimeRemainingWindowOffset_6DE7D0)
	if win == nil {
		return 0
	}
	if matchTimerEnabledNative_40A220() == 0 || !rankTimeRemainingApplicable() {
		return byte(clientRankHideLabel(win))
	}
	if !rankTimeRemainingApplicable() {
		return 0
	}
	if win.GetFlags().IsHidden() {
		win.Show()
	}
	remainingMillis := matchTimerRemainingMillisNative_40A230()
	minutes, seconds := remainingMillis/60_000, remainingMillis%60_000/1_000
	format := alloc.GoString16(clientRankLocalized("TimeRemaining", 352))
	textBuffer := memmap.PtrT[[32]uint16](0x5D4594, rankTimeRemainingTextOffset_6DD038)
	alloc.StrCopyZero16(textBuffer[:], fmt.Sprintf(format, minutes, seconds))
	return byte(clientRankSetText(win, &textBuffer[0]))
}

func rankTimeRemainingApplicable() bool {
	return !noxflags.HasGame(noxflags.GameHost) || GetServer().MatchCountdownOverrideActive_40A300() || gameModeTimeLimitMinutes_40A180(int16(noxflags.GetGame())) != 0
}

func clientRankUpdateLimit() int32 {
	win := clientRankWindow(clientRankLimitOffset)
	if win == nil {
		return 0
	}
	if noxflags.HasGame(noxflags.GameModeChat | noxflags.GameModeQuest) {
		return int32(clientRankHideLabel(win))
	}
	if win.GetFlags().IsHidden() {
		win.Show()
	}
	format := alloc.GoString16(clientRankLocalized("LessonLimit", 390))
	buffer := memmap.PtrT[[32]uint16](0x5D4594, 1083972)
	alloc.StrCopyZero16(buffer[:], fmt.Sprintf(format, clientRankGameLimit()))
	return int32(clientRankSetText(win, (*uint16)(&buffer[0])))
}

func clientRankHideLabel(win *gui.Window) int32 {
	if win.GetFlags().IsHidden() {
		return 1
	}
	win.Hide()
	return 0
}

func clientRankTextWidth(text *uint16, maximumWidth int) int32 {
	render := GetClient().R2()
	return int32(render.GetStringSizeWrapped(render.GetFonts().AsFont(nil), alloc.GoString16(text), maximumWidth).X)
}

func Nox_xxx_guiDrawRank_46E870() unsafe.Pointer {
	return newClientRankWindow().C()
}

func RankWindow_6DE794() *gui.Window             { return clientRankRoot }
func Get_nox_rank_window(offset int) *gui.Window { return clientRankWindow(offset) }
func RankViewMode_6DE7DC() int                   { return int(clientRankViewMode) }
func PlayerRankLabel_6DE7C8() *gui.Window        { return clientRankWindow(playerRankLabelOffset_6DE7C8) }

func SetRankWindowDirty_5AA900(v int)     { clientRankDirty = uint32(v) }
func SetPendingRankViewMode_5AA904(v int) { clientRankPendingMode = uint32(v) }
func SetRankViewMode_6DE7DC(v int)        { clientRankViewMode = uint32(v) }
