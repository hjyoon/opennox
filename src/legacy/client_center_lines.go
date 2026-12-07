package legacy

import (
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

type centerLineRenderServices struct {
	viewport   func() (int32, int32)
	frame      func() uint32
	color      func(uint32)
	memory     func(uintptr, uintptr) unsafe.Pointer
	width      func(*uint16) int32
	draw       func(*uint16, int32, int32)
	fontHeight func() int32
}

const (
	centerMessageShadowOffsets_5A1548 = 0x5A1548 - 0x587000 // Four signed pairs read at GAME.EXE 004455C5.
	centerMessageOlderColor_84EA00    = 0x84EA00 - centerMessageBase
)

// drawClientMessageLines_445530 draws up to three messages in reverse ring order.
// GAME.EXE PE32 file offset 0x045530.
func drawClientMessageLines_445530() int32 {
	return drawClientMessageLinesWith(centerLineRenderServices{
		viewport: func() (int32, int32) {
			view := GetClient().Viewport()
			return int32(view.Size.Y), int32(view.Screen.Min.Y)
		},
		frame: gameFrame,
		color: func(color uint32) {
			GetClient().R2().Data().SetTextColor(noxcolor.RGBA5551(color))
		},
		memory: memmap.PtrOff,
		width: func(text *uint16) int32 {
			size, _ := measureWrappedTextNative_43F840(GetClient().R2(), nil, text, 0, noxrender.TextPlain)
			return int32(size.X)
		},
		draw: func(text *uint16, x, y int32) {
			drawStringNative_43F6E0(GetClient().R2(), nil, text, image.Pt(int(x), int(y)), noxrender.TextPlain)
		},
		fontHeight: func() int32 { return int32(GetClient().R2().FontHeight(nil)) },
	})
}

func drawClientMessageLinesWith(services centerLineRenderServices) int32 {
	viewportHeight, viewportTop := services.viewport()
	y := 3*viewportHeight/4 + viewportTop - 15
	slotIndex := clientItemStorageNative.newestCenterMessageSlot_69DF1C
	var lastDrawnSlot uint32
	for line := 0; line < centerMessageSlotCount; line++ {
		frame := services.frame()
		slot := centerMessageSlotAt_69D790(services.memory, slotIndex)
		if slot.expirationFrame < frame {
			return int32(frame)
		}
		services.color(clientRenderColors.black)
		text := &slot.text[0]
		textWidth := services.width(text)
		x := (clientDisplayStorageNative.width - textWidth) / 2
		shadowOffsets := (*[4][2]int32)(services.memory(0x587000, centerMessageShadowOffsets_5A1548))
		for shadow := range shadowOffsets {
			offset := shadowOffsets[shadow]
			services.draw(text, x+offset[0], y+offset[1])
		}
		textColor := clientRenderColors.white
		if line != 0 {
			textColor = *(*uint32)(services.memory(centerMessageBase, centerMessageOlderColor_84EA00))
		}
		services.color(textColor)
		services.draw(text, x, y)
		y -= 4 + services.fontHeight()
		lastDrawnSlot = slotIndex
		if slotIndex == 0 {
			slotIndex = centerMessageSlotCount - 1
		} else {
			slotIndex--
		}
	}
	return int32(lastDrawnSlot)
}
