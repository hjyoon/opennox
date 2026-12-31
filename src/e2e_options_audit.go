package opennox

import (
	"fmt"
	"image"
	"math"
	"unsafe"

	"github.com/spf13/viper"

	"github.com/opennox/libs/cfg"
	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/timer"
)

// The audit only queues user input and reads state. It does not call option
// handlers, repair settings, or enable configuration writes suppressed in E2E.
type optionsAudit struct {
	mode           int
	passed, failed int
}

func (a *optionsAudit) check(ok bool, name, detail string) {
	if ok {
		a.passed++
		e2eLog.Printf("OPTIONS AUDIT PASS: mode=%d %s %s", a.mode, name, detail)
	} else {
		a.failed++
		e2eLog.Printf("OPTIONS AUDIT FAIL: mode=%d %s %s", a.mode, name, detail)
	}
}

func (a *optionsAudit) root() *gui.Window {
	return noxClient.GUI.ChildByID(300)
}

func (a *optionsAudit) checkVideoLabelColors() {
	root := a.root()
	canvas := noxPixBuffer.img
	for _, id := range []uint{
		310, 320, legacy.OptionsResolutionFirstID, legacy.OptionsColor8BitID, legacy.OptionsColor16BitID,
		guiIDGammaLabel, guiIDSensitivityLabel, legacy.OptionsWindowedID, legacy.OptionsFullscreenID,
	} {
		win := root.ChildByID(id)
		if win == nil || win.GetFlags().IsHidden() {
			a.check(false, fmt.Sprintf("video label %d is visible", id), "")
			continue
		}
		color := win.DrawData().TextColor().Color16()
		pos := win.GlobalPos()
		rect := (image.Rectangle{Min: pos, Max: pos.Add(win.Size())}).Intersect(canvas.Rect)
		pixels := 0
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for _, pixel := range canvas.Row(y)[rect.Min.X-canvas.Rect.Min.X : rect.Max.X-canvas.Rect.Min.X] {
				if pixel == color {
					pixels++
				}
			}
		}
		a.check(pixels > 0, fmt.Sprintf("video label %d renders in its text color", id),
			fmt.Sprintf("color=%#04x pixels=%d", color, pixels))
	}
}

func (a *optionsAudit) checkAdvancedVideoLayout() {
	root := a.root()
	stock := root.ChildByID(2000)
	a.check(stock != nil && stock.Offs() == image.Pt(280, 38) && stock.Size() == image.Pt(184, 315),
		"original video options frame", fmt.Sprintf("window=%p", stock))
	for row, id := range []uint{2010, 2012, 2014, 2015, 2016, 2017, 2020, 2021, 2022, 2031, 2032, 2033, 2041, 2040} {
		win := root.ChildByID(id)
		originalRow := win != nil && win.Parent() == stock && win.Offs() == image.Pt(3, 3+20*row) &&
			win.Size() == image.Pt(184, 15) && win.DrawData().Style.Has(gui.StyleCheckBox)
		a.check(originalRow && !win.GetFlags().IsHidden(), fmt.Sprintf("original video options row %d", id), fmt.Sprintf("row=%d", row+1))
	}
	auto := root.ChildByID(legacy.OptionsAutoConfigID)
	a.check(optionsAuditEnabled(auto) && auto.Parent() == stock && auto.Offs() == image.Pt(45, 285) && auto.Size() == image.Pt(95, 20),
		"original Auto Config placement", fmt.Sprintf("window=%p", auto))
	directDraw := root.ChildByID(unlockSurfaceCheckboxID)
	a.check(directDraw != nil && !directDraw.GetFlags().IsEnabled(), "DirectDraw checkbox disabled", "")

	extras := root.ChildByID(guiIDOpenNoxVideoPanel)
	for _, id := range []uint{smoothImageCheckboxID, stretchImageCheckboxID, noSoftLightCheckboxID} {
		win := root.ChildByID(id)
		a.check(optionsAuditEnabled(win) && win.Parent() == extras, fmt.Sprintf("OpenNox video option %d placement", id), fmt.Sprintf("window=%p", win))
	}
}

func optionsAuditEnabled(win *gui.Window) bool {
	for cur := win; cur != nil; cur = cur.Parent() {
		if !cur.GetFlags().Has(gui.StatusEnabled) || cur.GetFlags().Has(gui.StatusHidden|gui.StatusDestroyed) {
			return false
		}
	}
	return win != nil
}

// The stock InputCfg.wnd leaves 932 disabled. The in-game constructor enables
// it, while the shell constructor applies pending bindings from its animated
// exit callback (004CBB70), reached through the separate Back button 152.
func optionsAuditInputExitControl(mode int) (uint, string) {
	switch mode {
	case 0:
		return 152, "Back"
	case 1:
		return 932, "Back"
	default:
		panic(fmt.Sprintf("invalid options input audit mode %d", mode))
	}
}

// The original general-section writer (004332E0) does not persist tooltip
// visibility. NoSoftLights is also absent from its keys/formats, and ID 2052
// is a Go-side option. Do not invent legacy persistence requirements for
// these session settings. A future persistence extension needs its own test.
func optionsAuditLegacyVideoKey(id uint) string {
	switch id {
	case 2012:
		return "SoftShadowEdge"
	case 2014:
		return "TranslucentConsole"
	case 2015:
		return "RenderGlow"
	case 2016:
		return "FadeObjects"
	case 2020:
		return "DrawFrontWalls"
	case 2021:
		return "TranslucentFrontWalls"
	case 2022:
		return "HighResFrontWalls"
	case 2031:
		return "HighResFloors"
	case 2032:
		return "LockHighResFloors"
	case 2033:
		return "TexturedFloors"
	case 2040:
		return "RenderGUI"
	case 2041:
		return "RenderBubbles"
	default:
		return ""
	}
}

func optionsAuditMove(pos image.Point) {
	e2eQueueRawInput(&seat.MouseMoveEvent{Pos: noxClient.Inp.DrawPosToWindow(pos), Relative: false})
}

func (a *optionsAudit) click(sc *e2eScenario, id uint) {
	a.clickWindow(sc, fmt.Sprintf("option %d", id), func() *gui.Window { return a.root().ChildByID(id) })
}

