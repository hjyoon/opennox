package legacy

import (
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/timer"
)

type shellOptionsIdentities struct {
	proc, startOut, doneOut, keyboardOut unsafe.Pointer
}

var (
	shellOptionsRoot_7141AC *gui.Window
	optionsAudioChecks      [3]*gui.Window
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

func OptionsInitVideo4AA6B0() { initShellOptionsVideo() }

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

func initShellOptionsVideo() uintptr {
	if shellOptionsRoot_7141AC == nil {
		return 0
	}
	Nox_video_setMenuOptions(shellOptionsRoot_7141AC)
	syncOptionsDisplayMode(shellOptionsRoot_7141AC)
	cut := int32(Nox_video_getCutSize_4766D0())
	*memmap.PtrUint32(0x587000, 172884) = uint32(cut)
	var id uint
	switch {
	case cut <= 69:
		id = 311
	case cut <= 79:
		id = 312
	case cut <= 89:
		id = 313
	default:
		id = 314
	}
	if result := shellOptionsRoot_7141AC.ChildByID(id).DispatchWindowMessage(gui.AsWindowEvent(16392, 1, 0)); result != nil {
		return result.EventRespC()
	}
	return 0
}

func shellMenuOptionsEvent(event int, a, b uintptr) int32 {
	var sender *gui.Window
	if event == 16391 || event == 16393 || event == 16396 {
		sender = (*gui.Window)(alloc.PointerFromNativeWord(a))
	}
	return handleShellMenuOptions(event, sender, b)
}

const (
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

func isOptionsResolutionID(id int32) bool {
	return id >= OptionsResolutionFirstID && id <= OptionsResolutionLastID
}

func handleShellMenuOptions(event int, sender *gui.Window, arg uintptr) int32 {
	switch event {
	case 16389:
		Nox_xxx_clientPlaySoundSpecial_452D80(920, 100)
		return 1
	case 16391:
		id := int32(sender.ID())
		if isOptionsResolutionID(id) || (id >= 380 && id != OptionsAutoConfigID) {
			return int32(Nox_gui_menu_proc_ext(int(id)))
		}
		switch id {
		case OptionsAutoConfigID:
			// GAME.EXE 004AAD73 refreshes the radios after Auto Config.
			initShellOptionsVideo()
		case 311:
			Nox_video_setCutSize_4766A0(65)
		case 312:
			Nox_video_setCutSize_4766A0(75)
		case 313:
			Nox_video_setCutSize_4766A0(85)
		case 314:
			Nox_video_setCutSize_4766A0(100)
		case OptionsFullscreenID:
			Nox_video_setFullScreen(1)
		case OptionsWindowedID:
			Nox_video_setFullScreen(0)
		case 341:
			StartOptionsMenuSlideOut_4AA9C0()
			anim := shellOptionsAnimation_7141C0
			anim.SlideOutDoneCallback = shellOptionsIDs.keyboardOut
			anim.AfterSlideOutCallback = inputBindingABI.shellEntry_4CB880
		case 361:
			if EffectsAudioEnabled_453070() == 1 {
				DisableEffectsAudio_453050()
			} else {
				setAudioEffectsEnabled(1)
			}
		case 362:
			if DialogAudioEnabled_44D990() == 1 {
				DisableDialogAudio_44D960()
			} else {
				enableDialogAudio_44D970()
			}
		case 363:
			if MusicEnabled_43DC30() == 1 {
				DisableMusic_43DC00()
			} else {
				enableMusicAudio_43DC10()
				music := clientAudioStorage.musicVolumeTimers_59DBEC
				value := *(*uint32)(unsafe.Add(music, 4))
				(*timer.Timer)(music).SetRaw(value >> 16)
			}
		}
		Nox_xxx_clientPlaySoundSpecial_452D80(921, 100)
		return 1
	case 16393, 16396:
		id := int32(sender.ID())
		if event == 16396 && id != 351 && id != 352 {
			return 0
		}
		var active *gui.Window
		if event == 16393 {
			active = GetClient().Cli().GUI.LeftButtonWindow
		}
		value := int32(arg)
		switch id {
		case 351:
			(*timer.Timer)(clientAudioStorage.effectsVolumeTimers_5A601C).SetRaw(uint32(value))
			if active != nil && active.Parent() == sender {
				return 0
			}
			if arg != 0 {
				if EffectsAudioEnabled_453070() == 0 {
					game3IngameOptionsToggle(optionsAudioChecks[0])
				}
				Nox_xxx_clientPlaySoundSpecial_452D80(768, 100)
			} else if EffectsAudioEnabled_453070() == 1 {
				game3IngameOptionsToggle(optionsAudioChecks[0])
			}
		case 352:
			(*timer.Timer)(audioPointers.dialogVolumeTimers_5A4FE4).SetRaw(uint32(value))
			if arg != 0 {
				if DialogAudioEnabled_44D990() == 0 {
					game3IngameOptionsToggle(optionsAudioChecks[1])
				}
				optionsDialogCycleNative4AA650()
			} else if DialogAudioEnabled_44D990() == 1 {
				game3IngameOptionsToggle(optionsAudioChecks[1])
			}
		case 353:
			(*timer.Timer)(clientAudioStorage.musicVolumeTimers_59DBEC).SetRaw(uint32(value))
			if (arg != 0 && MusicEnabled_43DC30() == 0) || (arg == 0 && MusicEnabled_43DC30() == 1) {
				game3IngameOptionsToggle(optionsAudioChecks[2])
			}
		case OptionsGammaSliderID:
			Nox_video_setGammaSlider(int(value))
		case OptionsSensitivitySliderID:
			GetClient().SetSensitivity(float32(math.Pow(10, float64(float32(value)/50-1))))
		}
	}
	return 0
}

func shellOptionsKeyboardOut() int32 {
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
