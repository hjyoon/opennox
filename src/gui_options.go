package opennox

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"strings"
	"unsafe"

	"github.com/spf13/viper"
	"golang.org/x/image/draw"

	"github.com/opennox/libs/noxfont"
	"github.com/opennox/libs/noximage/pcx"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
)

const (
	guiIDOptionsRoot         = 300
	guiIDGammaLabel          = 315
	guiIDSensitivityLabel    = 317
	guiIDOptionsDisplayPanel = 319
	guiIDMenuExt             = 380
	guiIDLanguageEnglish     = 390
	guiIDLanguageKorean      = 391
	guiIDLanguageTitle       = 392
	guiIDLanguagePanel       = 394
	guiIDEnglishFontTitle    = 395
	guiIDEnglishFontOpenNox  = 396
	guiIDEnglishFontOriginal = 397
	guiIDEnglishFontPanel    = 398
	guiIDOpenNoxVideoPanel   = 399

	optionsRightPanelLeft   = 475
	optionsRightPanelWidth  = 140
	optionsRightPanelHeight = 42

	optionsSensitivityMin = 1
	optionsSliderMax      = 100

	configVideoWidth  = "video.size.width"
	configVideoHeight = "video.size.height"
	configVideoGamma  = "video.gamma"
)

func init() {
	viper.SetDefault(configVideoWidth, 1024)
	viper.SetDefault(configVideoHeight, 768)
	viper.SetDefault(configVideoGamma, gammaDef)
	registerOnConfigRead(func() {
		setGamma(float32(viper.GetFloat64(configVideoGamma)))
	})
}

var (
	// GAME.EXE 004AAC37, 004AAC50 and 004AAC69 handle the three Options.wnd buttons.
	originalResolutionOptions = [...]image.Point{{640, 480}, {800, 600}, {1024, 768}}

	guiOptionsRes = image.Point{
		X: noxDefaultWidth,
		Y: noxDefaultHeight,
	}
	optionsBackWindow_713830 *gui.Window
)

func noxGameShowOptionsNative() int {
	return int(optionsShow4AA6B0(optionsShowNativeHooks4AA6B0()))
}

func closeOptionsNative() {
	// The restored constructor owns an animation. Back must use its original
	// state-switch callbacks instead of destroying a still-animated window.
	noxClient.returnToPreviousMenu_43C1E0()
}

func getResolutionOptions() []image.Point {
	if noxHighRes {
		return []image.Point{
			{640, 480},
			{800, 600},
			{1024, 768},
			{1280, 720},
			{1600, 900},
			{1920, 1080},
			{2144, 1206},
			{2560, 1440},
			{3200, 1800},
			{3840, 2160},
		}
	}
	return []image.Point{
		{640, 480},
		{720, 540},
		{800, 600},
		{928, 696},
		{1024, 768},

		{},
		{},
		{864, 486},
		{928, 522},
		{1024, 576},
	}
}

func nox_video_setMenuOptions(root *gui.Window) {
	mode := noxClient.configuredGameResolution()
	for i, res := range originalResolutionOptions {
		if button := root.ChildByID(uint(legacy.OptionsResolutionFirstID + i)); button != nil {
			button.DrawData().SetStateFlags(4, res == mode)
		}
	}
	// A saved custom mode still applies even when it has no preset button.
	if mode.X > 0 && mode.Y > 0 {
		storeOptionsResolution(mode)
	}
	if slider := root.ChildByID(legacy.OptionsGammaSliderID); slider != nil {
		slider.DispatchWindowMessage(gui.AsWindowEvent(gui.EventSliderSetValue, uintptr(getGammaSlider()), 0))
	}
	if slider := root.ChildByID(legacy.OptionsSensitivitySliderID); slider != nil {
		sensitivity := float64(noxClient.GetSensitivity())
		if !(sensitivity > 0) {
			sensitivity = 1
		}
		position := math.Round(50 * (math.Log10(sensitivity) + 1))
		position = min(max(position, optionsSensitivityMin), optionsSliderMax)
		slider.DispatchWindowMessage(gui.AsWindowEvent(gui.EventSliderSetValue, uintptr(position), 0))
	}
}

