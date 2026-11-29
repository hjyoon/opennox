package legacy

import (
	"image"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

var currentDrawData *noxrender.RenderData
var drawClipSaved uint32

func Set_nox_draw_curDrawData_3799572(v *noxrender.RenderData) {
	currentDrawData = v
}

func saveDrawClipBounds(offset uintptr, bounds image.Rectangle) {
	*memmap.PtrT[[4]int32](0x5D4594, offset) = [4]int32{
		int32(bounds.Min.X), int32(bounds.Min.Y), int32(bounds.Max.X), int32(bounds.Max.Y),
	}
}

func loadDrawClipBounds(offset uintptr) image.Rectangle {
	words := memmap.PtrT[[4]int32](0x5D4594, offset)
	return image.Rectangle{
		Min: image.Pt(int(words[0]), int(words[1])),
		Max: image.Pt(int(words[2]), int(words[3])),
	}
}

func saveRenderClip49F7F0() {
	if drawClipSaved != 0 {
		return
	}
	data := currentDrawData
	*memmap.PtrInt32(0x5D4594, 1305772) = data.ClipFlag()
	saveDrawClipBounds(1305756, data.ClipRect())
	saveDrawClipBounds(1305732, data.ClipRect2())
	drawClipSaved = 1
}

func restoreRenderClip49F860() int32 {
	if drawClipSaved == 0 {
		return 0
	}
	data := currentDrawData
	data.SetClipFlag(memmap.Int32(0x5D4594, 1305772))
	data.SetClipRect(loadDrawClipBounds(1305756))
	rect := loadDrawClipBounds(1305732)
	data.SetClipRect2(rect)
	drawClipSaved = 0
	return int32(rect.Max.X)
}

func Set_dword_5d4594_1305748(v int) {
	drawClipSaved = uint32(v)
}
