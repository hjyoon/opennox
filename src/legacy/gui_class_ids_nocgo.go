//go:build !cgo

package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var classSelectTokens [6]byte

var classSelectionIDs = classSelectionIdentities{
	event:    unsafe.Pointer(&classSelectTokens[0]),
	draw:     unsafe.Pointer(&classSelectTokens[1]),
	startOut: unsafe.Pointer(&classSelectTokens[2]),
	doneOut:  unsafe.Pointer(&classSelectTokens[3]),
	color:    unsafe.Pointer(&classSelectTokens[4]),
}

func Get_nox_game_showSelClass_4A4840() unsafe.Pointer {
	return unsafe.Pointer(&classSelectTokens[5])
}

func init() {
	gui.RegisterAnimationProcC(Get_nox_game_showSelClass_4A4840(), showCharacterClass_4A4840)
	gui.RegisterAnimationProcC(classSelectionIDs.startOut, startClassSelectionSlideOut_4A4970)
	gui.RegisterAnimationProcC(classSelectionIDs.doneOut, finishClassSelectionSlideOut_4A49A0)
	gui.RegisterWindowProcC(classSelectionIDs.event, func(_ *gui.Window, event int, first, _ uintptr) uintptr {
		return uintptr(handleClassSelectionEvent_4A4A20(event, (*gui.Window)(alloc.PointerFromNativeWord(first))))
	})
	gui.RegisterWindowDrawC(classSelectionIDs.draw, drawClassSelectionChoice_4A49D0)
}