func storeOptionsResolution(res image.Point) {
	guiOptionsRes = res
	if viper.GetInt(configVideoWidth) == res.X && viper.GetInt(configVideoHeight) == res.Y {
		return
	}
	viper.Set(configVideoWidth, res.X)
	viper.Set(configVideoHeight, res.Y)
	writeConfigLater()
}

func optionsResolutionForID(id int) image.Point {
	if id >= legacy.OptionsResolutionFirstID && id <= legacy.OptionsResolutionLastID {
		return originalResolutionOptions[id-legacy.OptionsResolutionFirstID]
	}
	// Preserve the existing OpenNox extension IDs for programmatic callers.
	if id >= guiIDMenuExt {
		index := id - guiIDMenuExt
		if modes := getResolutionOptions(); index < len(modes) {
			return modes[index]
		}
	}
	return image.Point{}
}

func nox_gui_menu_proc_ext(id int) int {
	switch id {
	case guiIDLanguageEnglish:
		noxClient.setGameLanguage(languageEnglish)
	case guiIDLanguageKorean:
		noxClient.setGameLanguage(languageKorean)
	case guiIDEnglishFontOpenNox:
		noxClient.setOriginalEnglishFont(false)
	case guiIDEnglishFontOriginal:
		noxClient.setOriginalEnglishFont(true)
	default:
		if res := optionsResolutionForID(id); res != (image.Point{}) {
			if noxClient.canApplyGameResolution() {
				noxClient.pendingGameResolution = res
			} else {
				storeOptionsResolution(res)
			}
		}
	}
	clientPlaySoundSpecial(sound.SoundShellClick, 100)
	return 1
}

func guiParseHook(name string, win *gui.Window) {
	name = strings.ToLower(name)
	switch name {
	case "options.wnd":
		guiEnhanceOptions(win)
	}
}

func guiEnhanceOptions(root *gui.Window) {
	c := noxClient
	c.addOptionsDisplayControls(root)
	c.addOptionsLanguage(root)
	c.addOptionsEnglishFont(root)
}

func (c *Client) addOptionsDisplayControls(root *gui.Window) {
	// Keep the stock Game Window Size and Color controls in their original positions.
	panel := c.addOptionsPanel(root, guiIDOptionsDisplayPanel, image.Rect(106, 387, 466, 420), gui.StatusEnabled)
	const (
		windowModeWidth = 104
		windowModeGroup = 6
	)
	columnWidth := (panel.Size().X - windowModeWidth) / 2
	font := c.r.Fonts.FontPtrByName(noxfont.LargeName)
	for i, opt := range []struct {
		label, slider   uint
		english, korean string
		minimum         int
	}{
		{guiIDGammaLabel, legacy.OptionsGammaSliderID, "Gamma", "감마", 0},
		{guiIDSensitivityLabel, legacy.OptionsSensitivitySliderID, "Sensitivity", "마우스 감도", optionsSensitivityMin},
	} {
		left := i * columnWidth
		label := c.GUI.NewStaticText(panel, opt.label, left, 3, columnWidth, 15, true, false, "")
		label.SetLocalizedText(func() string { return c.language.text(opt.english, opt.korean) })
		label.DrawData().SetFont(font)
		label.DrawData().SetTextColor(root.DrawData().TextColor())
		label.DrawData().SetBackgroundColor(color.Transparent)

		slider := NewHorizontalSlider(panel, opt.slider, left+8, 17, columnWidth-16, 10, opt.minimum, optionsSliderMax)
		slider.DrawData().SetBackgroundColor(color.Transparent)
		slider.DrawData().Window = root
		// A resized thumb uses the slider's actual travel and both range endpoints.
		slider.LastChild().SetSize(image.Pt(12, slider.Size().Y))
	}
	modeFont := c.r.Fonts.FontPtrByName(noxfont.DefaultName)
	for i, option := range []struct {
		id              uint
		english, korean string
	}{
		{legacy.OptionsWindowedID, "Windowed", "창 모드"},
		{legacy.OptionsFullscreenID, "Fullscreen", "전체 화면"},
	} {
		if root.LastChild().ChildByID(option.id) != nil {
			continue
		}
		button := NewRadioButton(c.GUI, panel, option.id, 2*columnWidth+4, 3+i*12, windowModeWidth-8, 12, windowModeGroup, "")
		button.SetLocalizedText(func() string { return c.language.text(option.english, option.korean) })
		button.DrawData().SetFont(modeFont)
		button.DrawData().Window = root
	}
}

