package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type shellOptionsIdentities struct {
	proc, startOut, doneOut, keyboardOut unsafe.Pointer
}

var (
	shellOptionsRoot_7141AC *gui.Window
	optionsAudioChecks      [optionsAudioChannelCount]*gui.Window // PE32 effects 007141B4, dialog 007141B8, music 007141BC.
)

func ShellOptionsRoot_7141AC() *gui.Window { return shellOptionsRoot_7141AC }

func OptionsNewWindow4AA6B0(name string) *gui.Window {
	proc := shellOptionsIDs.proc
	win := Nox_new_window_from_file(name, gui.WrapFuncC(proc))
	if win != nil {
		win.SetMessageProcC(proc)
	}
	return win
}

func OptionsStoreRoot4AA6B0(win *gui.Window) { shellOptionsRoot_7141AC = win }

func OptionsNewAdvanced4AA6B0(win *gui.Window) int32 {
	GetClient().NewGUIAdvOptsOn(win)
	return 1
}

func OptionsStartOut4AA6B0() unsafe.Pointer { return shellOptionsIDs.startOut }
func OptionsDoneOut4AA6B0() unsafe.Pointer  { return shellOptionsIDs.doneOut }

func optionsAudioChannel(channel int32) int32 {
	if channel == 0 || channel == 1 {
		return channel
	}
	return 2
}

func OptionsStoreCheckbox4AA6B0(channel int32, win *gui.Window) {
	optionsAudioChecks[optionsAudioChannel(channel)] = win
}

func OptionsCheckbox4AA6B0(channel int32) *gui.Window {
	return optionsAudioChecks[optionsAudioChannel(channel)]
}

// The stock operation at this point in construction returns zero.
func OptionsReturnNull4AA6B0(_ *gui.Window) {}

func OptionsInitVideo4AA6B0() { refreshShellOptionsVideo_4AAA70() }

func syncOptionsDisplayMode(root *gui.Window) {
	// GAME.EXE 004AAAE1 and 004ADDB5 select the current color depth.
	// GAME.EXE 004AAB18 checks 8-bit availability. The Go renderer uses 16-bit pixels.
	legacyWords.optionsRequestedDisplayDepth_5B1350 = 16
	if button := root.ChildByID(OptionsColor8BitID); button != nil {
		button.DrawData().SetStateFlags(4, false)
		button.SetEnabled(false)
	}
	root.ChildByID(OptionsColor16BitID).DispatchWindowMessage(gui.AsWindowEvent(gui.EventRadioButtonSelect, 0, 0))

	id := uint(OptionsWindowedID)
	if Nox_video_getFullScreen() != 0 {
		id = OptionsFullscreenID
	}
	root.ChildByID(id).DispatchWindowMessage(gui.AsWindowEvent(gui.EventRadioButtonSelect, 0, 0))
}

const shellOptionsViewportCutOffset_5B1354 = 0x5B1354 - 0x587000

func refreshShellOptionsVideo_4AAA70() uintptr {
	if shellOptionsRoot_7141AC == nil {
		return 0
	}
	Nox_video_setMenuOptions(shellOptionsRoot_7141AC)
	syncOptionsDisplayMode(shellOptionsRoot_7141AC)
	cut := int32(Nox_video_getCutSize_4766D0())
	*memmap.PtrUint32(0x587000, shellOptionsViewportCutOffset_5B1354) = uint32(cut)
	// GAME.EXE 004AABBE lets the menu radio selection notify its parent.
	if result := selectOptionsViewportCutRadio(shellOptionsRoot_7141AC, cut, 1); result != nil {
		return result.EventRespC()
	}
	return 0
}

// selectOptionsViewportCutRadio uses the signed cut ranges at 004AAB6E and 004ADA6B.
func selectOptionsViewportCutRadio(root *gui.Window, cut int32, notifyParent uintptr) gui.WindowEventResp {
	id := uint(optionsViewportCut100ID)
	switch {
	case cut <= 69:
		id = optionsViewportCut65ID
	case cut <= 79:
		id = optionsViewportCut75ID
	case cut <= 89:
		id = optionsViewportCut85ID
	}
	return root.ChildByID(id).DispatchWindowMessage(gui.AsWindowEvent(gui.EventRadioButtonSelect, notifyParent, 0))
}

func shellMenuOptionsEvent(event int, a, b uintptr) int32 {
	var sender *gui.Window
	if event == gui.EventControlActivated || event == gui.EventSliderChanged || event == gui.EventSliderCommitted {
		sender = (*gui.Window)(alloc.PointerFromNativeWord(a))
	}
	return dispatchMainMenuOptionsEvent_4AABE0(event, sender, b)
}

const (
	optionsViewportCut65ID   = 311
	optionsViewportCut75ID   = 312
	optionsViewportCut85ID   = 313
	optionsViewportCut100ID  = 314
	OptionsResolutionFirstID = 321 // 640 X 480 in Options.wnd.
	OptionsResolutionLastID  = 323 // 1024 X 768 in Options.wnd.
	OptionsColor8BitID       = 331 // 8 Bit Color in Options.wnd.
	OptionsColor16BitID      = 332 // 16 Bit Color in Options.wnd.
	OptionsFullscreenID      = 333 // OpenNox extension.
	OptionsWindowedID        = 334 // OpenNox extension.

	OptionsGammaSliderID       = 316  // OpenNox extension.
	OptionsSensitivitySliderID = 318  // OpenNox extension.
	OptionsAutoConfigID        = 2099 // Auto Config in AdVidOpt.wnd.
)

var optionsViewportCutPercent = [...]int{65, 75, 85, 100}

func isOptionsResolutionID(id int32) bool {
	return id >= OptionsResolutionFirstID && id <= OptionsResolutionLastID
}

func dispatchMainMenuOptionsEvent_4AABE0(event int, sender *gui.Window, arg uintptr) int32 {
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
			// GAME.EXE 004AAD73 refreshes the radios after Auto Config.
			refreshShellOptionsVideo_4AAA70()
		case optionsViewportCut65ID, optionsViewportCut75ID, optionsViewportCut85ID, optionsViewportCut100ID:
			Nox_video_setCutSize_4766A0(optionsViewportCutPercent[id-optionsViewportCut65ID])
		case OptionsFullscreenID:
			Nox_video_setFullScreen(1)
		case OptionsWindowedID:
			Nox_video_setFullScreen(0)
		case 341:
			StartOptionsMenuSlideOut_4AA9C0()
			anim := shellOptionsAnimation_7141C0
			anim.SlideOutDoneCallback = shellOptionsIDs.keyboardOut
			anim.AfterSlideOutCallback = inputBindingABI.shellEntry_4CB880
		case optionsEffectsCheckboxID, optionsDialogCheckboxID, optionsMusicCheckboxID:
			activateOptionsAudioCheckbox(id)
		}
		Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundShellClick, 100)
		return 1
	case gui.EventSliderChanged, gui.EventSliderCommitted:
		if changeOptionsAudioSlider(event, sender, uint32(arg), &optionsAudioChecks) || event == gui.EventSliderCommitted {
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

func shellOptionsKeyboardOut_4AB0C0() int32 {
	done := shellOptionsAnimation_7141C0.AfterSlideOutCallback
	shellOptionsAnimation_7141C0.Free()
	if GetClient().Cli().GUI.OwnsWindow(shellOptionsRoot_7141AC) {
		shellOptionsRoot_7141AC.Destroy()
	}
	shellOptionsAnimation_7141C0 = nil
	shellOptionsRoot_7141AC = nil
	clear(optionsAudioChecks[:])
	gui.CallAnimationProc(done)
	return 1
}