func (a *optionsAudit) clickWindow(sc *e2eScenario, name string, target func() *gui.Window) {
	var available bool
	sc.add(0, "audit click "+name, func() {
		win := target()
		available = optionsAuditEnabled(win)
		if !optionsAuditEnabled(win) {
			e2eLog.Printf("OPTIONS AUDIT UNAVAILABLE: mode=%d %s", a.mode, name)
			return
		}
		optionsAuditMove(win.GlobalPos().Add(image.Pt(8, win.Size().Y/2)))
	})
	sc.add(1, "", func() {
		if available {
			e2eQueueRawInput(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
		}
	})
	sc.add(1, "", func() {
		if available {
			e2eQueueRawInput(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
		}
	})
	sc.Wait(8, "")
}

func optionsAuditVolume(ind VolumeControl) (current, target int, enabled bool) {
	var ptr unsafe.Pointer
	switch ind {
	case VolumeFX:
		ptr, enabled = legacy.EffectsVolumeTimers_5A601C(), legacy.EffectsAudioEnabled_453070() != 0
	case VolumeDialog:
		ptr, enabled = legacy.DialogVolumeTimers_5A4FE4(), legacy.DialogAudioEnabled_44D990() != 0
	case VolumeMusic:
		ptr, enabled = legacy.MusicVolumeTimers_59DBEC(), legacy.MusicEnabled_43DC30() != 0
	}
	if ptr == nil {
		return -1, -1, enabled
	}
	t := (*timer.Timer)(ptr)
	return int(t.Current >> 16), int(t.Target >> 16), enabled
}

func optionsAuditVideoValue(id uint) bool {
	switch id {
	case 2051:
		return noxClient.GetFiltering()
	case 2050:
		return noxClient.GetStretch()
	case 2012:
		return noxflags.HasEngine(noxflags.EngineSoftShadowEdge)
	case 2014:
		return guiCon.translucent
	case 2015:
		return noxClient.r.Part.RenderGlow
	case 2016:
		return legacy.FadeObjects_59ABC4() != 0
	case 2017:
		return showTooltips_59ABC8
	case 2020:
		return drawFrontWalls_59ABAC
	case 2021:
		return legacy.Get_nox_client_translucentFrontWalls_805844() != 0
	case 2022:
		return legacy.Get_nox_client_highResFrontWalls_80820() != 0
	case 2031:
		return legacy.Get_nox_client_highResFloors_154952() != 0
	case 2032:
		return lockHighResFloors_6F7A54
	case 2033:
		return texturedFloorPreference_5ACD50
	case 2052:
		return noxflags.HasEngine(noxflags.EngineNoSoftLights)
	case 2040:
		return renderGUIEnabled_59ABBC
	case 2041:
		return legacy.Get_nox_client_renderBubbles_80844() != 0
	}
	panic(fmt.Sprintf("unknown option %d", id))
}

func (a *optionsAudit) gameResolution(want image.Point, player *client.Drawable, clickedID uint) {
	canvas := noxPixBuffer.img.Size()
	view := noxClient.Viewport().Screen
	root := a.root()
	a.check(canvas == want && videoCanvasSize() == want && noxClient.configuredGameResolution() == want &&
		!view.Empty() && view.In(image.Rectangle{Max: want}) && noxClient.ClientPlayerUnit() == player && nox_client_isConnected(),
		"resolution applied to the running game", fmt.Sprintf("canvas=%v view=%v want=%v connected=%t", canvas, view, want, nox_client_isConnected()))
	a.check(optionsAuditEnabled(root) && root.GlobalPos().X == (want.X-root.Size().X)/2,
		"options centered on the new canvas", fmt.Sprintf("origin=%v canvas=%v", root.GlobalPos(), want))
	if !noxClient.Win.IsFullScreen() {
		window := e2e.real.ScreenSize()
		if logical, ok := e2e.real.(interface{ LogicalSize() image.Point }); ok {
			window = logical.LogicalSize()
		}
		a.check(window == want, "window size matches the new canvas", fmt.Sprintf("window=%v canvas=%v", window, want))
	}
	mouse := noxClient.Inp.GetMousePos()
	control := root.ChildByID(clickedID)
	origin := control.GlobalPos()
	bounds := image.Rectangle{Min: origin, Max: origin.Add(control.Size())}
	a.check(mouse.In(bounds.Intersect(image.Rectangle{Max: want})), "mouse stays over the selected option",
		fmt.Sprintf("mouse=%v control=%v canvas=%v", mouse, bounds, want))
	meter, ok := legacy.Nox_client_guiHealthManaState(0)
	a.check(ok && meter.RootX == want.X-91 && meter.RootY == want.Y-201,
		"health HUD follows the new canvas corner", fmt.Sprintf("position=%d,%d canvas=%v", meter.RootX, meter.RootY, want))
}

func (a *optionsAudit) dragSlider(sc *e2eScenario, id uint, fraction float64, target func() *gui.Window) {
	var available bool
	sc.add(0, fmt.Sprintf("audit drag slider %d to %.2f", id, fraction), func() {
		win := target()
		if win == nil {
			return
		}
		available = optionsAuditEnabled(win) && win.LastChild() != nil
		if !available {
			a.check(false, fmt.Sprintf("slider %d available", id), fmt.Sprintf("window=%p", win))
			return
		}
		thumb := win.LastChild()
		optionsAuditMove(thumb.GlobalPos().Add(thumb.Size().Div(2)))
	})
	sc.add(1, "", func() {
		if available {
			e2eQueueRawInput(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: true})
		}
	})
	sc.add(3, "", func() {
		if !available {
			return
		}
		win := target()
		if win == nil || win.LastChild() == nil {
			return
		}
		thumb := win.LastChild()
		offset := thumb.Size().Div(2)
		if win.DrawData().Style.IsVertSlider() {
			offset.Y += int(math.Round((1 - fraction) * float64(win.Size().Y-thumb.Size().Y)))
		} else {
			offset.X += int(math.Round(fraction * float64(win.Size().X-thumb.Size().X)))
		}
		optionsAuditMove(win.GlobalPos().Add(offset))
	})
	sc.add(2, "", func() {
		if available {
			e2eQueueRawInput(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: false})
		}
	})
	sc.Wait(8, "")
}