func (c *Client) addOptionsLanguage(root *gui.Window) {
	if !c.language.canSelect() {
		return
	}
	const (
		left   = optionsRightPanelLeft
		top    = 336
		width  = optionsRightPanelWidth
		height = optionsRightPanelHeight
		group  = 4
	)
	font := c.r.Fonts.FontPtrByName(noxfont.DefaultName)
	title := c.GUI.NewStaticText(root, guiIDLanguageTitle, left, top+4, width, 14, true, false, "")
	title.SetLocalizedText(func() string { return c.language.text("Language", "언어") })
	title.DrawData().SetFont(font)
	for i, opt := range []struct {
		id       uint
		language string
		label    string
	}{
		{guiIDLanguageEnglish, languageEnglish, "English"},
		{guiIDLanguageKorean, languageKorean, "한국어"},
	} {
		b := NewRadioButton(c.GUI, root, opt.id, left+4+i*width/2, top+22, width/2-4, 16, group, opt.label)
		if opt.language == languageKorean {
			b.SetLocalizedText(func() string {
				if c.language.originalEnglishFontLoaded {
					return "Korean"
				}
				return opt.label
			})
		}
		draw := b.DrawData()
		draw.SetFont(font)
		draw.SetStateFlags(4, opt.language == c.language.active)
		b.SetDraw(func(win *gui.Window, draw *gui.WindowData) int {
			// The shell and in-game Options windows share the same selection.
			draw.SetStateFlags(4, opt.language == c.language.active)
			return gui.RadioButtonDrawImageNative(win, draw)
		})
	}
	// Children draw from newest to oldest, so add the backdrop last.
	c.addOptionsPanel(root, guiIDLanguagePanel, image.Rect(left, top, left+width, top+height), 0)
}

func (c *Client) addOptionsEnglishFont(root *gui.Window) {
	if !hasOriginalEnglishFont() {
		return
	}
	const (
		left  = optionsRightPanelLeft
		top   = 380
		width = optionsRightPanelWidth
	)
	panel := c.addOptionsPanel(root, guiIDEnglishFontPanel, image.Rect(left, top, left+width, top+optionsRightPanelHeight), gui.StatusEnabled)
	panel.SetHidden(!c.language.isEnglish(c.Strings().Lang()))
	title := c.GUI.NewStaticText(panel, guiIDEnglishFontTitle, 0, 4, width, 14, true, false, "Font")
	title.DrawData().SetFont(c.r.Fonts.FontPtrByName(noxfont.DefaultName))
	title.DrawData().SetTextColor(root.DrawData().TextColor())
	title.DrawData().SetBackgroundColor(color.Transparent)
	// The Gulim caption keeps its standard face as the active catalog changes.
	labelLanguage := c.Strings().Lang()
	if english := c.language.english; english != nil {
		labelLanguage = english.Lang()
	}
	gulimLabelFont, err := noxrender.LoadStandardSmallFont(labelLanguage)
	if err != nil {
		c.Log.Warn("cannot load Gulim label font", "err", err)
	} else {
		panel.AddCleanup(func() { _ = gulimLabelFont.Close() })
	}
	for i, option := range []struct {
		id       uint
		label    string
		original bool
	}{
		{guiIDEnglishFontOriginal, "Original", true},
		{guiIDEnglishFontOpenNox, "Gulim", false},
	} {
		button := NewRadioButton(c.GUI, panel, option.id, 4+i*width/2, 22, width/2-4, 16, 5, option.label)
		draw := button.DrawData()
		draw.Window = root // Share the Options activation handler with the Language controls.
		draw.SetFont(c.r.Fonts.FontPtrByName(noxfont.SmallName))
		draw.SetStateFlags(4, option.original == c.language.originalEnglishFontLoaded)
		button.SetDraw(func(win *gui.Window, draw *gui.WindowData) int {
			draw.SetStateFlags(4, option.original == c.language.originalEnglishFontLoaded)
			if !option.original && gulimLabelFont != nil {
				return gui.RadioButtonDrawImageWithFont(win, draw, gulimLabelFont)
			}
			return gui.RadioButtonDrawImageNative(win, draw)
		})
	}
}

