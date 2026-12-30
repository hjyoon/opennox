package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var serverKeySharingWindow_716628 *gui.Window
var serverKeySharingMode_716624 uint32

func serverKeySharingMode_4BFD30() uint32 { return serverKeySharingMode_716624 }

var serverKeySharingProcC unsafe.Pointer

func setServerKeySharingMode_4BFB70(mode int32) {
	if serverKeySharingMode_716624 == 0 && mode == 1 {
		Nox_xxx_clientPlaySoundSpecial_452D80(1022, 100)
	}
	serverKeySharingMode_716624 = uint32(mode)
}

func requestServerKeySharingVisibility_4BFBB0(request uintptr) {
	switch serverKeySharingMode_716624 {
	case 0:
		if request == 1 {
			showServerKeySharingWindow_4BFBF0()
			setServerKeySharingMode_4BFB70(1)
		}
	case 1:
		if request == 0 {
			hideServerKeySharingWindow_4BFC70()
			setServerKeySharingMode_4BFB70(0)
		}
	}
}

func showServerKeySharingWindow_4BFBF0() {
	root := serverKeySharingWindow_716628
	if root == nil {
		return
	}
	root.Show()
	root.SetEnabled(true)
	size, display := root.Size(), clientDisplayStorageNative
	root.SetPos(image.Pt(int(display.width/2-int32(size.X)/2), int(display.height/2-int32(size.Y)/2)))
	GetClient().Cli().GUI.Focus(nil)
}

func hideServerKeySharingWindow_4BFC70() {
	root := serverKeySharingWindow_716628
	if root == nil {
		return
	}
	root.Hide()
	GetClient().Cli().GUI.Focus(nil)
}

func LoadServerKeySharingWindow_4BFC90() int {
	initialize := serverKeySharingWindowEvent
	if serverKeySharingProcC != nil {
		initialize = gui.WrapFuncC(serverKeySharingProcC)
	}
	root := Nox_new_window_from_file("SKey.wnd", initialize)
	serverKeySharingWindow_716628 = root
	if root == nil {
		return 0
	}
	if serverKeySharingProcC != nil {
		root.SetMessageProcC(serverKeySharingProcC)
	}
	root.AddCleanup(func() {
		if serverKeySharingWindow_716628 == root {
			serverKeySharingWindow_716628 = nil
			serverKeySharingMode_716624 = 0
		}
	})
	setServerKeySharingMode_4BFB70(0)
	hideServerKeySharingWindow_4BFC70()
	return 1
}

func serverKeySharingWindowEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	sender, _ := event.EventArgsC()
	return gui.RawEventResp(handleServerKeySharingEvent_4BFCD0(event.EventCode(), AsWindowP(alloc.PointerFromNativeWord(sender))))
}

func handleServerKeySharingEvent_4BFCD0(event int, control *gui.Window) int {
	if event == 16391 {
		id := control.ID()
		Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		if id == 10803 {
			hideServerKeySharingWindow_4BFC70()
		}
	}
	return 0
}

func DestroyServerKeySharingWindow_4BFD10() {
	destroyClientWindow(serverKeySharingWindow_716628)
	serverKeySharingWindow_716628 = nil
	setServerKeySharingMode_4BFB70(0)
}
