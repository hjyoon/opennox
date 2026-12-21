package legacy

import (
	"image"
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	rankStateBase                        = 0x5D4594
	rankFirstPageWindowOffset_6DE798     = 0x6DE798 - rankStateBase // 00470486 and 004704D1 modify the first page's input flag.
	rankNameColumnWindowOffset_6DE7A0    = 0x6DE7A0 - rankStateBase // Five column entries for each page, interleaved.
	rankMarkerColumnWindowOffset_6DE7A8  = 0x6DE7A8 - rankStateBase
	rankClassColumnWindowOffset_6DE7B0   = 0x6DE7B0 - rankStateBase
	rankScoreColumnWindowOffset_6DE7B8   = 0x6DE7B8 - rankStateBase
	rankPingColumnWindowOffset_6DE7C0    = 0x6DE7C0 - rankStateBase
	playerRankLabelOffset_6DE7C8         = 0x6DE7C8 - rankStateBase
	rankTitleWindowOffset_6DE7CC         = 0x6DE7CC - rankStateBase
	rankTimeRemainingWindowOffset_6DE7D0 = 0x6DE7D0 - rankStateBase // GAME.EXE 0046FCB7 loads the timer label.
	rankLessonLimitWindowOffset_6DE7D4   = 0x6DE7D4 - rankStateBase // 0046FD91 loads the lesson-limit label.
	rankEmptyWindowTextOffset_6DE7EC     = 0x6DE7EC - rankStateBase
	rankColumnWidthsOffset_6DD018        = 0x6DD018 - rankStateBase // 0046E193 reads the first column's width.
	rankTimeRemainingTextOffset_6DD038   = 0x6DD038 - rankStateBase // 0046FD28 selects the formatted clock text.
	rankLessonLimitTextOffset_6DCFD8     = 0x6DCFD8 - rankStateBase
	rankClassNameKeysOffset_5AA90C       = 0x5AA90C - 0x587000 // 0046F033 loads each class's localized name key.
	rankTimeLabelColorOffset_85B7A8      = 0x85B7A8 - 0x85B3FC // 0046EF59 supplies the timer label color.
	rankLabelBufferUnits                 = 32
	rankPageCount                        = 2
	rankColumnCount                      = 5
	rankWindowSlotSizePE32               = 4
	clientRankTransparent                = 0x80000000
)

// The draw and navigation jump tables use these view numbers.
const (
	RankViewClosed = iota
	RankViewQuest
	RankViewTeamsAndPlayers
	RankViewTeams
	RankViewTopThree
	RankViewLadder
	rankViewWithoutSavedPage
)

var (
	rankRootWindow_6DE794         *gui.Window // PE32 006DE794. Main rank window.
	activeRankView_6DE7DC         uint32      // PE32 006DE7DC. Read at 0046DCC0.
	rankRefreshPending_5AA900     uint32      = 1
	rankViewBeforeRoundEnd_5AA904 uint32      = rankViewWithoutSavedPage
	rankHighlightLine_5AA908      uint32      = math.MaxUint32
)

var clientRankWindows [1 + (rankLessonLimitWindowOffset_6DE7D4-rankFirstPageWindowOffset_6DE798)/rankWindowSlotSizePE32]*gui.Window
var clientRankClassNames_6DD02C [3]*uint16 // 0046F04B stores the localized class names.

type rankWindowLayout struct {
	fontHeight int
	origin     image.Point
	pages      [rankPageCount]image.Rectangle
	columns    [rankColumnCount]image.Rectangle
	labelSize  image.Point
	labels     [4]rankLabelLayout
}

type rankLabelLayout struct {
	offset int
	y      int
	color  uint32
	textID string
}

func clientRankWindow(offset int) *gui.Window {
	if offset < rankFirstPageWindowOffset_6DE798 || offset > rankLessonLimitWindowOffset_6DE7D4 {
		return nil
	}
	index := offset - rankFirstPageWindowOffset_6DE798
	if index%rankWindowSlotSizePE32 != 0 {
		return nil
	}
	return clientRankWindows[index/rankWindowSlotSizePE32]
}

func clientRankStoreWindow(offset int, window *gui.Window) {
	clientRankWindows[(offset-rankFirstPageWindowOffset_6DE798)/rankWindowSlotSizePE32] = window
}

func rankColumnWindowOffset(page, column int) int {
	return rankNameColumnWindowOffset_6DE7A0 + (rankPageCount*column+page)*rankWindowSlotSizePE32
}