func (c *Client) syncOptionsEnglishFontVisibility() {
	hidden := !c.language.isEnglish(c.Strings().Lang())
	for root := c.GUI.Last(); root != nil; root = root.Prev() {
		if root.ID() != guiIDOptionsRoot {
			continue
		}
		for panel := root.LastChild(); panel != nil; panel = panel.Prev() {
			if panel.ID() == guiIDEnglishFontPanel {
				panel.SetHidden(hidden)
				break
			}
		}
	}
}

func (c *Client) addOptionsPanel(root *gui.Window, id uint, bounds image.Rectangle, flags gui.StatusFlags) *gui.Window {
	panel := c.GUI.NewWindowRaw(root, flags|gui.StatusNoFocus, bounds.Min.X, bounds.Min.Y, bounds.Dx(), bounds.Dy(), nil)
	panel.SetID(id)
	draw, free := gui.NewWindowData()
	defer free()
	draw.Style = gui.StyleUserWindow
	panel.CopyDrawData(draw)
	options := root.DrawData()
	frame := optionsPanelFrame(options.BackgroundImage(), options.ImagePoint(), panel.Size())
	panel.SetDraw(func(win *gui.Window, _ *gui.WindowData) int {
		pos := win.GlobalPos()
		if frame != nil {
			c.r.DrawImage16(frame, pos)
		} else {
			interior := optionsPanelInterior(image.Rectangle{Min: pos, Max: pos.Add(win.Size())})
			c.r.DrawRectFilledOpaque(interior.Min.X, interior.Min.Y, interior.Dx(), interior.Dy(), nox_color_black_2650656)
		}
		return 1
	})
	return panel
}

func optionsPanelInterior(bounds image.Rectangle) image.Rectangle {
	// The black recess of OptionsBG's Screen Resolution frame is at (112,115)–(252,195).
	return image.Rectangle{Min: bounds.Min.Add(image.Pt(5, 4)), Max: bounds.Max.Sub(image.Pt(5, 7))}
}

func optionsPanelFrame(background *noxrender.Image, imageOffset, panelSize image.Point) noxrender.Image16 {
	if background == nil {
		return nil
	}
	art, err := pcx.Decode(bytes.NewReader(background.Pixdata()), byte(background.Type()&0x3f))
	if err != nil {
		return nil
	}
	// Match the sprite renderer's signed origin when locating the Screen Resolution frame.
	artOrigin := image.Pt(int(int32(art.Point.X)), int(int32(art.Point.Y)))
	source := image.Rect(107, 111, 257, 202).Sub(imageOffset.Add(artOrigin))
	if !source.In(art.Bounds()) {
		return nil
	}
	const edge = 8
	frame := image.NewRGBA(image.Rectangle{Max: panelSize})
	interior := optionsPanelInterior(frame.Bounds())
	draw.Draw(frame, interior, image.Black, image.Point{}, draw.Src)
	srcX := [4]int{source.Min.X, source.Min.X + edge, source.Max.X - edge, source.Max.X}
	srcY := [4]int{source.Min.Y, source.Min.Y + edge, source.Max.Y - edge, source.Max.Y}
	dstX := [4]int{0, edge, panelSize.X - edge, panelSize.X}
	dstY := [4]int{0, edge, panelSize.Y - edge, panelSize.Y}
	for y := range 3 {
		for x := range 3 {
			if x == 1 && y == 1 {
				continue
			}
			src := image.Rect(srcX[x], srcY[y], srcX[x+1], srcY[y+1])
			dst := image.Rect(dstX[x], dstY[y], dstX[x+1], dstY[y+1])
			draw.NearestNeighbor.Scale(frame, dst, art.Image, src, draw.Over, nil)
		}
	}
	// Remove black from the stock crop outside the recessed area.
	for y := range panelSize.Y {
		for x := range panelSize.X {
			i := frame.PixOffset(x, y)
			if frame.Pix[i]|frame.Pix[i+1]|frame.Pix[i+2] == 0 && !image.Pt(x, y).In(interior) {
				frame.Pix[i+3] = 0
			}
		}
	}
	return noxrender.NewRawImage16(3, pcx.Encode(&pcx.Image{
		Image:     frame,
		ImageMeta: pcx.ImageMeta{Type: 3},
	}))
}

