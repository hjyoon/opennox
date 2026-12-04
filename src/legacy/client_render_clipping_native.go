package legacy

/*
#include "GAME2_3.h"

#include "client_ui_words.h"
*/
import "C"

//export sub_49F6D0
func sub_49F6D0(flag C.int) C.int { return C.int(SwapRenderClipFlag_49F6D0(int(flag))) }

//export sub_49F780
func sub_49F780(left, right C.int) C.int {
	return C.int(clipRenderHorizontally_49F780(int32(left), int32(right)))
}

//export nox_xxx_wndDraw_49F7F0
func nox_xxx_wndDraw_49F7F0() { SaveRenderClip_49F7F0() }

//export sub_49F860
func sub_49F860() C.int { return C.int(restoreRenderClip_49F860()) }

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