// SetRankPageInputEnabled_4704D1 changes the two list containers' own input
// flags. GAME.EXE PE32 file offsets 0x70486 (clear) and 0x704D1 (set).
func SetRankPageInputEnabled_4704D1(enabled bool) {
	for page := range rankPageCount {
		window := clientRankWindow(rankFirstPageWindowOffset_6DE798 + page*rankWindowSlotSizePE32)
		if window == nil {
			continue
		}
		if enabled {
			window.Flags |= gui.StatusEnabled
		} else {
			window.Flags &^= gui.StatusEnabled
		}
	}
}

func clientRankClassName(class uint32) *uint16 {
	if class < uint32(len(clientRankClassNames_6DD02C)) && clientRankClassNames_6DD02C[class] != nil {
		return clientRankClassNames_6DD02C[class]
	}
	return rankLocalizedText_40F1D0("InternalError")
}

func loadRankClassNames_46F030() *uint16 {
	var name *uint16

	for class := range clientRankClassNames_6DD02C {
		id := GoStringP(*memmap.PtrPtr(0x587000, rankClassNameKeysOffset_5AA90C+4*uintptr(class)))
		name = rankLocalizedText_40F1D0(id)
		clientRankClassNames_6DD02C[class] = name
	}
	return name
}

// GAME.EXE 0046E870 (PE32 file offset 0x6E870) constructs the rank view's pages and labels.
func createRankWindow_46E870() *gui.Window {
	activeRankView_6DE7DC = RankViewClosed
	rankViewBeforeRoundEnd_5AA904 = rankViewWithoutSavedPage
	loadRankClassNames_46F030()
	layout := measureRankWindowLayout()
	g := GetClient().Cli().GUI
	root := g.NewWindowRaw(nil, 1560, layout.origin.X, layout.origin.Y, 1, 1, nil)
	rankRootWindow_6DE794 = root
	clear(clientRankWindows[:])
	if root == nil {
		return nil
	}
	root.AddCleanup(func() {
		if rankRootWindow_6DE794 == root {
			rankRootWindow_6DE794 = nil
			clear(clientRankWindows[:])
		}
	})
	root.SetInputProcC(clientRankProc.event)
	root.SetDrawC(clientRankProc.draw)
	clientRankSetTransparentColors(root.DrawData())
	draw := gui.WindowData{Style: 32, TextColorVal: memmap.Uint32(0x85B3FC, rankTimeLabelColorOffset_85B7A8)}
	clientRankSetTransparentColors(&draw)
	text := memmap.PtrUint16(rankStateBase, rankEmptyWindowTextOffset_6DE7EC)
	draw.SetTextUTF16(text)
	options := gui.ScrollListBoxData{Capacity: 64, LineHeight: uint16(layout.fontHeight + 1), OverwriteWhenFull: 1}
	newList := func(parent *gui.Window, bounds image.Rectangle) *gui.Window {
		return Nox_gui_newScrollListBox_4A4310(parent, 1088, bounds.Min.X, bounds.Min.Y, bounds.Dx(), bounds.Dy(), &draw, &options)
	}
	for page, bounds := range layout.pages {
		container := newList(root, bounds)
		clientRankStoreWindow(rankFirstPageWindowOffset_6DE798+page*rankWindowSlotSizePE32, container)
		for column, bounds := range layout.columns {
			clientRankStoreWindow(rankColumnWindowOffset(page, column), newList(container, bounds))
		}
		container.SetMessageProcC(clientRankProc.list)
		for column := range layout.columns {
			clientRankWindow(rankColumnWindowOffset(page, column)).SetParent(container)
		}
	}
	draw.Style = gui.StyleStaticText
	textData := gui.StaticTextData{}
	for _, label := range layout.labels {
		draw.TextColorVal = label.color
		textData.Text = rankLocalizedText_40F1D0(label.textID)
		win := g.NewStaticTextRaw(root, 1088, 0, label.y, layout.labelSize.X, layout.labelSize.Y, &draw, &textData)
		clientRankStoreWindow(label.offset, win)
	}
	rankRefreshPending_5AA900 = 1
	return root
}

