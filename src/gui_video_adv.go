package opennox

import (
	"image"

	"github.com/opennox/libs/noxfont"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
)

const (
	unlockSurfaceCheckboxID  = 2010
	texturedFloorsCheckboxID = 2033
	renderGUICheckboxID      = 2040
	renderBubblesCheckboxID  = 2041
	stretchImageCheckboxID   = 2050
	smoothImageCheckboxID    = 2051
	noSoftLightCheckboxID    = 2052
)

type videoOpt struct {
	Flag   noxflags.EngineFlag
	Bool   *bool
	CFlag  *uint32
	Get    func() bool
	Toggle func()
}

type guiAdvOptions struct {
	cli          *Client
	optionsRoot  *gui.Window
	videoOptions map[uint]videoOpt
}

func (c *guiAdvOptions) Init(cli *Client) {
	c.cli = cli
	c.videoOptions = map[uint]videoOpt{
		unlockSurfaceCheckboxID:  {Bool: &legacyUnlockSurface},
		2012:                     {Flag: noxflags.EngineSoftShadowEdge},
		2014:                     {Bool: &guiCon.translucent},
		2015:                     {Bool: &cli.r.Part.RenderGlow},
		2016:                     {CFlag: legacy.FadeObjectsPtr_59ABC4()},
		2017:                     {Bool: &showTooltips_59ABC8},
		2020:                     {Bool: &drawFrontWalls_59ABAC},
		2021:                     {CFlag: legacy.Get_nox_client_translucentFrontWalls_805844_ptr()},
		2022:                     {CFlag: legacy.Get_nox_client_highResFrontWalls_80820_ptr()},
		2031:                     {CFlag: legacy.Get_nox_client_highResFloors_154952_ptr()},
		2032:                     {Bool: &lockHighResFloors_6F7A54},
		texturedFloorsCheckboxID: {Bool: &texturedFloorPreference_5ACD50},
		renderGUICheckboxID:      {Bool: &renderGUIEnabled_59ABBC},
		renderBubblesCheckboxID: {
			Get: func() bool { return legacy.Get_nox_client_renderBubbles_80844() != 0 },
			Toggle: func() {
				legacy.Set_nox_client_renderBubbles_80844(bool2int(legacy.Get_nox_client_renderBubbles_80844() == 0))
			},
		},
		smoothImageCheckboxID:  {Get: cli.GetFiltering, Toggle: cli.ToggleFiltering},
		stretchImageCheckboxID: {Get: cli.GetStretch, Toggle: cli.ToggleStretch},
		noSoftLightCheckboxID:  {Flag: noxflags.EngineNoSoftLights},
	}
}

func (c *Client) NewGUIAdvOptsOn(par *gui.Window) {
	c.guiAdv.NewOn(par)
}

func (c *Client) GUIAdvVideoOptsLoad() {
	c.guiAdv.syncAdvancedVideoOptions_4CB330(c.guiAdv.optionsRoot)
}

// NewOn uses the AdVidOpt.wnd resource loaded by GAME.EXE at 004CB590 (PE32 0x0CB590).
func (c *guiAdvOptions) NewOn(par *gui.Window) {
	if stock := newWindowFromFile(c.cli.GUI, "AdVidOpt.wnd", c.handleAdvancedVideoOptions_4CB5D0); stock != nil {
		stock.SetParent(par)
		// The original switch controls DirectDraw surface locking.
		stock.ChildByID(unlockSurfaceCheckboxID).SetEnabled(false)
	}
	c.addOpenNoxVideoOptions(par)
	c.optionsRoot = par
	par.AddCleanup(func() {
		if c.optionsRoot == par {
			c.optionsRoot = nil
		}
	})
	c.syncAdvancedVideoOptions_4CB330(par)
}

