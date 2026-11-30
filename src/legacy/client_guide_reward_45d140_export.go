package legacy

/*
#include <stdint.h>

#include "GAME2.h"

*/
import "C"

var clientGuideRewardCall45D140 = func(guide, notify int32) {
	clientGuideRewardNative45D140(
		int(guide),
		notify != 0,
		clientGuideRewardHooks45D140{
			currentPlayer: Get_dword_8531A0_2576,
			relatedGuides: clientGuideRelationsNative45D140,
			setBookModes: func() {
				bookState.page_mode = 1
				bookState.guide_mode = 1
			},
			sortGuideList: func(class uint8) {
				C.nox_xxx_guiSpellSortList_45ADF0(C.int(class))
			},
			findGuidePage: clientGuidePageNative45D140,
			hideBook: func(value int) {
				C.nox_xxx_bookHideMB_45ACA0(C.int(value))
			},
			moveBookToPage: func(page int) {
				C.nox_xxx_bookMoveToPage_45B930(C.int(page))
			},
			openBook: func(value int) {
				C.nox_xxx_book_45B010(C.int(value))
			},
			showGuideReward: func(guide int) {
				C.nox_xxx_bookGuideRewardCli_native_45D140(C.int(guide))
			},
		},
	)
}

func clientGuideRewardExportCall45D140(guide, notify int32) {
	C.nox_xxx_netGuideRewardCli_45D140(C.int(guide), C.int(notify))
}

//export nox_xxx_netGuideRewardCli_45D140
func nox_xxx_netGuideRewardCli_45D140(guide, notify C.int) {
	clientGuideRewardCall45D140(int32(guide), int32(notify))
}