// GAME.EXE 0046EB80 and 0046EC3B lay out the rank widgets using DEFAULT's
// height from 0046E88C. Measure again when a live font or language changes.
func measureRankWindowLayout() rankWindowLayout {
	height := GetClient().R2().FontHeight(nil)
	listHeight := 439 - height - 2*(height+1)
	layout := rankWindowLayout{
		fontHeight: height,
		origin:     image.Pt(0, height+40),
	}
	width := 0
	for column, span := range clientRankMeasureColumns() {
		layout.columns[column] = image.Rect(width, 2*height, width+int(span), 2*height+listHeight)
		width += int(span)
	}
	pageY := 3*height + 1
	for page := range layout.pages {
		layout.pages[page] = image.Rect(page*width, pageY, (page+1)*width, pageY+listHeight)
	}
	layout.labelSize = image.Pt(width, height+1)
	layout.labels = [...]rankLabelLayout{
		{playerRankLabelOffset_6DE7C8, height, clientRenderColors.yellow, "yourrank"},
		{rankLessonLimitWindowOffset_6DE7D4, 2 * height, clientRenderColors.white, "WindowDir:Empty"},
		{rankTimeRemainingWindowOffset_6DE7D0, 3 * height, memmap.Uint32(0x85B3FC, rankTimeLabelColorOffset_85B7A8), "WindowDir:Empty"},
		{rankTitleWindowOffset_6DE7CC, 0, worldWordStorage.clientHighlightColor_853BAC, "TeamPlayerRank"},
	}
	return layout
}

// RefreshRankWindowLayout updates the live widgets after a font or locale change.
func RefreshRankWindowLayout() {
	root := rankRootWindow_6DE794
	if root == nil {
		return
	}
	loadRankClassNames_46F030()
	layout := measureRankWindowLayout()
	root.SetPos(layout.origin)
	resizeList := func(offset int, bounds image.Rectangle) {
		win := clientRankWindow(offset)
		if win == nil || win.WidgetData == nil {
			return
		}
		win.SetPos(bounds.Min)
		win.SetSize(bounds.Size())
		list := (*gui.ScrollListBoxData)(win.WidgetData)
		list.LineHeight = uint16(layout.fontHeight + 1)
		// The page containers have no caption or scrollbar, and their
		// custom window procedure ignores the resize message.
		list.ViewportHeight = uint16(bounds.Dy())
	}
	for page, bounds := range layout.pages {
		resizeList(rankFirstPageWindowOffset_6DE798+page*rankWindowSlotSizePE32, bounds)
		for column, bounds := range layout.columns {
			resizeList(rankColumnWindowOffset(page, column), bounds)
		}
	}
	for _, label := range layout.labels {
		win := clientRankWindow(label.offset)
		win.SetPos(image.Pt(0, label.y))
		win.SetSize(layout.labelSize)
	}
	rankRefreshPending_5AA900 = 1
}

func clientRankSetTransparentColors(draw *gui.WindowData) {
	draw.BgColorVal = clientRankTransparent
	draw.EnColorVal = clientRankTransparent
	draw.HlColorVal = clientRankTransparent
	draw.DisColorVal = clientRankTransparent
	draw.SelColorVal = clientRankTransparent
}

func clientRankMeasureColumns() *[5]int32 {
	columns := memmap.PtrT[[rankColumnCount]int32](rankStateBase, rankColumnWidthsOffset_6DD018)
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
		secondary = rankLocalizedText_40F1D0("Flag")
	}
	columns[1] = max(18, measure(secondary)) + 14
	columns[3] = max(measure(rankLocalizedText_40F1D0("Score")), measure(rankLocalizedText_40F1D0("HealthHeading"))) + 7
	columns[4] = max(measure(rankLocalizedText_40F1D0("Ping")), measure(clientRankStockText(145972))) + 7
	columns[2] = max(
		measure(rankLocalizedText_40F1D0("Class")),
		measure(rankLocalizedText_40F1D0("Warrior")),
		measure(rankLocalizedText_40F1D0("Wizard")),
		measure(rankLocalizedText_40F1D0("Conjurer")),
		measure(rankLocalizedText_40F1D0("LivesHeading")),
	) + 7
	return columns
}