// syncAdvancedVideoOptions_4CB330 loads checkbox states. GAME.EXE PE32 offset 0x0CB330.
func (c *guiAdvOptions) syncAdvancedVideoOptions_4CB330(root *gui.Window) {
	for id, opt := range c.videoOptions {
		if w := root.ChildByID(id); w != nil {
			var v bool
			if opt.Get != nil {
				v = opt.Get()
			} else if opt.Flag != 0 {
				v = noxflags.HasEngine(opt.Flag)
			} else if opt.Bool != nil {
				v = *opt.Bool
			} else if opt.CFlag != nil {
				v = *opt.CFlag != 0
			}
			w.DrawData().SetStateFlags(0x4, v)
		}
	}
}

// handleAdvancedVideoOptions_4CB5D0 applies a video control. GAME.EXE PE32 offset 0x0CB5D0.
func (c *guiAdvOptions) handleAdvancedVideoOptions_4CB5D0(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	switch ev := ev.(type) {
	case *WindowControlMouseEnter:
		clientPlaySoundSpecial(sound.SoundShellSelect, 100)
		return gui.RawEventResp(1)
	case *WindowControlActivated:
		clientPlaySoundSpecial(sound.SoundButtonPress, 100)
		id := ev.Control.ID()
		switch id {
		case texturedFloorsCheckboxID:
			enableTextures := !texturedFloorPreference_5ACD50
			texturedFloorPreference_5ACD50 = enableTextures
			texturedFloors_5ACD4C = enableTextures
			selectFloorDrawFunctions_481420()
			legacy.SetFloorTexturesRequired_6F7A58(0)
			return nil
		case legacy.OptionsAutoConfigID:
			applyBestVideoSettings_4445C0()
			if par := win.Parent(); par != nil {
				c.syncAdvancedVideoOptions_4CB330(par)
				par.DispatchWindowMessage(&WindowControlActivated{Control: ev.Control})
			}
			return nil
		}
		if opt, ok := c.videoOptions[id]; ok {
			if opt.Toggle != nil {
				opt.Toggle()
			} else if opt.Flag != 0 {
				noxflags.ToggleEngine(opt.Flag)
			} else if opt.Bool != nil && id != unlockSurfaceCheckboxID {
				v := *opt.Bool
				*opt.Bool = !v
			} else if opt.CFlag != nil {
				v := *opt.CFlag != 0
				*opt.CFlag = uint32(bool2int(!v))
			}
		}
		switch id {
		case 2020:
			legacy.ResetScanlineSpanStats_49B3C0()
		case renderGUICheckboxID:
			renderGUIPreference_59ABC0 = renderGUIEnabled_59ABBC
		}
		return nil
	}
	return nil
}

func (c *guiAdvOptions) addOpenNoxVideoOptions(root *gui.Window) {
	bounds := image.Rect(optionsRightPanelLeft, 291, optionsRightPanelLeft+optionsRightPanelWidth, 334)
	panel := c.cli.addOptionsPanel(root, guiIDOpenNoxVideoPanel, bounds, gui.StatusEnabled)
	panel.SetMessageProc(c.handleAdvancedVideoOptions_4CB5D0)
	font := c.cli.r.Fonts.FontPtrByName(noxfont.DefaultName)
	for row, opt := range []struct {
		id              uint
		textID          strman.ID
		english, korean string
	}{
		{smoothImageCheckboxID, "AdVidOpt.wnd:Filtering", "Smooth image", "이미지 부드럽게 표시"},
		{stretchImageCheckboxID, "AdVidOpt.wnd:Stretched", "Stretch image", "화면 늘리기"},
		{noSoftLightCheckboxID, "AdVidOpt.wnd:NoSoftLights", "Disable Soft Light", "부드러운 조명 끄기"},
	} {
		check := NewCheckBox(c.cli.GUI, panel, opt.id, 5, 4+11*row, bounds.Dx()-10, 11, "")
		check.DrawData().SetFont(font)
		check.SetLocalizedText(func() string {
			if e, ok := c.cli.Strings().GetInFile(opt.textID, "psscript.c"); ok {
				return e.Value().Str
			}
			return c.cli.language.text(opt.english, opt.korean)
		})
	}
}
