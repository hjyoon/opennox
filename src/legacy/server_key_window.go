package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var serverKeyWindow *gui.Window
var serverKeyMode uint32
var serverKeyProcC unsafe.Pointer

func setServerKeyMode(mode int32) {
	if serverKeyMode == 0 && mode == 1 {
		Nox_xxx_clientPlaySoundSpecial_452D80(1022, 100)
	}
	serverKeyMode = uint32(mode)
}

func serverKeyVisibleRequest(request uintptr) {
	switch serverKeyMode {
	case 0:
		if request == 1 {
			showServerKeyWindow()
			setServerKeyMode(1)
		}
	case 1:
		if request == 0 {
			hideServerKeyWindow()
			setServerKeyMode(0)
		}
	}
}

func showServerKeyWindow() {
	root := serverKeyWindow
	if root == nil {
		return
	}
	root.Show()
	root.SetEnabled(true)
	size, display := root.Size(), clientDisplayStorageNative
	root.SetPos(image.Pt(int(display.width/2-int32(size.X)/2), int(display.height/2-int32(size.Y)/2)))
	GetClient().Cli().GUI.Focus(nil)
}

func hideServerKeyWindow() {
	root := serverKeyWindow
	if root == nil {
		return
	}
	root.Hide()
	GetClient().Cli().GUI.Focus(nil)
}

func Sub_4BFC90() int {
	initialize := serverKeyEvent
	if serverKeyProcC != nil {
		initialize = gui.WrapFuncC(serverKeyProcC)
	}
	root := Nox_new_window_from_file("SKey.wnd", initialize)
	serverKeyWindow = root
	if root == nil {
		return 0
	}
	if serverKeyProcC != nil {
		root.SetMessageProcC(serverKeyProcC)
	}
	root.AddCleanup(func() {
		if serverKeyWindow == root {
			serverKeyWindow = nil
			serverKeyMode = 0
		}
	})
	setServerKeyMode(0)
	hideServerKeyWindow()
	return 1
}

func serverKeyEvent(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
	sender, _ := event.EventArgsC()
	return gui.RawEventResp(handleServerKeyEvent(event.EventCode(), AsWindowP(alloc.PointerFromNativeWord(sender))))
}

func handleServerKeyEvent(event int, control *gui.Window) int {
	if event == 16391 {
		id := control.ID()
		Nox_xxx_clientPlaySoundSpecial_452D80(766, 100)
		if id == 10803 {
			hideServerKeyWindow()
		}
	}
	return 0
}

func Sub_4BFD10() {
	destroyClientWindow(serverKeyWindow)
	serverKeyWindow = nil
	setServerKeyMode(0)
}