// GAME.EXE 0046FC50 (PE32 file offset 0x6FC50) refreshes the rank window timer label.
func updateRankTimeRemaining_46FC50() byte {
	const labelOffset = rankTimeRemainingWindowOffset_6DE7D0
	if clientRankWindow(labelOffset) == nil {
		return 0
	}
	if matchTimerEnabledNative_40A220() == 0 || !rankTimeRemainingApplicable() {
		return byte(clientRankHideLabel(clientRankWindow(labelOffset)))
	}
	if !rankTimeRemainingApplicable() {
		return 0
	}
	if win := clientRankWindow(labelOffset); win.GetFlags().IsHidden() {
		win.Show()
	}
	remainingMillis := matchTimerRemainingMillisNative_40A230()
	minutes, seconds := remainingMillis/60_000, remainingMillis%60_000/1_000
	format := rankLocalizedText_40F1D0("TimeRemaining")
	textBuffer := memmap.PtrT[[rankLabelBufferUnits]uint16](rankStateBase, rankTimeRemainingTextOffset_6DD038)
	text := formatRankNumberLabel_40202F(textBuffer, format, formatValue{number: minutes}, formatValue{number: seconds})
	// 0046FD32 reloads the label after reading the clock and formatting its text.
	return byte(clientRankSetText(clientRankWindow(labelOffset), text))
}

func rankTimeRemainingApplicable() bool {
	return !noxflags.HasGame(noxflags.GameHost) || GetServer().MatchCountdownOverrideActive_40A300() || gameModeTimeLimitMinutes_40A180(int16(noxflags.GetGame())) != 0
}

// GAME.EXE 0046FD80 (PE32 file offset 0x6FD80) updates the lesson-limit label.
func updateRankLessonLimit_46FD80() int32 {
	const labelOffset = rankLessonLimitWindowOffset_6DE7D4
	if clientRankWindow(labelOffset) == nil {
		return 0
	}
	if noxflags.HasGame(noxflags.GameModeChat | noxflags.GameModeQuest) {
		return clientRankHideLabel(clientRankWindow(labelOffset))
	}
	if win := clientRankWindow(labelOffset); win.GetFlags().IsHidden() {
		win.Show()
	}
	// GAME.EXE reads the limit at 0046FDF0 or 0046FE0D before localizing the label.
	limit := scoreLimitForRoundResult(noxflags.HasGame(noxflags.GameHost))
	format := rankLocalizedText_40F1D0("LessonLimit")
	textBuffer := memmap.PtrT[[rankLabelBufferUnits]uint16](rankStateBase, rankLessonLimitTextOffset_6DCFD8)
	text := formatRankNumberLabel_40202F(textBuffer, format, formatValue{number: limit})
	return int32(clientRankSetText(clientRankWindow(labelOffset), text))
}

func formatRankNumberLabel_40202F(buffer *[rankLabelBufferUnits]uint16, format *uint16, values ...formatValue) *uint16 {
	args := formatArguments{values: values}
	length := formatWithArgs(&buffer[0], uintptr(len(buffer)), format, args)
	if int(length) < len(buffer) {
		return &buffer[0]
	}
	// Keep adjacent PE32 fields intact and give the widget the full text.
	buffer[len(buffer)-1] = 0
	text := make([]uint16, int(length)+1)
	formatWithArgs(&text[0], uintptr(len(text)), format, args)
	return &text[0]
}

func clientRankHideLabel(win *gui.Window) int32 {
	if win == nil || win.GetFlags().IsHidden() {
		return 1
	}
	win.Hide()
	return 0
}

func clientRankTextWidth(text *uint16, maximumWidth int) int32 {
	// 0046E18A measures the name or heading at its original WCHAR address.
	size := measureWrappedUTF16_43F840(GetClient().R2(), nil, alloc.String16Units(text), maximumWidth, noxrender.TextPlain)
	return int32(size.X)
}

func Nox_xxx_guiDrawRank_46E870() unsafe.Pointer {
	return createRankWindow_46E870().C()
}

func RankWindow_6DE794() *gui.Window             { return rankRootWindow_6DE794 }
func Get_nox_rank_window(offset int) *gui.Window { return clientRankWindow(offset) }
func RankViewMode_6DE7DC() int                   { return int(activeRankView_6DE7DC) }
func PlayerRankLabel_6DE7C8() *gui.Window        { return clientRankWindow(playerRankLabelOffset_6DE7C8) }

func SetRankWindowDirty_5AA900(v int)     { rankRefreshPending_5AA900 = uint32(v) }
func SetPendingRankViewMode_5AA904(v int) { rankViewBeforeRoundEnd_5AA904 = uint32(v) }
func SetRankViewMode_6DE7DC(v int)        { activeRankView_6DE7DC = uint32(v) }
