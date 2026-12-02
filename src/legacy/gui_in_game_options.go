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
	root, backdrop *gui.Window
	audioChecks    [3]*gui.Window
}

var (
	inGameOptionsProcC                          unsafe.Pointer
	inGameBackdropDrawC                         unsafe.Pointer
	gameInputBindingRoot, shellInputBindingRoot *gui.Window
)

func openInGameInputBindings() {
	Sub_4C3B70()
	gameInputBindingRoot.ShowModal()
	Sub_413A00(1)
}

func inGameInputBindingsVisible() bool {
	return gameInputBindingRoot != nil && !gameInputBindingRoot.GetFlags().IsHidden()
}

func inGameOptionsVisible() bool {
	root := inGameOptionsWindows.root
	return root != nil && !root.GetFlags().IsHidden()
}

func closeInGameOptions(skip bool) bool {
	if !inGameOptionsVisible() {
		return false
	}
	Sub_413A00(0)
	Dialogs.Sub_44D8F0()
	if !skip {
		Nox_video_applyOptions()
		WriteConfigLegacy("nox.cfg")
	}
	inGameOptionsWindows.root.Hide()
	inGameOptionsWindows.backdrop.Hide()
	if !skip {
		Sub_445C40()
	}
	return true
}

func showInGameOptions() int32 {
	Sub_413A00(1)
	inGameOptionsWindows.root.ShowModal()
	inGameOptionsWindows.backdrop.ShowModal()
	syncOptionsWindowMode(inGameOptionsWindows.root)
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
	inGameOptionsWindows.root.ChildByID(id).Func94(gui.AsWindowEvent(16392, 0, 0))
	previous := GetClient().R2().TabWidth()
	GetClient().R2().SetTabWidth(15)
	return int32(previous)
}

func game3IngameOptionsSlider(w *gui.Window, state unsafe.Pointer, normal, lit noxrender.ImageHandle) bool {
	if w == nil || w.Field100Ptr == nil || state == nil {
		return false
	}
	w.Field100Ptr.SizeVal = image.Pt(24, 20)
	gui.ButtonSetImage(w, nil, nil, normal, lit, lit)
	w.Func94(gui.AsWindowEvent(16395, 0, 0x4000))
	w.Func94(gui.AsWindowEvent(16394, uintptr(*(*uint32)(unsafe.Add(state, 4))>>16), 0))
	return true
}

func game3IngameOptionsToggle(win *gui.Window) {
	win.Func93(gui.AsWindowEvent(21, 28, 2))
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
		root.SetFunc94C(inGameOptionsProcC)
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
		{&clientAudioStorage.effects_timer, Sub_453070},
		{&audioPointers.dialogTimer, Sub_44D990},
		{&clientAudioStorage.music_timer, Sub_43DC30},
	}
	for i, slider := range sliders {
		if !game3IngameOptionsSlider(root.ChildByID(uint(351+i)), *slider.timer, normal, lit) {
			return 0
		}
		check := root.ChildByID(uint(361 + i))
		inGameOptionsWindows.audioChecks[i] = check
		enabled := slider.enabled() == 1
		if check != nil {
			check.DrawData().Field0Set(4, enabled)
		}
	}
	Nox_video_setMenuOptions(root)
	syncOptionsWindowMode(root)
	for id := uint(320); id <= 330; id++ {
		if win := root.ChildByID(id); win != nil && win.DrawData().Field0&4 == 0 {
			win.Flags &^= gui.StatusEnabled
		}
	}

	g := GetClient().Cli().GUI
	back := g.NewWindowRaw(nil, gui.StatusAbove, 0, 0, 1, 1, nil)
	storeGUIWindowReference(&inGameOptionsWindows.backdrop, back)
	if back == nil {
		return 0
	}
	x := memmap.Int32(0x587000, 174072)
	for off := uintptr(174080); x != -1; off += 16 {
		y := memmap.Int32(0x587000, off-4)
		width, height := memmap.Int32(0x587000, off), memmap.Int32(0x587000, off+4)
		win := g.NewWindowRaw(back, 0, int(x), int(y), int(width), int(height), nil)
		if win == nil {
			return 0
		}
		if inGameBackdropDrawC != nil {
			win.SetDrawC(inGameBackdropDrawC)
		} else {
			win.SetDraw(drawInGameOptionsBackdrop)
		}
		x = memmap.Int32(0x587000, off+8)
	}
	left := (int(clientDisplayStorageNative.width) - root.Size().X) / 2
	root.SetPos(image.Pt(int(int32(left)), 0))
	back.SetPos(image.Pt(int(int32(left)), 0))
	root.AnchorToCanvas(gui.CanvasCenter, gui.CanvasStart)
	back.AnchorToCanvas(gui.CanvasCenter, gui.CanvasStart)
	root.ChildByID(371).Show()
	root.Hide()
	back.Hide()
	return 1
}

