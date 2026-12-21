package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

func questBriefingBlinkSlot44F300() *uint32 {
	return memmap.PtrUint32(0x587000, 123012)
}

func questBriefingDrawNativeHooks44F300(draw *gui.WindowData) questBriefingDrawHooks44F300[*noxrender.Viewport, *client.Drawable, unsafe.Pointer, *uint16] {
	slots := questPreviewSlots44E110()
	return questBriefingDrawHooks44F300[*noxrender.Viewport, *client.Drawable, unsafe.Pointer, *uint16]{
		viewport:       func() *noxrender.Viewport { return GetClient().Viewport() },
		initPreviews:   func() { questPreviewCall44E110() },
		resetParticles: ResetScreenParticles_431510,
		hideBook:       func(v int32) int32 { return int32(Nox_xxx_bookHideMB_45ACA0(int(v))) },
		prepare:        CloseMOTDWindow_446780,
		dimensions: func() (int32, int32) {
			return int32(clientDisplayStorageNative.width), int32(clientDisplayStorageNative.height)
		},
		loadText: func(key, source string, _ int32) *uint16 {
			return loadOriginalLocalizedString_40F1D0(key, source)
		},
		titleFont:  func() unsafe.Pointer { return draw.FontC() },
		normalFont: func() unsafe.Pointer { return *questPreviewFontSlot44E110() },
		measure: func(font unsafe.Pointer, text *uint16) int32 {
			width, _ := briefingMeasure(font, text)
			return width
		},
		color: func(c questBriefingColor44F300) uint32 {
			switch c {
			case questBriefingBlack44F300:
				return Get_nox_color_black_2650656()
			case questBriefingOrange44F300:
				return Get_nox_color_orange_2614256()
			default:
				return Get_nox_color_white_2523948()
			}
		},
		setColor:     setBriefingTextColor,
		drawText:     drawBriefingText,
		wrapText:     drawBriefingWrappedText,
		loadDrawable: func(slot int) *client.Drawable { return *slots[slot] },
		position: func(vp *noxrender.Viewport, dr *client.Drawable, x, y int32) {
			// sub_473A10's coordinate rule, expressed in native fields with
			// the original dword arithmetic instead of writing at dr+12.
			dr.WorldPosition = image.Pt(int(x+int32(vp.World.Min.X)-int32(vp.Screen.Min.X)),
				int(y+int32(vp.World.Min.Y)-int32(vp.Screen.Min.Y)))
		},
		drawDrawable: func(vp *noxrender.Viewport, dr *client.Drawable) {
			dr.CallDrawUnchecked(vp)
		},
		frame:      gameFrame,
		loadBlink:  func() uint32 { return *questBriefingBlinkSlot44F300() },
		storeBlink: func(v uint32) { *questBriefingBlinkSlot44F300() = v },
	}
}

var questBriefingDrawCall44F300 = func(_ *gui.Window, draw *gui.WindowData) int32 {
	return questBriefingDraw44F300(questBriefingDrawNativeHooks44F300(draw))
}
