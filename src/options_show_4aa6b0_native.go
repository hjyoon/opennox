package opennox

import (
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/timer"
)

func optionsShowNativeHooks4AA6B0() optionsShowHooks4AA6B0[*gui.Window, *gui.Anim, noxrender.ImageHandle] {
	return optionsShowHooks4AA6B0[*gui.Window, *gui.Anim, noxrender.ImageHandle]{
		addState:  func(id int32) { noxClient.GameAddStateCode(gui.StateID(id)) },
		newWindow: legacy.OptionsNewWindow4AA6B0,
		storeRoot: legacy.OptionsStoreRoot4AA6B0,
		advanced:  legacy.OptionsNewAdvanced4AA6B0,
		root:      legacy.ShellOptionsRoot_7141AC,
		setProc:   func(win *gui.Window) { win.SetInputProcC(legacy.MenuEscapeCallback_4A18E0()) },
		tabWidth:  func(width int32) { noxClient.r.SetTabWidth(int(width)) },
		newAnimation: func(win *gui.Window, args [8]int32) *gui.Anim {
			return createMenuSlideAnimation_43C5B0(win, int(args[0]), int(args[1]), int(args[2]), int(args[3]), int(args[4]), int(args[5]), int(args[6]), int(args[7]))
		},
		storeAnimation: legacy.OptionsStoreAnimation4AA6B0,
		animation:      legacy.ShellOptionsAnimation_7141C0,
		stateID:        func(anim *gui.Anim, id int32) { anim.StateID = gui.StateID(id) },
		startOut:       func(anim *gui.Anim) { anim.SlideOutStartCallback = legacy.OptionsStartOut4AA6B0() },
		doneOut:        func(anim *gui.Anim) { anim.SlideOutDoneCallback = legacy.OptionsDoneOut4AA6B0() },
		child:          func(win *gui.Window, id int32) *gui.Window { return win.ChildByID(uint(id)) },
		thumb:          func(slider *gui.Window) *gui.Window { return slider.LastChildPtr },
		width:          func(win *gui.Window, width int32) { win.SizeVal.X = int(width) },
		height:         func(win *gui.Window, height int32) { win.SizeVal.Y = int(height) },
		loadImage:      func(name string) noxrender.ImageHandle { return loadNamedImage_42F970(name).C() },
		images: func(slider *gui.Window, enabled, selected, highlight noxrender.ImageHandle) {
			gui.SetChildButtonImages_4B5700(slider, nil, nil, enabled, selected, highlight)
		},
		event: func(win *gui.Window, event int32, first, second uint32) {
			win.DispatchWindowMessage(gui.AsWindowEvent(int(event), uintptr(first), uintptr(second)))
		},
		current: func(channel int32) uint32 {
			switch channel {
			case 0:
				return (*timer.Timer)(legacy.EffectsVolumeTimers_5A601C()).Current
			case 1:
				return (*timer.Timer)(legacy.DialogVolumeTimers_5A4FE4()).Current
			default:
				return (*timer.Timer)(legacy.MusicVolumeTimers_59DBEC()).Current
			}
		},
		storeCheckbox: legacy.OptionsStoreCheckbox4AA6B0,
		enabled: func(channel int32) int32 {
			switch channel {
			case 0:
				return int32(legacy.EffectsAudioEnabled_453070())
			case 1:
				return int32(legacy.DialogAudioEnabled_44D990())
			default:
				return int32(legacy.MusicEnabled_43DC30())
			}
		},
		checkbox:    legacy.OptionsCheckbox4AA6B0,
		flags:       func(win *gui.Window) uint32 { return win.DrawData().StateFlags },
		storeFlags:  func(win *gui.Window, flags uint32) { win.DrawData().StateFlags = flags },
		returnNull:  legacy.OptionsReturnNull4AA6B0,
		backText:    func(name string) { setBackButtonLabel_4A19F0(strman.ID(name)) },
		backEnabled: func(enabled int32) { setOptionsButtonEnabled_4A1A40(int(enabled)) },
		video:       legacy.OptionsInitVideo4AA6B0,
	}
}