func (a *optionsAudit) slider(sc *e2eScenario, id uint, fraction float64) {
	var startupFX int
	if id == 351 {
		sc.add(0, "audit FX startup value before slider", func() {
			startupFX = configuredVolume_4866A0(VolumeFX)
		})
	}
	a.dragSlider(sc, id, fraction, func() *gui.Window { return a.root().ChildByID(id) })
	sc.add(0, "", func() {
		win := a.root().ChildByID(id)
		if win == nil || win.WidgetData == nil {
			return
		}
		data := (*gui.SliderData)(win.WidgetData)
		want := float64(data.Min) + fraction*float64(data.Max-data.Min)
		tolerance := float64(data.Max-data.Min)/60 + 1
		if (id == legacy.OptionsGammaSliderID || id == legacy.OptionsSensitivitySliderID) && (fraction == 0 || fraction == 1) {
			tolerance = 0
		}
		a.check(math.Abs(float64(data.Value)-want) <= tolerance,
			fmt.Sprintf("slider %d input", id), fmt.Sprintf("range=%d..%d value=%d want=%.2f", data.Min, data.Max, data.Value, want))
		switch id {
		case legacy.OptionsGammaSliderID:
			want := gammaMin + (gammaMax-gammaMin)*float32(data.Value)/100
			a.check(math.Abs(float64(getGamma()-want)) < 0.0001, "gamma applied", fmt.Sprintf("got=%g want=%g", getGamma(), want))
			a.check(getGammaSlider() == int(data.Value), "gamma restores slider position", fmt.Sprintf("actual=%d want=%d", getGammaSlider(), data.Value))
			a.check(math.Abs(viper.GetFloat64(configVideoGamma)-float64(getGamma())) < 0.0001,
				"gamma persistence value", fmt.Sprintf("yaml=%g live=%g", viper.GetFloat64(configVideoGamma), getGamma()))
		case legacy.OptionsSensitivitySliderID:
			want := float32(math.Pow(10, float64(data.Value)/50-1))
			a.check(math.Abs(float64(noxClient.GetSensitivity()-want)) < 0.0001,
				"sensitivity applied", fmt.Sprintf("got=%g want=%g", noxClient.GetSensitivity(), want))
		case 351, 352, 353:
			ind := VolumeControl(id - 351)
			current, target, enabled := optionsAuditVolume(ind)
			// Mock AIL timers do not tick: Target verifies the GUI command,
			// while Current and physical playback are deliberately not asserted.
			a.check(data.Min == 0 && data.Max == VolumeMax && target == int(data.Value),
				fmt.Sprintf("volume %d target applied", ind), fmt.Sprintf("current=%d target=%d startupGain=%d slider=%d max=%d enabled=%t", current, target, configuredVolume_4866A0(ind), data.Value, data.Max, enabled))
			a.check(enabled == (data.Value != 0), fmt.Sprintf("volume %d zero/enable link", ind), fmt.Sprintf("value=%d enabled=%t", data.Value, enabled))
			if ind == VolumeFX {
				// This scalar is the saved startup setting, not live source gain.
				// The Target/enable checks above observe the GUI command; actual
				// native source mixing is covered by the OpenAL integration tests.
				a.check(configuredVolume_4866A0(VolumeFX) == startupFX, "FX startup value preserved", fmt.Sprintf("before=%d after=%d liveTarget=%d", startupFX, configuredVolume_4866A0(VolumeFX), target))
			}
		}
	})
}

