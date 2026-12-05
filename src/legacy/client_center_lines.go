package legacy

import (
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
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

func drawClientMessageLines() int32 {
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
			return int32(GetClient().R2().GetStringSizeWrapped(nil, alloc.GoString16(text), 0).X)
		},
		draw: func(text *uint16, x, y int32) {
			GetClient().R2().DrawString(nil, alloc.GoString16(text), image.Pt(int(x), int(y)))
		},
		fontHeight: func() int32 { return int32(GetClient().R2().FontHeight(nil)) },
	})
}

func drawClientMessageLinesWith(services centerLineRenderServices) int32 {
	height, top := services.viewport()
	y := 3*height/4 + top - 15
	index := clientItemStorageNative.centerMessageIndex
	result := int32(0)
	for line := 0; line < centerMessageCount; line++ {
		result = int32(services.frame())
		offset := centerMessageStride * uintptr(index)
		if *(*uint32)(services.memory(centerMessageBase, centerMessageExpirationFrameOffset_69DA0C+offset)) < services.frame() {
			break
		}
		services.color(uint32(clientRenderColors.black))
		text := (*uint16)(services.memory(centerMessageBase, centerMessageTextOffset_69D790+offset))
		width := services.width(text)
		x := (int32(clientDisplayStorageNative.width) - width) / 2
		for shadow := uintptr(0); shadow < 4; shadow++ {
			sx := *(*int32)(services.memory(0x587000, 107848+8*shadow))
			sy := *(*int32)(services.memory(0x587000, 107852+8*shadow))
			services.draw(text, x+sx, y+sy)
		}
		color := uint32(clientRenderColors.white)
		if line != 0 {
			color = *(*uint32)(services.memory(0x5D4594, 2597996))
		}
		services.color(color)
		services.draw(text, x, y)
		y -= 4 + services.fontHeight()
		result = int32(index)
		if index == 0 {
			index = centerMessageCount - 1
		} else {
			index--
		}
	}
	return result
}