func drawInGameOptionsBackdrop(win *gui.Window, _ *gui.WindowData) int {
	pos, size := win.GlobalPos(), win.Size()
	GetClient().R2().DrawRectFilledAlpha(pos.X, pos.Y, size.X, size.Y)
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
		if id >= 380 {
			return int32(Nox_gui_menu_proc_ext(int(id)))
		}
		switch id {
		case 311:
			Nox_draw_setCutSize_476700(65, 0)
		case 312:
			Nox_draw_setCutSize_476700(75, 0)
		case 313:
			Nox_draw_setCutSize_476700(85, 0)
		case 314:
			Nox_draw_setCutSize_476700(100, 0)
		case 331, 334:
			Nox_video_setFullScreen(0)
		case 332, 333:
			Nox_video_setFullScreen(1)
		case 341:
			closeInGameOptions(false)
			Sub_445C40()
			openInGameInputBindings()
		case 361:
			if Sub_453070() == 1 {
				Sub_453050()
			} else {
				setAudioEffectsEnabled(1)
			}
		case 362:
			if Sub_44D990() == 1 {
				Sub_44D960()
			} else {
				enableDialogVolume()
			}
		case 363:
			if Sub_43DC30() == 1 {
				Sub_43DC00()
			} else {
				enableMusicVolume()
				music := clientAudioStorage.music_timer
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
			active = GetClient().Cli().GUI.WinYYY
		}
		value := int32(arg)
		switch id {
		case 351:
			(*timer.Timer)(clientAudioStorage.effects_timer).SetRaw(uint32(value))
			if active != nil && active.Parent() == sender {
				return 0
			}
			if arg != 0 {
				if Sub_453070() == 0 {
					game3IngameOptionsToggle(inGameOptionsWindows.audioChecks[0])
				}
				Nox_xxx_clientPlaySoundSpecial_452D80(768, 100)
			} else if Sub_453070() == 1 {
				game3IngameOptionsToggle(inGameOptionsWindows.audioChecks[0])
			}
		case 352:
			(*timer.Timer)(audioPointers.dialogTimer).SetRaw(uint32(value))
			if arg != 0 {
				if Sub_44D990() == 0 {
					game3IngameOptionsToggle(inGameOptionsWindows.audioChecks[1])
				}
				optionsDialogCycleNative4AA650()
			} else if Sub_44D990() == 1 {
				game3IngameOptionsToggle(inGameOptionsWindows.audioChecks[1])
			}
		case 353:
			(*timer.Timer)(clientAudioStorage.music_timer).SetRaw(uint32(value))
			if arg != 0 {
				if Sub_43DC30() == 0 {
					game3IngameOptionsToggle(inGameOptionsWindows.audioChecks[2])
				}
			} else if Sub_43DC30() == 1 {
				game3IngameOptionsToggle(inGameOptionsWindows.audioChecks[2])
			}
		case 316:
			Nox_video_setGammaSlider(int(value))
		case 318:
			GetClient().SetSensitivity(float32(math.Pow(10, float64(float32(value)/50-1))))
		}
	}
	return 0
}

func destroyInGameOptions() int32 {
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

func Sub_4AE3B0() { destroyInGameOptions() }

func ConsoleMenuVideoOptions(_, _ int, _ func(int) *uint16) bool {
	showInGameOptions()
	return true
}
func initTrigTable4AEE30() int64 {
	var out int64
	scale := math.Float64frombits(uint64(legacyWords.qword_581450_9552))
	for i := 0; i < 320; i++ {
		angle := float64(i+192) * (*memmap.PtrFloat64(0x581450, 9768)) * (*memmap.PtrFloat64(0x581450, 9760))
		out = int64(math.Sin(angle) * scale)
		*memmap.PtrUint32(0x5D4594, uintptr(1309840+4*i)) = uint32(out)
	}
	return out
}

func Sub_4AEE30() { initTrigTable4AEE30() }