func (sc *e2eScenario) AuditClientOptions(mode int, name string) {
	if mode != 0 && mode != 1 {
		panic(fmt.Sprintf("invalid options audit mode %d: use 0 (menu) or 1 (in-game)", mode))
	}
	a := &optionsAudit{mode: mode}
	var gamePlayer *client.Drawable
	if mode == 1 {
		sc.Key(keybind.KeyEsc, "audit open pause menu")
		sc.Wait(60, "")
		a.clickWindow(sc, "pause menu Options", func() *gui.Window { return noxClient.GUI.ChildByID(9005) })
		sc.Wait(80, "")
	}
	sc.add(0, name, func() {
		root := a.root()
		gamePlayer = noxClient.ClientPlayerUnit()
		a.check(root != nil && optionsAuditEnabled(root), "root available", fmt.Sprintf("window=%p state=%d", root, noxClient.GameGetStateCode()))
		a.checkVideoLabelColors()
		a.checkAdvancedVideoLayout()
		e2eLog.Printf("OPTIONS AUDIT NOTE: audio validation checks requested volume and mute flags, not audible playback; mock AIL timers and buffers are inactive")
		for id := uint(351); id <= 353; id++ {
			win := root.ChildByID(id)
			if win == nil || win.WidgetData == nil {
				a.check(false, fmt.Sprintf("volume %d initialized", id), "missing widget")
				continue
			}
			data := (*gui.SliderData)(win.WidgetData)
			vol, _, enabled := optionsAuditVolume(VolumeControl(id - 351))
			check := root.ChildByID(id + 10)
			checked := check != nil && check.DrawData().StateFlags&4 != 0
			a.check(data.Min == 0 && data.Max == VolumeMax && int(data.Value) == vol && checked == enabled,
				fmt.Sprintf("volume %d initialized", id), fmt.Sprintf("range=%d..%d value=%d timer=%d checked=%t enabled=%t", data.Min, data.Max, data.Value, vol, checked, enabled))
		}
	})
	ids := []uint{2051, 2050, 2012, 2014, 2015, 2016, 2017, 2020, 2021, 2022, 2031, 2032, 2033, 2041, 2040, 2052}
	for _, id := range ids {
		var before bool
		sc.add(0, "", func() {
			before = optionsAuditVideoValue(id)
			win := a.root().ChildByID(id)
			a.check(optionsAuditEnabled(win) && (win.DrawData().StateFlags&4 != 0) == before,
				fmt.Sprintf("video %d initial", id), fmt.Sprintf("state=%t window=%p", before, win))
		})
		a.click(sc, id)
		sc.add(0, "", func() {
			live := optionsAuditVideoValue(id)
			win := a.root().ChildByID(id)
			checked := win != nil && win.DrawData().StateFlags&4 != 0
			a.check(live != before && checked == live, fmt.Sprintf("video %d toggled", id), fmt.Sprintf("before=%t live=%t checked=%t", before, live, checked))
			if id == 2033 {
				a.check(texturedFloors_5ACD4C == live, "floor renderer linked", fmt.Sprintf("draw=%t option=%t", texturedFloors_5ACD4C, live))
			}
			if id == 2040 {
				a.check(renderGUIPreference_59ABC0 == live, "GUI renderer linked", fmt.Sprintf("draw=%t option=%t", renderGUIPreference_59ABC0, live))
			}
			if id == 2051 || id == 2050 {
				key := configVideoFiltering
				if id == 2050 {
					key = configVideoStretch
				}
				a.check(viper.GetBool(key) == live, fmt.Sprintf("video %d persistence value", id), fmt.Sprintf("key=%s stored=%t live=%t", key, viper.GetBool(key), live))
				if id == 2050 {
					a.check(configDirty, "stretch schedules configuration save", "live GUI toggle; E2E still suppresses disk writes")
				}
			} else if key := optionsAuditLegacyVideoKey(id); key != "" {
				var section cfg.Section
				writeLegacyConfigSettings_4332E0(&section)
				got, present := section.Get(key)
				a.check(present && got == fmt.Sprint(bool2int(live)), fmt.Sprintf("video %d persistence value", id), fmt.Sprintf("key=%s present=%t serialized=%q live=%t", key, present, got, live))
			} else {
				e2eLog.Printf("OPTIONS AUDIT NOTE: mode=%d video %d is session-only; no original legacy persistence key; live=%t (not a disk round-trip claim)", a.mode, id, live)
			}
		})
		a.click(sc, id)
		sc.add(0, "", func() {
			live := optionsAuditVideoValue(id)
			a.check(live == before, fmt.Sprintf("video %d restored by click", id), fmt.Sprintf("live=%t original=%t", live, before))
		})
	}
	for i, res := range originalResolutionOptions {
		id := uint(legacy.OptionsResolutionFirstID + i)
		a.click(sc, id)
		sc.add(0, "", func() {
			win := a.root().ChildByID(id)
			checked := win != nil && win.DrawData().StateFlags&4 != 0
			stored := image.Pt(viper.GetInt(configVideoWidth), viper.GetInt(configVideoHeight))
			a.check(checked && guiOptionsRes == res && stored == res, fmt.Sprintf("resolution %d selected", id),
				fmt.Sprintf("checked=%t pending=%v yaml=%v want=%v", checked, guiOptionsRes, stored, res))
			if mode == 1 {
				a.gameResolution(res, gamePlayer, id)
			} else if !noxClient.Win.IsFullScreen() {
				a.check(noxPixBuffer.img.Size() == videoGetMenuMode(), "menu canvas keeps its size",
					fmt.Sprintf("canvas=%v selected=%v", noxPixBuffer.img.Size(), res))
			}
		})
	}
	var savedWindowMode string
	sc.add(0, "audit window-mode save checkpoint", func() {
		var section cfg.Section
		writeLegacyConfigSettings_4332E0(&section)
		savedWindowMode = sectionValueOptionsAudit(section, "Fullscreen")
	})
	for _, fullscreen := range []bool{false, true, false} {
		id, peerID := uint(legacy.OptionsWindowedID), uint(legacy.OptionsFullscreenID)
		if fullscreen {
			id, peerID = peerID, id
		}
		a.click(sc, id)
		sc.add(0, "", func() {
			want := bool2int(fullscreen)
			win := a.root().ChildByID(id)
			peer := a.root().ChildByID(peerID)
			selected := optionsAuditEnabled(win) && win.DrawData().StateFlags&4 != 0
			exclusive := optionsAuditEnabled(peer) && peer.DrawData().StateFlags&4 == 0
			a.check(nox_video_getFullScreen() == want && selected && exclusive, fmt.Sprintf("window mode %d", id),
				fmt.Sprintf("got=%d want=%d selected=%t exclusive=%t", nox_video_getFullScreen(), want, selected, exclusive))
			color8 := a.root().ChildByID(legacy.OptionsColor8BitID)
			color16 := a.root().ChildByID(legacy.OptionsColor16BitID)
			a.check(color8 != nil && !color8.GetFlags().IsHidden() && !color8.GetFlags().IsEnabled() &&
				color8.DrawData().StateFlags&4 == 0 && optionsAuditEnabled(color16) && color16.DrawData().StateFlags&4 != 0,
				"window mode keeps the available 16-bit color depth selected", fmt.Sprintf("mode=%d", want))
			lastResolutionID := uint(legacy.OptionsResolutionLastID)
			resolution := a.root().ChildByID(lastResolutionID)
			a.check(resolution != nil && resolution.DrawData().StateFlags&4 != 0, "window mode preserves resolution selection", fmt.Sprintf("mode=%d resolution=%d", want, lastResolutionID))
			var section cfg.Section
			writeLegacyConfigSettings_4332E0(&section)
			// The close callback synchronizes the save checkpoint.
			a.check(sectionValueOptionsAudit(section, "Fullscreen") == savedWindowMode, "open window mode preserves save checkpoint",
				fmt.Sprintf("live=%d serialized=%q checkpoint=%q", nox_video_getFullScreen(), sectionValueOptionsAudit(section, "Fullscreen"), savedWindowMode))
		})
	}
	if mode == 1 {
		a.click(sc, legacy.OptionsFullscreenID)
		a.click(sc, legacy.OptionsResolutionFirstID)
		sc.add(0, "audit live fullscreen resolution", func() {
			a.check(noxClient.Win.IsFullScreen(), "fullscreen stays active during resolution change", "")
			a.gameResolution(originalResolutionOptions[0], gamePlayer, legacy.OptionsResolutionFirstID)
		})
		a.click(sc, legacy.OptionsWindowedID)
		sc.add(0, "audit live return to windowed mode", func() {
			a.check(!noxClient.Win.IsFullScreen(), "return to windowed after fullscreen resolution", "")
			a.gameResolution(originalResolutionOptions[0], gamePlayer, legacy.OptionsWindowedID)
			a.checkVideoLabelColors()
		})
	}
	sc.Screen(fmt.Sprintf("options audit resolution selection mode %d", mode))
	for i, percent := range []int{65, 75, 85, 100} {
		id := uint(311 + i)
		a.click(sc, id)
		sc.add(0, "", func() {
			selected := true
			for other := uint(311); other <= 314; other++ {
				button := a.root().ChildByID(other)
				selected = selected && optionsAuditEnabled(button) && (button.DrawData().StateFlags&4 != 0) == (other == id)
			}
			cut := viewportCutPercent_4766D0()
			var section cfg.Section
			writeLegacyConfigSettings_4332E0(&section)
			stored := sectionValueOptionsAudit(section, "VideoSize")
			a.check(selected && cut == percent && stored == fmt.Sprint(percent), fmt.Sprintf("game window size %d%%", percent),
				fmt.Sprintf("selected=%t live=%d saved=%q", selected, cut, stored))
			if mode == 1 {
				size := noxPixBuffer.img.Size()
				want := image.Pt((size.X-percent*size.X/100)/2&^3, (size.Y-percent*size.Y/100)/2)
				got := noxClient.Viewport().Screen.Min
				a.check(got == want, "game window size updates the view", fmt.Sprintf("origin=%v want=%v", got, want))
			}
		})
	}
	for _, id := range []uint{legacy.OptionsGammaSliderID, legacy.OptionsSensitivitySliderID, 351, 352, 353} {
		for _, value := range []float64{0, .5, 1, .3} {
			a.slider(sc, id, value)
		}
	}
	for _, id := range []uint{361, 362, 363} {
		ind := VolumeControl(id - 361)
		var before bool
		sc.add(0, "", func() { _, _, before = optionsAuditVolume(ind) })
		a.click(sc, id)
		sc.add(0, "", func() {
			_, _, enabled := optionsAuditVolume(ind)
			win := a.root().ChildByID(id)
			checked := win != nil && win.DrawData().StateFlags&4 != 0
			a.check(enabled != before && enabled == checked, fmt.Sprintf("mute %d toggled", id), fmt.Sprintf("before=%t enabled=%t checked=%t", before, enabled, checked))
		})
		a.click(sc, id)
	}
	sc.Screen(fmt.Sprintf("options audit controls mode %d", mode))
	var extensions [3]bool
	extensionIDs := [3]uint{smoothImageCheckboxID, stretchImageCheckboxID, noSoftLightCheckboxID}
	a.click(sc, 311)
	sc.add(0, "", func() {
		for i, id := range extensionIDs {
			extensions[i] = optionsAuditVideoValue(id)
		}
	})
	a.click(sc, legacy.OptionsAutoConfigID)
	sc.add(0, "", func() {
		root := a.root()
		cut := viewportCutPercent_4766D0()
		var sizeID uint
		switch cut {
		case 75:
			sizeID = 312
		case 85:
			sizeID = 313
		case 100:
			sizeID = 314
		}
		size := root.ChildByID(sizeID)
		a.check(sizeID != 0 && size != nil && size.DrawData().StateFlags&4 != 0,
			"Auto Config applies the preset game window", fmt.Sprintf("size=%d", cut))
		for _, opt := range []struct {
			id   uint
			want bool
		}{{renderBubblesCheckboxID, cut == 100}, {renderGUICheckboxID, true}} {
			win := root.ChildByID(opt.id)
			a.check(optionsAuditVideoValue(opt.id) == opt.want && win != nil && (win.DrawData().StateFlags&4 != 0) == opt.want,
				fmt.Sprintf("Auto Config applies option %d", opt.id), fmt.Sprintf("want=%t", opt.want))
		}
		for i, id := range extensionIDs {
			win := root.ChildByID(id)
			a.check(optionsAuditVideoValue(id) == extensions[i] && win != nil && (win.DrawData().StateFlags&4 != 0) == extensions[i],
				fmt.Sprintf("Auto Config retains OpenNox option %d", id), "")
		}
	})
	a.click(sc, 341)
	sc.Wait(100, "")
	sc.add(0, "", func() {
		win := noxClient.GUI.ChildByID(900)
		a.check(optionsAuditEnabled(win), "input configuration opened", fmt.Sprintf("window=%p state=%d", win, noxClient.GameGetStateCode()))
	})
	sc.Screen(fmt.Sprintf("options audit input mode %d", mode))
	a.input(sc)
	if mode == 0 {
		sc.Key(keybind.KeyEsc, "audit leave main options")
		sc.Wait(80, "")
		sc.add(0, "", func() {
			a.check(a.root() == nil && noxClient.GameGetStateCode() == client.StateMainMenu, "escape closes options", fmt.Sprintf("window=%p state=%d", a.root(), noxClient.GameGetStateCode()))
		})
		a.clickWindow(sc, "reopen main options after Escape", func() *gui.Window {
			options := noxClient.GUI.ChildByID(151)
			ready := noxClient.GameGetStateCode() == client.StateMainMenu && optionsAuditEnabled(options)
			a.check(ready, "main menu Options available after Escape", fmt.Sprintf("window=%p state=%d", options, noxClient.GameGetStateCode()))
			if ready {
				return options
			}
			return nil
		})
		sc.Wait(80, "")
		a.clickWindow(sc, "close reopened options with Back", func() *gui.Window {
			back := noxClient.GUI.ChildByID(152)
			ready := noxClient.GameGetStateCode() == client.StateOptions && optionsAuditEnabled(a.root()) && optionsAuditEnabled(back)
			a.check(ready, "Back available in reopened options", fmt.Sprintf("window=%p state=%d", back, noxClient.GameGetStateCode()))
			if ready {
				return back
			}
			return nil
		})
		sc.Wait(80, "")
		sc.add(0, "", func() {
			a.check(a.root() == nil && noxClient.GameGetStateCode() == client.StateMainMenu, "Back closes options", fmt.Sprintf("window=%p state=%d", a.root(), noxClient.GameGetStateCode()))
			var section cfg.Section
			writeLegacyConfigSettings_4332E0(&section)
			// E2E intentionally suppresses actual resolution changes in the
			// legacy close path. Do not turn that guard into a false failure.
			e2eLog.Printf("OPTIONS AUDIT NOTE: mode=%d resolution on return actual=%v requested=%v legacy=%q; E2E resolution application and disk writes are suppressed", a.mode, noxClient.configuredGameResolution(), guiOptionsRes, sectionValueOptionsAudit(section, "VideoMode"))
		})
		sc.Screen("options audit Back returned to menu")
	} else {
		a.click(sc, 371)
		sc.Wait(40, "")
		sc.add(0, "", func() {
			a.check(!optionsAuditEnabled(a.root()), "in-game Close hides options", fmt.Sprintf("window=%p", a.root()))
		})
	}
	sc.add(0, "client options audit summary", func() {
		e2eLog.Printf("OPTIONS AUDIT SUMMARY: mode=%d passed=%d failed=%d", mode, a.passed, a.failed)
		if a.failed != 0 {
			e2eError(fmt.Errorf("client options audit: %d failed checks (%d passed)", a.failed, a.passed))
		}
	})
}

