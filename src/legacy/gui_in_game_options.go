package legacy

import (
	"image"
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var inGameOptionsWindows struct {
	root        *gui.Window                           // PE32 00714210. Cleared at 004AE3BE.
	audioChecks [optionsAudioChannelCount]*gui.Window // PE32 effects 00714218, dialog 00714220, music 0071421C.
}

var (
	inGameOptionsProcC      unsafe.Pointer
	gameInputWindow_716EA0  *gui.Window // GAME.EXE 004C3772 stores the in-game InputCfg root.
	shellInputWindow_748140 *gui.Window // GAME.EXE 004CB89C stores the shell InputCfg root.
)

func openInGameInputBindings_4C4260() {
	RefreshGameInputBindingLists_4C3B70()
	gameInputWindow_716EA0.ShowModal()
	SetCoopPaused_413A00(1)
}

func gameInputBindingsVisible_4C4280() bool {
	return gameInputWindow_716EA0 != nil && !gameInputWindow_716EA0.GetFlags().IsHidden()
}

func inGameOptionsVisible() bool {
	root := inGameOptionsWindows.root
	return root != nil && !root.GetFlags().IsHidden()
}

func inGameOptionsOrBindingsVisible_4AE3D0() bool {
	return inGameOptionsVisible() || gameInputBindingsVisible_4C4280()
}

func closeInGameOptions_4AD9B0(skip bool) bool {
	if !inGameOptionsVisible() {
		return false
	}
	SetCoopPaused_413A00(0)
	Dialogs.ClearDialogRequest_44D8F0()
	if !skip {
		Nox_video_applyOptions()
		WriteConfigLegacy("nox.cfg")
	}
	inGameOptionsWindows.root.Hide()
	if !skip {
		ToggleEscapeMenu_445C40()
	}
	return true
}

func showInGameOptions_4ADA40() int32 {
	SetCoopPaused_413A00(1)
	root := inGameOptionsWindows.root
	root.ShowModal()
	syncInGameVideoOptions(root)
	previous := GetClient().R2().TabWidth()
	GetClient().R2().SetTabWidth(15)
	return int32(previous)
}

func syncInGameVideoOptions(root *gui.Window) {
	Nox_video_setMenuOptions(root)
	syncOptionsDisplayMode(root)
	GetClient().GUIAdvVideoOptsLoad()
	cut := int32(Nox_video_getCutSize_4766D0())
	// GAME.EXE 004ADAB6 selects the radio without sending another resize event.
	selectOptionsViewportCutRadio(root, cut, 0)
}

func Nox_game_initOptionsInGame_4ADAD0() int {
	root := Nox_new_window_from_file("Options.wnd", InGameOptionsProc)
	inGameOptionsWindows.root = root
	if root == nil {
		return 0
	}
	if inGameOptionsProcC != nil {
		root.SetMessageProcC(inGameOptionsProcC)
	}
	root.AddCleanup(func() {
		if inGameOptionsWindows.root == root {
			inGameOptionsWindows.root = nil
			clear(inGameOptionsWindows.audioChecks[:])
		}
	})
	GetClient().NewGUIAdvOptsOn(root)
	for channel := int32(0); channel < optionsAudioChannelCount; channel++ {
		slider := inGameOptionsWindows.root.ChildByID(uint(optionsFirstAudioSliderID + channel))
		if slider == nil || slider.LastChildPtr == nil {
			return 0
		}
		slider.LastChildPtr.SizeVal = image.Pt(24, 20)
		highlight := Nox_xxx_gLoadImg("OptionsVolumeSliderLit").C()
		selected := Nox_xxx_gLoadImg("OptionsVolumeSliderLit").C()
		normal := Nox_xxx_gLoadImg("OptionsVolumeSlider").C()
		gui.SetChildButtonImages_4B5700(slider, nil, nil, normal, selected, highlight)
		slider.DispatchWindowMessage(gui.AsWindowEvent(gui.EventSliderSetRange, 0, 0x4000))
		// At 004ADB76, GAME.EXE resolves the live timer after the range message.
		volume := optionsAudioVolumeTimer(channel)
		if volume == nil {
			return 0
		}
		slider.DispatchWindowMessage(gui.AsWindowEvent(gui.EventSliderSetValue, uintptr(volume.Current>>16), 0))
		inGameOptionsWindows.audioChecks[channel] = inGameOptionsWindows.root.ChildByID(uint(optionsEffectsCheckboxID + channel))
		enabled := OptionsAudioEnabled4AA6B0(channel) == 1
		if check := inGameOptionsWindows.audioChecks[channel]; check != nil {
			check.DrawData().SetStateFlags(4, enabled)
		}
	}
	root = inGameOptionsWindows.root
	Nox_video_setMenuOptions(root)
	syncOptionsDisplayMode(root)
	for id := uint(320); id <= 330; id++ {
		if isOptionsResolutionID(int32(id)) {
			continue
		}
		if win := root.ChildByID(id); win != nil && win.DrawData().StateFlags&4 == 0 {
			win.Flags &^= gui.StatusEnabled
		}
	}

	// The resolution and window-mode controls are available during play.
	// Draw them directly with the Options artwork.
	left := (int(clientDisplayStorageNative.width) - root.Size().X) / 2
	root.SetPos(image.Pt(int(int32(left)), 0))
	root.AnchorToCanvas(gui.CanvasCenter, gui.CanvasStart)
	root.ChildByID(371).Show()
	root.Hide()
	return 1
}

func drawInGameOptionsShadedArea_4ADEF0(win *gui.Window, _ *gui.WindowData) int {
	pos, size := win.GlobalPos(), win.Size()
	GetClient().R2().DrawRectFilledAlpha(pos.X, pos.Y, size.X, size.Y)
	return 1
}

// InGameOptionsProc handles the Options.wnd events for the in-game menu.
func InGameOptionsProc(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	event := ev.EventCode()
	var sender *gui.Window
	var arg uintptr
	if event == gui.EventControlActivated || event == gui.EventSliderChanged || event == gui.EventSliderCommitted {
		first, second := ev.EventArgsC()
		sender, arg = (*gui.Window)(alloc.PointerFromNativeWord(first)), second
	}
	if result := dispatchInGameOptionsEvent_4ADF30(event, sender, arg); result != 0 {
		return gui.RawEventResp(uintptr(uint32(result)))
	}
	return nil
}

func dispatchInGameOptionsEvent_4ADF30(event int, sender *gui.Window, arg uintptr) int32 {
	switch event {
	case gui.EventControlMouseEnter:
		Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundShellSelect, 100)
		return 1
	case gui.EventControlActivated:
		id := int32(sender.ID())
		if isOptionsResolutionID(id) || (id >= 380 && id != OptionsAutoConfigID) {
			return int32(Nox_gui_menu_proc_ext(int(id)))
		}
		switch id {
		case OptionsAutoConfigID:
			syncInGameVideoOptions(inGameOptionsWindows.root)
		case optionsViewportCut65ID, optionsViewportCut75ID, optionsViewportCut85ID, optionsViewportCut100ID:
			Nox_draw_setCutSize_476700(optionsViewportCutPercent[id-optionsViewportCut65ID], 0)
		case OptionsWindowedID:
			Nox_video_setFullScreen(0)
		case OptionsFullscreenID:
			Nox_video_setFullScreen(1)
		case 341:
			closeInGameOptions_4AD9B0(false)
			ToggleEscapeMenu_445C40()
			openInGameInputBindings_4C4260()
		case optionsEffectsCheckboxID, optionsDialogCheckboxID, optionsMusicCheckboxID:
			activateOptionsAudioCheckbox(id)
		case 371:
			closeInGameOptions_4AD9B0(false)
		}
		Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundShellClick, 100)
		return 1
	case gui.EventSliderChanged, gui.EventSliderCommitted:
		if changeOptionsAudioSlider(event, sender, uint32(arg), &inGameOptionsWindows.audioChecks) || event == gui.EventSliderCommitted {
			return 0
		}
		value := int32(arg)
		switch int32(sender.ID()) {
		case OptionsGammaSliderID:
			Nox_video_setGammaSlider(int(value))
		case OptionsSensitivitySliderID:
			GetClient().SetSensitivity(float32(math.Pow(10, float64(float32(value)/50-1))))
		}
	}
	return 0
}

