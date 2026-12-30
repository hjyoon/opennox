//go:build !cgo

package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

var colorSelectTokens [6]byte

var colorSelectionIDs = colorSelectionIdentities{
	event:        unsafe.Pointer(&colorSelectTokens[0]),
	paletteEvent: unsafe.Pointer(&colorSelectTokens[1]),
	swatchDraw:   unsafe.Pointer(&colorSelectTokens[2]),
	modelDraw:    unsafe.Pointer(&colorSelectTokens[3]),
	startOut:     unsafe.Pointer(&colorSelectTokens[4]),
	doneOut:      unsafe.Pointer(&colorSelectTokens[5]),
}

func init() {
	gui.RegisterAnimationProcC(classSelectionIDs.color, showCharacterColor)
	gui.RegisterAnimationProcC(colorSelectionIDs.startOut, colorSelectionStartOut_4A6890)
	gui.RegisterAnimationProcC(colorSelectionIDs.doneOut, colorSelectionDoneOut_4A6C90)
	gui.RegisterWindowProcC(colorSelectionIDs.event, func(_ *gui.Window, event int, senderWord, packedMousePos uintptr) uintptr {
		return handleColorSelectionEvent_4A7330(event, senderWord, packedMousePos)
	})
	gui.RegisterWindowProcC(colorSelectionIDs.paletteEvent, handleColorPaletteOutsidePress_4A7270)
	gui.RegisterWindowDrawC(colorSelectionIDs.swatchDraw, drawColorSelectionSwatch_4A6D20)
	gui.RegisterWindowDrawC(colorSelectionIDs.modelDraw, drawColorSelectionModel_4A6DC0)
}