func optionsAuditListText(win *gui.Window, index int) string {
	if win == nil || win.WidgetData == nil {
		return ""
	}
	data := (*gui.ScrollListBoxData)(win.WidgetData)
	if data.Items == nil || index < 0 || index >= int(data.ItemCount) {
		return ""
	}
	return alloc.GoString16(&unsafe.Slice(data.Items, int(data.ItemCount))[index].Text[0])
}

func optionsAuditListFirst(win *gui.Window) int {
	if win == nil || win.WidgetData == nil {
		return 0
	}
	data := (*gui.ScrollListBoxData)(win.WidgetData)
	return optionsAuditListFirstAtOffset(data, uint32(data.ScrollOffset))
}

func optionsAuditListFirstAtOffset(data *gui.ScrollListBoxData, offset uint32) int {
	if data.Items == nil {
		return 0
	}
	for i, item := range unsafe.Slice(data.Items, int(data.ItemCount)) {
		if item.ContentBottom > offset {
			return i
		}
	}
	return 0
}

func optionsAuditInputColumnFirst(data *gui.ScrollListBoxData, ownerRow int) int {
	// 004A39C7 clamps the requested row to this column's own viewport.
	limit := uint32(max(int(data.ContentHeight)-int(data.ViewportHeight), 0))
	return min(ownerRow, optionsAuditListFirstAtOffset(data, limit))
}

