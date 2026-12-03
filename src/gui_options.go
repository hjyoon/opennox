package opennox

import (
	"fmt"
	"image"
	"math"
	"strings"
	"unsafe"

	"github.com/spf13/viper"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noxfont"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
)

const (
	guiIDMenuExt         = 380
	guiIDLanguageEnglish = 390
	guiIDLanguageKorean  = 391
	guiIDLanguageTitle   = 392
	guiIDLanguageNotice  = 393
	guiIDLanguagePanel   = 394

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
	guiOptionsRes = image.Point{
		X: noxDefaultWidth,
		Y: noxDefaultHeight,
	}
	guiOptsBack *gui.Window
)

func noxGameShowOptionsNative() int {
	return int(optionsShow4AA6B0(optionsShowNativeHooks4AA6B0()))
}

func closeOptionsNative() {
	// The restored constructor owns an animation. Back must use its original
	// state-switch callbacks instead of destroying a still-animated window.
	noxClient.nox_game_checkStateSwitch_43C1E0()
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
	mode := noxClient.videoGetGameMode()
	for i, res := range getResolutionOptions() {
		if res == (image.Point{}) {
			continue
		}
		id := uint(guiIDMenuExt + i)
		if res == mode {
			root.ChildByID(id).Func94(gui.AsWindowEvent(0x4008, 0, 0))
			storeOptionsResolution(mode)
			return
		}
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

func nox_gui_menu_proc_ext(id int) int {
	switch id {
	case guiIDLanguageEnglish:
		noxClient.language.selectForRestart(languageEnglish)
	case guiIDLanguageKorean:
		noxClient.language.selectForRestart(languageKorean)
	default:
		opts := getResolutionOptions()
		if id >= guiIDMenuExt && id < guiIDMenuExt+len(opts) {
			res := opts[id-guiIDMenuExt]
			if res != (image.Point{}) {
				if noxClient.canApplyGameVideoMode() {
					noxClient.pendingGameVideoMode = res
				} else {
					storeOptionsResolution(res)
				}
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
	small := c.r.Fonts.FontPtrByName(noxfont.SmallName)
	// change resolution options to a new ones
	// if you decide to change these, check carefully in other places, especially in C
	resOpts := getResolutionOptions()
	// exactly 3 options in the menu (321-323)
	for i := 0; i < 3; i++ {
		if w := root.ChildByID(uint(321 + i)); w != nil {
			w.Hide()
		}
	}
	// add new resolution options
	const (
		resRows   = 5
		resHeight = 12
		resWidth  = 70
	)
	for i, res := range resOpts {
		if res == (image.Point{}) {
			continue
		}
		xi := i / resRows
		yi := i % resRows
		text := fmt.Sprintf("%4dx%d", res.X, res.Y)
		b := NewRadioButton(c.GUI, root, uint(guiIDMenuExt+i), 112+resWidth*xi, 135+resHeight*yi, resWidth, resHeight, 1, text)
		draw := b.DrawData()
		draw.SetFont(small)
		draw.SetImagePoint(image.Point{Y: -2})
	}

	// replace 8bit/16bit switch with window/fullscreen
	if w := root.ChildByID(331); w != nil { // 8bit
		w.DrawData().SetText("\t" + c.language.text("Windowed", "창 모드"))
		w.Show() // keep enabled even in-game
	}
	if w := root.ChildByID(332); w != nil { // 16bit
		w.DrawData().SetText("\t" + c.language.text("Fullscreen", "전체 화면"))
		w.Show() // keep enabled even in-game
	}

	// hide window size selection
	for i := uint(0); i < 5; i++ { // 310-314
		root.ChildByID(310 + i).Hide()
	}
	// add gamma and sensitivity sliders instead
	c.GUI.NewStaticText(root, 315, 112, 220, 140, 16, true, false, c.language.text("Gamma", "감마"))
	NewHorizontalSlider(root, 316, 120, 236, 120, 16, 0, 100).
		Func94(gui.AsWindowEvent(0x400A, uintptr(getGammaSlider()), 0))
	c.GUI.NewStaticText(root, 317, 112, 258, 140, 16, true, false, c.language.text("Sensitivity", "마우스 감도"))
	NewHorizontalSlider(root, 318, 120, 274, 120, 16, 1, 100).
		Func94(gui.AsWindowEvent(0x400A, uintptr((math.Log10(float64(noxClient.GetSensitivity()))+1.0)*50), 0))
	c.addOptionsLanguage(root)
}

func (c *Client) addOptionsLanguage(root *gui.Window) {
	if !c.language.canSelect {
		return
	}
	const (
		left   = 475
		top    = 299
		width  = 140
		height = 62
		group  = 4
	)
	font := c.r.Fonts.FontPtrByName(noxfont.DefaultName)
	title := c.GUI.NewStaticText(root, guiIDLanguageTitle, left, top+4, width, 14, true, false, c.language.text("Language", "언어"))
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
		draw := b.DrawData()
		draw.SetFont(font)
		draw.Field0Set(4, opt.language == c.language.selected)
		b.SetDraw(func(win *gui.Window, draw *gui.WindowData) int {
			// The shell and in-game Options windows share the same selection.
			draw.Field0Set(4, opt.language == c.language.selected)
			return gui.RadioButtonDrawImageNative(win, draw)
		})
	}
	notice := c.GUI.NewStaticText(root, guiIDLanguageNotice, left, top+42, width, 14, true, false,
		c.language.text("Restart to apply", "재시작 후 적용"))
	notice.DrawData().SetFont(font)
	notice.SetDraw(func(win *gui.Window, draw *gui.WindowData) int {
		if c.language.selected == c.language.active {
			return 1
		}
		return gui.StaticTextDrawNoImage(win, draw)
	})
	// Children draw from newest to oldest, so add the backdrop last.
	panel := c.GUI.NewStaticText(root, guiIDLanguagePanel, left, top, width, height, false, false, "")
	panel.DrawData().SetDisabledColor(noxcolor.RGB5551Color(7, 5, 3))
	panel.DrawData().SetEnabledColor(noxcolor.RGB5551Color(116, 93, 69))
}

func sub_4A1A40(a1 int) {
	v1 := guiOptsBack.ChildByID(151)
	legacy.Nox_xxx_wnd_46ABB0(v1, a1)
}

func guiSetBackButtonText(name strman.ID) {
	win := guiOptsBack
	backBtn := win.ChildByID(152)
	str := strMan.GetStringInFile(name, "C:\\NoxPost\\src\\client\\shell\\OptsBack.c")
	backBtn.Func94(&gui.StaticTextSetText{Str: str, Val: -1})
}

func sub_4AAA10() int {
	v0p := legacy.Get_nox_wnd_xxx_1309740()
	v0 := *v0p // copy before deletion
	v0p.Free()
	legacy.Get_dword_5d4594_1309720().Destroy()
	sub_4A1A40(1)
	v0.Func13()
	return 1
}

func syncInputPickupButton(root *gui.Window) {
	id := uint(971 + legacy.Nox_client_mousePriKey_430AF0())
	root.ChildByID(id).Func94(gui.AsWindowEvent(0x4008, 0, 0))
}

func sub_4C3A90(a1, a2 int, a3 unsafe.Pointer, a4 int) int {
	if a2 == 23 {
		return 1
	}
	if a2 != 16391 {
		return 0
	}
	c := noxClient
	win := legacy.AsWindowP(a3)
	clientPlaySoundSpecial(sound.SoundShellClick, 100)
	switch win.ID() {
	case 931:
		c.ctrl.Reset()
		nox_common_readcfgfile("nox.cfg", true)
		sub_4C3B70()
		syncInputPickupButton(win.Parent())
	case 932:
		legacy.Sub_4C35B0(0)
	case 933:
		sub_4C3CB0()
		syncInputPickupButton(win.Parent())
	case 971, 972, 973:
		legacy.Sub_430AA0(int(win.ID() - 971))
	}
	return 0
}

func sub_4CBE70(a1, a2 int, a3 unsafe.Pointer, a4 int) int {
	if a2 == 23 {
		return 1
	}
	if a2 != 16391 {
		return 0
	}
	c := noxClient
	win := legacy.AsWindowP(a3)
	clientPlaySoundSpecial(sound.SoundShellClick, 100)
	switch win.ID() {
	case 931:
		c.ctrl.Reset()
		nox_common_readcfgfile("nox.cfg", true)
		sub_4CBBF0()
		syncInputPickupButton(win.Parent())
	case 932:
		legacy.Sub_4CBD30()
	case 933:
		sub_4CBF40()
		syncInputPickupButton(win.Parent())
	case 971, 972, 973:
		legacy.Sub_430AA0(int(win.ID() - 971))
	}
	return 0
}
