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

func Nox_xxx_wndDraw_49F7F0() { saveRenderClip49F7F0() }

func Sub_49F860() { restoreRenderClip49F860() }

func SwapRenderClipFlag_49F6D0(flag int) int {
	data := currentDrawData
	previous := data.ClipFlag()
	data.SetClipFlag(int32(flag))
	return int(previous)
}

func applyCurrentDrawClip(x, y, w, h int32) int32 {
	return int32(bool2int(drawClipRectNative49F6F0(currentDrawData, x, y, w, h)))
}

func clipRenderHorizontal(left, right int32) int32 {
	clip := currentDrawData.ClipRect()
	left = max(left, int32(clip.Min.X))
	right = min(right, int32(clip.Max.X))
	top, bottom := int32(clip.Min.Y), int32(clip.Max.Y)
	return applyCurrentDrawClip(left, top, right-left, bottom-top)
}

func Sub_49F780(left, right int) {
	clipRenderHorizontal(int32(left), int32(right))
}

func setHorizontalSpriteClip47D380(a, b int32) bool {
	clip := currentDrawData.ClipRect()
	minimum, maximum := int32(clip.Min.X), int32(clip.Max.X)
	left, right := min(a, b), max(a, b)
	if left >= maximum || right < minimum {
		return false
	}
	left, right = max(left, minimum), min(right, maximum)
	if left == right {
		return false
	}
	if left != minimum || right != maximum {
		*memmap.PtrInt32(0x973F18, 52) = left
		*memmap.PtrInt32(0x973F18, 12) = right
		Set_dword_5d4594_3799452(1)
	}
	return true
}
