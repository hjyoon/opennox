package opennox

import (
	"image"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
)

const connectionState4AA270 = gui.StateID(400)

var winConnection4AA270 *connectionScreen4AA270

// Original 59C56C was extracted from the blob; keep its primary mode in
// Go-owned storage, separately from the legacy WOL predicate at 85B7B0.
var connectionMode_59C56C uint32 = 2

// Go owns callbacks and UI services; only native C function pointers are
// stored in the C-allocated animation records.
type connectionServices4AA270 struct {
	closeDialog   func()
	pushState     func(gui.StateID)
	enableOptions func(int)
	setMode       func(int)
	newWindow     func() *gui.Window
	setBackLabel  func()
	back          func()
	sharedProc    gui.WindowFunc
	flags         func() noxflags.GameFlag
	solo          func() bool
	request       func() uint32
	playSound     func(sound.ID, int)
	selectLAN     func()
	showOnline    func()
}

type connectionScreen4AA270 struct {
	root        *gui.Window
	top, bottom *gui.Anim
	services    connectionServices4AA270
	openOnline  bool
}

func init() {
	legacy.NoxGameShowConnection4AA270 = noxGameShowConnection4AA270
	legacy.ConnectionOutStart4AA450 = connectionOutStart4AA450
	legacy.ConnectionOutDone4AA490 = connectionOutDone4AA490
	gui.RegisterState(connectionState4AA270, "Connection", func() bool {
		return noxGameShowConnection4AA270() != 0
	})
}

func setConnectionMode_43AF50(mode int) {
	// GAME.EXE 43AF50 writes the primary mode at 59C56C, then stores the
	// separate WOL predicate (mode == 1) at 85B7B0. Mode 2 is not WOL.
	connectionMode_59C56C = uint32(mode)
	legacy.SetInternetGameFlag_85B7B0(bool2int(mode == 1))
}

func noxGameShowConnection4AA270() int {
	return showConnection4AA270(connectionServices4AA270{
		closeDialog:   dismissActiveDialog_44A400,
		pushState:     func(id gui.StateID) { noxClient.GameAddStateCode(id) },
		enableOptions: setOptionsButtonEnabled_4A1A40,
		setMode:       setConnectionMode_43AF50,
		newWindow:     func() *gui.Window { return nox_new_window_from_file("ArnaMain.wnd", nil) },
		setBackLabel:  func() { setBackButtonLabel_4A19F0("OptsBack.wnd:Back") },
		back: func() {
			optionsBackWindow_713830.DispatchWindowMessage(&WindowControlActivated{Control: optionsBackWindow_713830.ChildByID(152)})
		},
		sharedProc: handleMenuEscape_4A18E0,
		flags:      noxflags.GetGame,
		solo:       soloQuestSelected_4D6F30,
		request:    func() uint32 { return memmap.Uint32(0x5D4594, legacy.SoloQuestMenuRequestOffset_75041C) },
		playSound:  clientPlaySoundSpecial,
		selectLAN: func() {
			noxServer.Announce = false
		},
		showOnline: func() {
			if !showWestwoodOnline() {
				openWestwoodOnlineServers()
			}
		},
	})
}

func showConnection4AA270(services connectionServices4AA270) int {
	services.closeDialog()
	services.pushState(connectionState4AA270)
	services.enableOptions(1)
	services.setMode(2)
	root := services.newWindow()
	if root == nil {
		return 0
	}
	top, bottom := root.ChildByID(410), root.ChildByID(420)
	if top == nil || bottom == nil || root.ChildByID(411) == nil || root.ChildByID(421) == nil {
		root.Destroy()
		return 0
	}
	st := &connectionScreen4AA270{root: root, services: services}
	root.SetMessageProc(st.proc4AA4D0)
	root.SetInputProc(services.sharedProc)
	top.SetMessageProc(st.proc4AA4D0)
	// Both GAME.EXE 0043C5B0 calls play the entry sound after creating their panel.
	st.top = gui.NewAnim(top, image.Pt(0, 0), image.Pt(0, -240), image.Pt(0, 20), image.Pt(0, -40))
	services.playSound(sound.SoundShellSlideIn, 100)
	st.top.StateID = connectionState4AA270
	st.top.SlideOutStartCallback = legacy.GetConnectionOutStart4AA450()
	st.top.SlideOutDoneCallback = legacy.GetConnectionOutDone4AA490()
	bottom.SetMessageProc(st.proc4AA4D0)
	st.bottom = gui.NewAnim(bottom, image.Pt(0, 240), image.Pt(0, 480), image.Pt(0, -20), image.Pt(0, 40))
	services.playSound(sound.SoundShellSlideIn, 100)
	winConnection4AA270 = st
	services.setBackLabel()
	if root.ShowModal() < 0 {
		st.free()
		winConnection4AA270 = nil
		return 0
	}
	// GAME.EXE dispatches these clicks before the slide-in has completed.
	// Direct WOL launch takes priority over both Quest requests.
	if services.flags().Has(noxflags.GameWOLDirectLaunch) {
		root.DispatchWindowMessage(&WindowControlActivated{Control: root.ChildByID(411)})
	} else if services.request() == 1 {
		root.DispatchWindowMessage(&WindowControlActivated{Control: root.ChildByID(421)})
	} else if services.request() == 2 {
		services.back()
	}
	return 1
}

func connectionOutStart4AA450() int {
	st := winConnection4AA270
	if st == nil || st.top == nil || st.bottom == nil {
		return 0
	}
	st.top.SetState(gui.AnimOut)
	st.bottom.SetState(gui.AnimOut)
	gui.SetAnimGlobalState(gui.AnimOut)
	st.services.playSound(sound.SoundShellSlideOut, 100)
	return 1
}

func connectionOutDone4AA490() int {
	st := winConnection4AA270
	if st == nil || st.top == nil {
		return 0
	}
	next := st.top.AfterSlideOutCallback
	winConnection4AA270 = nil
	st.free()
	if st.openOnline {
		st.services.showOnline()
	} else if next != nil {
		gui.CallAnimationProc(next)
	}
	return 1
}

func (st *connectionScreen4AA270) free() {
	st.top.Free()
	st.bottom.Free()
	st.top, st.bottom = nil, nil
	st.root.Destroy()
	st.root = nil
}

func (st *connectionScreen4AA270) proc4AA4D0(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	switch ev := ev.(type) {
	case *WindowControlMouseEnter:
		st.services.playSound(sound.SoundShellSelect, 100)
		return gui.RawEventResp(1)
	case *WindowControlActivated:
		if st.top == nil || ev.Control == nil {
			return nil
		}
		if state := st.top.State(); state == gui.AnimInDone ||
			state == gui.AnimIn && (st.services.flags().Has(noxflags.GameWOLDirectLaunch) || st.services.solo()) {
			switch id := ev.Control.ID(); id {
			case 411, 421: // Westwood Online and Network
				connectionOutStart4AA450()
				if id == 411 {
					st.openOnline = true
				} else {
					st.top.AfterSlideOutCallback = legacy.ShowServerBrowserCallback_4379F0()
					st.services.setMode(0)
					st.services.selectLAN()
				}
				noxflags.UnsetGame(noxflags.GameWOLOfficialSession)
			}
		}
		st.services.playSound(sound.SoundShellClick, 100)
		return gui.RawEventResp(1)
	default:
		return nil
	}
}