func (a *optionsAudit) inputScroll(root *gui.Window, label string) {
	first := optionsAuditListFirst(root.ChildByID(910))
	reference := root.ChildByID(911)
	referenceRow := optionsAuditListFirst(reference)
	offset := (*gui.ScrollListBoxData)(reference.WidgetData).ScrollOffset
	for _, id := range []uint{911, 912, 913} {
		win := root.ChildByID(id)
		data := (*gui.ScrollListBoxData)(win.WidgetData)
		row := optionsAuditListFirst(win)
		want := optionsAuditInputColumnFirst(data, first)
		a.check(row == want && row == referenceRow && data.ScrollOffset == offset,
			fmt.Sprintf("input %s synchronized %d", label, id),
			fmt.Sprintf("parentRow=%d columnRow=%d expectedRow=%d columnOffset=%d referenceOffset=%d",
				first, row, want, data.ScrollOffset, offset))
	}
}

func (a *optionsAudit) input(sc *e2eScenario) {
	var available bool
	var originalPrimary string
	root := func() *gui.Window { return noxClient.GUI.ChildByID(900) }
	sc.add(0, "audit input configuration controls", func() {
		available = optionsAuditEnabled(root())
		if !available {
			e2eLog.Printf("OPTIONS AUDIT NOTE: mode=%d input configuration controls not reachable", a.mode)
			return
		}
		for _, id := range []uint{910, 911, 912, 913} {
			win := root().ChildByID(id)
			if win == nil || win.WidgetData == nil {
				a.check(false, fmt.Sprintf("input list %d populated", id), "missing widget")
				continue
			}
			data := (*gui.ScrollListBoxData)(win.WidgetData)
			a.check(data.ItemCount > 0, fmt.Sprintf("input list %d populated", id), fmt.Sprintf("count=%d first=%q", data.ItemCount, optionsAuditListText(win, 0)))
		}
		originalPrimary = optionsAuditListText(root().ChildByID(912), 0)
	})
	inputWin := func(id uint) func() *gui.Window {
		return func() *gui.Window {
			if !available {
				return nil
			}
			return root().ChildByID(id)
		}
	}
	// Return from Middle to Left so Left is tested as an actual setting change,
	// not only as a click on the already-selected startup default.
	for _, id := range []uint{971, 972, 973, 971} {
		sc.add(0, "", func() {
			if available {
				a.check(optionsAuditEnabled(root().ChildByID(id)), fmt.Sprintf("input pickup %d available", id), "mouse pickup selector")
			}
		})
		a.clickWindow(sc, fmt.Sprintf("input pickup %d", id), inputWin(id))
		sc.add(0, "", func() {
			if !available || !optionsAuditEnabled(root().ChildByID(id)) {
				return
			}
			want := int(id - 971)
			var section cfg.Section
			writeLegacyConfigBindings_42CDF0(&section)
			win := root().ChildByID(id)
			checked := win != nil && win.DrawData().StateFlags&4 != 0
			exclusive := true
			for _, other := range []uint{971, 972, 973} {
				peer := root().ChildByID(other)
				exclusive = exclusive && peer != nil && (peer.DrawData().StateFlags&4 != 0) == (other == id)
			}
			serialized := sectionValueOptionsAudit(section, "MousePickup")
			a.check(int(legacy.PickupMouseButton_430AF0()) == want && checked && exclusive && serialized == noxMouseSelectOpt[want],
				fmt.Sprintf("input pickup %d applied", id), fmt.Sprintf("live=%d checked=%t exclusive=%t serialized=%q", legacy.PickupMouseButton_430AF0(), checked, exclusive, serialized))
		})
	}
	for _, id := range []uint{933, 931} {
		a.clickWindow(sc, "input select right pickup before reload", inputWin(972))
		a.rebind(sc, &available, 912, keybind.KeyF10)
		a.clickWindow(sc, fmt.Sprintf("input defaults/reset %d", id), inputWin(id))
		sc.add(0, "", func() {
			if !available {
				return
			}
			win := root().ChildByID(911)
			data := (*gui.ScrollListBoxData)(win.WidgetData)
			got := optionsAuditListText(root().ChildByID(912), 0)
			a.check(data.ItemCount > 0 && got == originalPrimary,
				fmt.Sprintf("input defaults/reset %d discards unapplied edit", id), fmt.Sprintf("count=%d primary=%q original=%q", data.ItemCount, got, originalPrimary))
			left := root().ChildByID(971).DrawData().StateFlags&4 != 0
			right := root().ChildByID(972).DrawData().StateFlags&4 != 0
			a.check(legacy.PickupMouseButton_430AF0() == 0 && left && !right,
				fmt.Sprintf("input defaults/reset %d restores pickup selection", id), fmt.Sprintf("left=%t right=%t", left, right))
			e2eLog.Printf("OPTIONS AUDIT NOTE: E2E uses deterministic hotkeys for both nox.cfg and default.cfg; original defaults and disk reset require a separate configuration round trip")
		})
	}
	for _, wheel := range []int{-1, 1} {
		sc.add(0, "audit input wheel scroll", func() {
			if available {
				optionsAuditMove(root().ChildByID(912).GlobalPos().Add(image.Pt(20, 25)))
			}
		})
		sc.add(1, "", func() {
			if available {
				e2eQueueRawInput(&seat.MouseWheelEvent{Wheel: wheel})
			}
		})
		sc.add(5, "", func() {
			if available {
				a.inputScroll(root(), "wheel")
				first := optionsAuditListFirst(root().ChildByID(910))
				a.check(first == bool2int(wheel < 0), "input wheel scrolls one row", fmt.Sprintf("wheel=%d row=%d", wheel, first))
			}
		})
	}
	for _, id := range []uint{922, 922, 922, 921, 921, 921} {
		a.clickWindow(sc, fmt.Sprintf("input scroll %d", id), inputWin(id))
		sc.add(0, "", func() {
			if !available {
				return
			}
			first := (*gui.ScrollListBoxData)(root().ChildByID(910).WidgetData).ScrollOffset
			a.inputScroll(root(), fmt.Sprintf("scroll %d", id))
			if id == 922 {
				a.check(first > 0, "input down scroll moved", fmt.Sprintf("offset=%d", first))
			}
		})
	}
	for _, fraction := range []float64{.5, 0, 1} {
		a.dragSlider(sc, 920, fraction, inputWin(920))
		sc.add(0, "", func() {
			if !available {
				return
			}
			first := (*gui.ScrollListBoxData)(root().ChildByID(910).WidgetData).ScrollOffset
			a.inputScroll(root(), "scrollbar")
			a.check((fraction == 1 && first == 0) || (fraction != 1 && first > 0), "input scrollbar moved", fmt.Sprintf("offset=%d fraction=%.2f", first, fraction))
		})
	}
	var event keybind.Event
	sc.add(0, "audit first event identity", func() {
		if !available {
			return
		}
		for _, ev := range keyBinding.Events() {
			if ev.Event != keybind.EventToggleQuitMenu {
				event = ev.Event
				break
			}
		}
	})
	a.rebind(sc, &available, 912, keybind.KeyF10)
	a.rebind(sc, &available, 913, keybind.KeyF11)
	a.rebind(sc, &available, 913, keybind.KeyEsc)
	exitID, exitName := optionsAuditInputExitControl(a.mode)
	sc.add(0, "audit input exit control", func() {
		if !available {
			return
		}
		button := root().ChildByID(932)
		if a.mode == 0 {
			a.check(button != nil && !button.GetFlags().Has(gui.StatusEnabled) && button.DrawData().Text() == "",
				"menu input centre button disabled and blank", fmt.Sprintf("window=%p", button))
		} else {
			want := noxClient.Strings().GetString("WindowDir:Back")
			a.check(optionsAuditEnabled(button) && button.DrawData().Text() == want, "in-game input Back available", fmt.Sprintf("window=%p caption=%q", button, want))
		}
	})
	a.clickWindow(sc, "input "+exitName, func() *gui.Window {
		if !available {
			return nil
		}
		if a.mode == 0 {
			return noxClient.GUI.ChildByID(exitID)
		}
		return root().ChildByID(exitID)
	})
	// The shell exits InputCfg and then animates a new Options window in.
	sc.Wait(80, "")
	sc.add(0, "", func() {
		if !available {
			return
		}
		a.check(noxClient.ctrl.hasDefBinding(event, keybind.KeyF10), "input "+exitName+" updates binding", fmt.Sprintf("event=%v title=%q", event, noxClient.ctrl.BindingTitle_42E8E0(event, 1)))
		a.check(noxClient.ctrl.hasDefBinding(event, keybind.KeyF11), "input "+exitName+" updates secondary binding", fmt.Sprintf("event=%v", event))
		a.check(!optionsAuditEnabled(root()) && optionsAuditEnabled(a.root()), "input "+exitName+" returns to options", fmt.Sprintf("input=%p options=%p", root(), a.root()))
		var section cfg.Section
		writeLegacyConfigBindings_42CDF0(&section)
		for _, key := range []keybind.Key{keybind.KeyF10, keybind.KeyF11} {
			got, present := section.Get(key.String())
			a.check(present && got != "", "input binding serialized", fmt.Sprintf("key=%s present=%t event=%q", key, present, got))
		}
	})
	if a.mode == 0 {
		sc.Screen("options audit input Back applied")
		a.clickWindow(sc, "reopen input after Back", func() *gui.Window {
			if !optionsAuditEnabled(a.root()) {
				return nil
			}
			return a.root().ChildByID(341)
		})
		sc.Wait(100, "")
		sc.add(0, "audit input bindings after reopening", func() {
			available = optionsAuditEnabled(root())
			a.check(available, "input configuration reopened", fmt.Sprintf("window=%p state=%d", root(), noxClient.GameGetStateCode()))
			if !available {
				return
			}
			for _, binding := range []struct {
				column uint
				key    keybind.Key
			}{{912, keybind.KeyF10}, {913, keybind.KeyF11}} {
				got, want := optionsAuditListText(root().ChildByID(binding.column), 0), binding.key.Title(noxClient.Strings())
				a.check(got == want, "input Back binding survives reopen", fmt.Sprintf("column=%d title=%q want=%q", binding.column, got, want))
			}
		})
		a.rebind(sc, &available, 912, keybind.KeyF9)
		a.rebind(sc, &available, 913, keybind.KeyF12)
		sc.add(0, "audit input focus before Escape", func() {
			e2eLog.Printf("OPTIONS AUDIT NOTE: mode=%d before input Escape focus=%p capture=%p prompt=%p animation_global=%d", a.mode,
				noxClient.GUI.Focused(), noxClient.GUI.Captured(), noxClient.GUI.ChildByID(980), gui.AnimGlobalState())
		})
		sc.Key(keybind.KeyEsc, "audit leave input with Escape")
		sc.Wait(80, "")
		sc.add(0, "audit input Escape applied", func() {
			if !available {
				return
			}
			for _, key := range []keybind.Key{keybind.KeyF9, keybind.KeyF12} {
				a.check(noxClient.ctrl.hasDefBinding(event, key), "input Escape updates binding", fmt.Sprintf("key=%s event=%v", key, event))
			}
			for _, key := range []keybind.Key{keybind.KeyF10, keybind.KeyF11} {
				a.check(!noxClient.ctrl.hasDefBinding(event, key), "input Escape replaces previous binding", fmt.Sprintf("key=%s event=%v", key, event))
			}
			a.check(root() == nil && optionsAuditEnabled(a.root()) && noxClient.GameGetStateCode() == client.StateOptions,
				"input Escape returns to options", fmt.Sprintf("input=%p options=%p state=%d", root(), a.root(), noxClient.GameGetStateCode()))
		})
		sc.Screen("options audit input Escape exit attempt")
		// Preserve the Escape failures above, but use real Back input if needed
		// so one failed route does not prevent the later options-close checks.
		a.clickWindow(sc, "input Back fallback after Escape", func() *gui.Window {
			if !optionsAuditEnabled(root()) {
				return nil
			}
			return noxClient.GUI.ChildByID(152)
		})
		sc.Wait(80, "")
		sc.add(0, "audit input return after exit attempts", func() {
			if !available {
				return
			}
			a.check(root() == nil && optionsAuditEnabled(a.root()) && noxClient.GameGetStateCode() == client.StateOptions,
				"input exit attempts return to options", fmt.Sprintf("input=%p options=%p state=%d", root(), a.root(), noxClient.GameGetStateCode()))
			for _, key := range []keybind.Key{keybind.KeyF9, keybind.KeyF12} {
				a.check(noxClient.ctrl.hasDefBinding(event, key), "input exit attempts apply binding", fmt.Sprintf("key=%s event=%v", key, event))
			}
		})
	}
}

