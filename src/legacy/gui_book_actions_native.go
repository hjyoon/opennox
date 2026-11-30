package legacy

/*
#include "client__gui__guibook.h"
*/
import "C"

func bookText(key string, line int32) *C.wchar2_t {
	return nox_strman_loadString_40F1D0(internCStr(key), nil, internCStr(bookStringsFile), line)
}

//export nox_xxx_bookShowMB_45AD70
func nox_xxx_bookShowMB_45AD70(force C.int) { Nox_xxx_bookShowMB_45AD70(int(force)) }

//export nox_xxx_book_45CF00
func nox_xxx_book_45CF00(data *C.uint32_t) C.int {
	switch *data {
	case 1310:
		player := bookSelectedPlayer()
		key, line := "ToolTipSpellTab", int32(1644)
		if game2PlayerClass(player) == 0 {
			key, line = "ToolTipAbilityTab", 1640
		}
		nox_xxx_cursorSetTooltip_4776B0(bookText(key, line))
	case 1320:
		nox_xxx_cursorSetTooltip_4776B0(bookText("ToolTipGuideTab", 1649))
	}
	return 1
}
