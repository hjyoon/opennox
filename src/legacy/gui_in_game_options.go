package legacy

import (
	"image"
	"math"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/timer"
)

var inGameOptionsWindows struct {
	root        *gui.Window // PE32 00714210. Cleared at 004AE3BE.
	audioChecks [3]*gui.Window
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

func closeInGameOptions(skip bool) bool {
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

func showInGameOptions() int32 {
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
	id := uint(311)
	cut := int32(Nox_video_getCutSize_4766D0())
	switch {
	case cut > 89:
		id = 314
	case cut > 79:
		id = 313
	case cut > 69:
		id = 312
	}
	root.ChildByID(id).DispatchWindowMessage(gui.AsWindowEvent(gui.EventRadioButtonSelect, 0, 0))
}

func game3IngameOptionsSlider(w *gui.Window, state unsafe.Pointer, normal, lit noxrender.ImageHandle) bool {
	if w == nil || w.LastChildPtr == nil || state == nil {
		return false
	}
	w.LastChildPtr.SizeVal = image.Pt(24, 20)
	gui.SetChildButtonImages_4B5700(w, nil, nil, normal, lit, lit)
	w.DispatchWindowMessage(gui.AsWindowEvent(16395, 0, 0x4000))
	w.DispatchWindowMessage(gui.AsWindowEvent(16394, uintptr(*(*uint32)(unsafe.Add(state, 4))>>16), 0))
	return true
}

func game3IngameOptionsToggle(win *gui.Window) {
	win.DispatchInputEvent(gui.AsWindowEvent(21, 28, 2))
}

func Nox_game_initOptionsInGame_4ADAD0() int {
	normal := Nox_xxx_gLoadImg("OptionsVolumeSlider").C()
	lit := Nox_xxx_gLoadImg("OptionsVolumeSliderLit").C()
	root := Nox_new_window_from_file("Options.wnd", inGameOptionsProc)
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
	sliders := [...]struct {
		timer   *unsafe.Pointer
		enabled func() int
	}{
		{&clientAudioStorage.effectsVolumeTimers_5A601C, EffectsAudioEnabled_453070},
		{&audioPointers.dialogVolumeTimers_5A4FE4, DialogAudioEnabled_44D990},
		{&clientAudioStorage.musicVolumeTimers_59DBEC, MusicEnabled_43DC30},
	}
	for i, slider := range sliders {
		if !game3IngameOptionsSlider(root.ChildByID(uint(351+i)), *slider.timer, normal, lit) {
			return 0
		}
		check := root.ChildByID(uint(361 + i))
		inGameOptionsWindows.audioChecks[i] = check
		enabled := slider.enabled() == 1
		if check != nil {
			check.DrawData().SetStateFlags(4, enabled)
		}
	}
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

func inGameOptionsProc(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	event := ev.EventCode()
	var sender *gui.Window
	var arg uintptr
	if event == 16391 || event == 16393 || event == 16396 {
		first, second := ev.EventArgsC()
		sender, arg = (*gui.Window)(alloc.PointerFromNativeWord(first)), second
	}
	if result := handleInGameOptions(event, sender, arg); result != 0 {
		return gui.RawEventResp(uintptr(uint32(result)))
	}
	return nil
}

func handleInGameOptions(event int, sender *gui.Window, arg uintptr) int32 {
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
			syncInGameVideoOptions(inGameOptionsWindows.root)
		case 311:
			Nox_draw_setCutSize_476700(65, 0)
		case 312:
			Nox_draw_setCutSize_476700(75, 0)
		case 313:
			Nox_draw_setCutSize_476700(85, 0)
		case 314:
			Nox_draw_setCutSize_476700(100, 0)
		case OptionsWindowedID:
			Nox_video_setFullScreen(0)
		case OptionsFullscreenID:
			Nox_video_setFullScreen(1)
		case 341:
			closeInGameOptions(false)
			ToggleEscapeMenu_445C40()
			openInGameInputBindings_4C4260()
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
				(*timer.Timer)(music).SetRaw(*(*uint32)(unsafe.Add(music, 4)) >> 16)
			}
		case 371:
			closeInGameOptions(false)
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
					game3IngameOptionsToggle(inGameOptionsWindows.audioChecks[0])
				}
				Nox_xxx_clientPlaySoundSpecial_452D80(768, 100)
			} else if EffectsAudioEnabled_453070() == 1 {
				game3IngameOptionsToggle(inGameOptionsWindows.audioChecks[0])
			}
		case 352:
			(*timer.Timer)(audioPointers.dialogVolumeTimers_5A4FE4).SetRaw(uint32(value))
			if arg != 0 {
				if DialogAudioEnabled_44D990() == 0 {
					game3IngameOptionsToggle(inGameOptionsWindows.audioChecks[1])
				}
				optionsDialogCycleNative4AA650()
			} else if DialogAudioEnabled_44D990() == 1 {
				game3IngameOptionsToggle(inGameOptionsWindows.audioChecks[1])
			}
		case 353:
			(*timer.Timer)(clientAudioStorage.musicVolumeTimers_59DBEC).SetRaw(uint32(value))
			if arg != 0 {
				if MusicEnabled_43DC30() == 0 {
					game3IngameOptionsToggle(inGameOptionsWindows.audioChecks[2])
				}
			} else if MusicEnabled_43DC30() == 1 {
				game3IngameOptionsToggle(inGameOptionsWindows.audioChecks[2])
			}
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
	showInGameOptions()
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