func (a *optionsAudit) rebind(sc *e2eScenario, available *bool, column uint, key keybind.Key) {
	var ready, prompted bool
	var before string
	root := func() *gui.Window { return noxClient.GUI.ChildByID(900) }
	sc.add(0, fmt.Sprintf("audit rebind column %d to %s", column, key), func() {
		if !*available {
			return
		}
		win := root().ChildByID(column)
		ready = optionsAuditEnabled(win) && win.WidgetData != nil
		if !ready {
			a.check(false, "input binding column available", fmt.Sprintf("column=%d", column))
			return
		}
		before = optionsAuditListText(win, 0)
		data := (*gui.ScrollListBoxData)(win.WidgetData)
		optionsAuditMove(win.GlobalPos().Add(image.Pt(8, int(data.LineHeight)/2)))
	})
	for _, pressed := range []bool{true, false} {
		sc.add(1, "", func() {
			if ready {
				e2eQueueRawInput(&seat.MouseButtonEvent{Button: seat.MouseButtonLeft, Pressed: pressed})
			}
		})
	}
	sc.Wait(15, "")
	sc.add(0, "", func() {
		if ready {
			prompt := noxClient.GUI.ChildByID(980)
			prompted = optionsAuditEnabled(prompt)
			a.check(prompted, "input rebind prompt opens", fmt.Sprintf("column=%d", column))
			if prompted {
				label := prompt.ChildByID(981)
				want := noxClient.Strings().GetString("InputCfg.wnd:PressKey") + "\n'" + optionsAuditListText(root().ChildByID(911), 0) + "'"
				if label == nil || label.WidgetData == nil {
					a.check(false, "input rebind prompt text", "missing label")
				} else {
					got := alloc.GoString16((*gui.StaticTextData)(label.WidgetData).Text)
					a.check(got == want, "input rebind prompt text", fmt.Sprintf("got=%q want=%q", got, want))
				}
			}
		}
	})
	for _, pressed := range []bool{true, false} {
		sc.add(1, "", func() {
			if prompted {
				e2eQueueRawInput(&seat.KeyboardEvent{Key: key, Pressed: pressed})
			}
		})
	}
	sc.Wait(15, "")
	sc.add(0, "", func() {
		if !prompted {
			return
		}
		got := optionsAuditListText(root().ChildByID(column), 0)
		want, label := key.Title(noxClient.Strings()), "input key captured"
		if key == keybind.KeyEsc {
			want, label = before, "input rebind cancellation preserves binding"
		}
		a.check(!optionsAuditEnabled(noxClient.GUI.ChildByID(980)) && got == want, label, fmt.Sprintf("column=%d title=%q want=%q", column, got, want))
	})
}

func sectionValueOptionsAudit(section cfg.Section, key string) string {
	value, _ := section.Get(key)
	return value
}