func setOptionsButtonEnabled_4A1A40(enabled int) {
	optionsButton := optionsBackWindow_713830.ChildByID(151)
	legacy.Nox_xxx_wnd_46ABB0(optionsButton, enabled)
}

func setBackButtonLabel_4A19F0(name strman.ID) {
	win := optionsBackWindow_713830
	backBtn := win.ChildByID(152)
	backBtn.SetLocalizedText(func() string { return strMan.GetStringInFile(name, "OptsBack.c") })
}

func finishOptionsMenuSlideOut_4AAA10() int {
	animation := legacy.ShellOptionsAnimation_7141C0()
	completedAnimation := *animation // copy before deletion
	animation.Free()
	legacy.ShellOptionsRoot_7141AC().Destroy()
	setOptionsButtonEnabled_4A1A40(1)
	completedAnimation.RunAfterSlideOut()
	return 1
}

func syncInputPickupButton(root *gui.Window) {
	selectedPickupID := uint(legacy.InputConfigPickupLeftID + legacy.PickupMouseButton_430AF0())
	root.ChildByID(selectedPickupID).DispatchWindowMessage(gui.AsWindowEvent(gui.EventRadioButtonSelect, 0, 0))
}

// handleGameInputOptionsEvent_4C3A90 dispatches the in-game controls at GAME.EXE PE32 offset 0x0C3A90.
func handleGameInputOptionsEvent_4C3A90(_ int, eventCode int, controlPointer unsafe.Pointer, _ int) int {
	if eventCode == gui.EventWindowFocus {
		return 1
	}
	if eventCode != gui.EventControlActivated {
		return 0
	}
	c := noxClient
	button := legacy.AsWindowP(controlPointer)
	clientPlaySoundSpecial(sound.SoundShellClick, 100)
	switch button.ID() {
	case legacy.InputConfigResetID:
		c.ctrl.Reset()
		readLegacyConfig_4317B0("nox.cfg", true)
		refreshGameInputBindingLists_4C3B70()
		syncInputPickupButton(button.Parent())
	case legacy.InputConfigBackID:
		legacy.CloseGameInputBindings_4C35B0(0)
	case legacy.InputConfigDefaultsID:
		restoreDefaultGameInputBindings_4C3CB0()
		syncInputPickupButton(button.Parent())
	case legacy.InputConfigPickupLeftID, legacy.InputConfigPickupRightID, legacy.InputConfigPickupMiddleID:
		legacy.SetPickupMouseButton_430AA0(int(button.ID() - legacy.InputConfigPickupLeftID))
	}
	return 0
}

// handleMenuInputOptionsEvent_4CBE70 dispatches the shell controls at GAME.EXE PE32 offset 0x0CBE70.
func handleMenuInputOptionsEvent_4CBE70(_ int, eventCode int, controlPointer unsafe.Pointer, _ int) int {
	if eventCode == gui.EventWindowFocus {
		return 1
	}
	if eventCode != gui.EventControlActivated {
		return 0
	}
	c := noxClient
	button := legacy.AsWindowP(controlPointer)
	clientPlaySoundSpecial(sound.SoundShellClick, 100)
	switch button.ID() {
	case legacy.InputConfigResetID:
		c.ctrl.Reset()
		readLegacyConfig_4317B0("nox.cfg", true)
		refreshMenuInputBindingLists_4CBBF0()
		syncInputPickupButton(button.Parent())
	case legacy.InputConfigBackID:
		legacy.ApplyMenuInputBindings_4CBD30()
	case legacy.InputConfigDefaultsID:
		restoreDefaultMenuInputBindings_4CBF40()
		syncInputPickupButton(button.Parent())
	case legacy.InputConfigPickupLeftID, legacy.InputConfigPickupRightID, legacy.InputConfigPickupMiddleID:
		legacy.SetPickupMouseButton_430AA0(int(button.ID() - legacy.InputConfigPickupLeftID))
	}
	return 0
}