func destroyInGameOptions_4AE3B0() int32 {
	root := inGameOptionsWindows.root
	result := int32(-2)
	if GetClient().Cli().GUI.OwnsWindow(root) {
		root.Destroy()
		result = 0
	}
	inGameOptionsWindows.root = nil
	clear(inGameOptionsWindows.audioChecks[:])
	return result
}

func DestroyInGameOptions_4AE3B0() { destroyInGameOptions_4AE3B0() }

func ConsoleMenuVideoOptions(_, _ int, _ func(int) *uint16) bool {
	showInGameOptions_4ADA40()
	return true
}

const (
	VideoAngleYTableOffset_714224 = 1309840 // GAME.EXE 004AE763 reads the Y component.
	VideoAngleXTableOffset_714324 = 1310096 // GAME.EXE 004AE75C reads the X component 64 entries later.
)

func initTrigTable4AEE30() int64 {
	var out int64
	scale := math.Float64frombits(uint64(legacyWords.fixedPointScaleBits_5839A0))
	for i := 0; i < 320; i++ {
		angle := float64(i+192) * (*memmap.PtrFloat64(0x581450, 9768)) * (*memmap.PtrFloat64(0x581450, 9760))
		out = int64(math.Sin(angle) * scale)
		*memmap.PtrUint32(0x5D4594, uintptr(VideoAngleYTableOffset_714224+4*i)) = uint32(out)
	}
	return out
}

func InitVideoAngleTable_4AEE30() { initTrigTable4AEE30() }
