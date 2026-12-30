package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func windowFieldOffset46AE40(win *gui.Window, x, y int32) *gui.Window {
	if win != nil {
		win.DrawData().ImgPtVal = image.Pt(int(x), int(y))
	}
	return win
}

func setWindowIDRangeHidden_46ACE0(root *gui.Window, first, last int32, hidden bool) {
	for id := first; id <= last; id++ {
		legacyWindowChildByID(root, id).SetHidden(hidden)
	}
}

func setWindowIDRangeEnabled_46AD20(root *gui.Window, first, last int32, enabled bool) {
	for id := first; id <= last; id++ {
		legacyWindowChildByID(root, id).SetEnabled(enabled)
	}
}

func setWindowSelectedImage_46AEC0(win *gui.Window, value unsafe.Pointer) int32 {
	return windowFieldImage(win, value, 3)
}

func windowFieldImage(win *gui.Window, value unsafe.Pointer, index int) int32 {
	if win == nil {
		return -2
	}
	draw := win.DrawData()
	var slot unsafe.Pointer
	switch index {
	case 1:
		slot = unsafe.Pointer(&draw.BgImageHnd)
	case 2:
		slot = unsafe.Pointer(&draw.HlImageHnd)
	case 3:
		slot = unsafe.Pointer(&draw.SelImageHnd)
	default:
		panic("invalid window image entry")
	}
	storeForeignPointer(slot, value)
	return 0
}

func windowFieldFont46AF40(win *gui.Window) unsafe.Pointer {
	if win == nil {
		return nil
	}
	return win.DrawData().FontPtr
}

func WindowText_46AF00(win *gui.Window) string {
	return alloc.GoString16(windowText46AF00(win))
}

// WindowFontPointer_46AF40 reads the font handle at PE32 Window +0xEC.
func WindowFontPointer_46AF40(win *gui.Window) unsafe.Pointer {
	return windowFieldFont46AF40(win)
}

func windowText46AF00(win *gui.Window) *uint16 {
	if win == nil {
		return nil
	}
	var event int
	switch style := win.DrawData().Style; {
	case style.IsStaticText():
		event = 16386
	case style.IsEntryField():
		event = gui.EventEntryGetData
	default:
		return nil
	}
	response := win.DispatchWindowMessage(gui.AsWindowEvent(event, 0, 0))
	if response == nil {
		return nil
	}
	return (*uint16)(alloc.PointerFromNativeWord(response.EventRespC()))
}
