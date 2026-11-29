package legacy

/*
#include "GAME2_3.h"

#include "client_ui_words.h"
*/
import "C"

//export sub_49F6D0
func sub_49F6D0(flag C.int) C.int {
	data := currentDrawData
	previous := data.ClipFlag()
	data.SetClipFlag(int32(flag))
	return C.int(previous)
}

//export sub_49F780
func sub_49F780(left, right C.int) C.int {
	clip := currentDrawData.ClipRect()
	left = max(left, C.int(clip.Min.X))
	right = min(right, C.int(clip.Max.X))
	top, bottom := C.int(clip.Min.Y), C.int(clip.Max.Y)
	return currentDrawClipRect(left, top, right-left, bottom-top)
}

//export nox_xxx_wndDraw_49F7F0
func nox_xxx_wndDraw_49F7F0() {
	saveRenderClip49F7F0()
}

//export sub_49F860
func sub_49F860() C.int {
	return C.int(restoreRenderClip49F860())
}

//export nox_xxx_utilRect_49F930
func nox_xxx_utilRect_49F930(out, a, b *C.int4) *C.int4 {
	left, right := max(a.field_0, b.field_0), min(a.field_8, b.field_8)
	top, bottom := max(a.field_4, b.field_4), min(a.field_C, b.field_C)
	if left >= right || top >= bottom {
		return nil
	}
	*out = C.int4{field_0: left, field_4: top, field_8: right, field_C: bottom}
	return out
}
