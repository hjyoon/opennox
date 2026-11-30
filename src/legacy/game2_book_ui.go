package legacy

/*
#include "game2_book_native.h"
enum {
    book_reward_active_offset = offsetof(nox_book_state_t, reward_active),
    book_show_detail_offset = offsetof(nox_book_state_t, show_detail_page),
    book_list_drag_index_offset = offsetof(nox_book_state_t, list_drag_index)
};
*/
import "C"

import (
	"unsafe"
)

// Share native window and image slots with the retained C book reference.
var bookUI = (*C.nox_book_ui_slots)(unsafe.Pointer(bookWindowStorage))

var bookDetails = (*C.nox_book_details_t)(unsafe.Pointer(bookDetailStorage))

var (
	_ [unsafe.Sizeof(clientBookWindows{}) - C.sizeof_nox_book_ui_slots]struct{}
	_ [C.sizeof_nox_book_ui_slots - unsafe.Sizeof(clientBookWindows{})]struct{}
	_ [unsafe.Sizeof(clientBookDetails{}) - C.sizeof_nox_book_details_t]struct{}
	_ [C.sizeof_nox_book_details_t - unsafe.Sizeof(clientBookDetails{})]struct{}
)

var bookState = (*C.nox_book_state_t)(unsafe.Pointer(clientBookStateStorage))

var (
	_ [C.sizeof_nox_book_state_t - unsafe.Sizeof(clientBookState{})]struct{}
	_ [unsafe.Sizeof(clientBookState{}) - C.sizeof_nox_book_state_t]struct{}
	_ [C.book_reward_active_offset - unsafe.Offsetof(clientBookState{}.rewardActive)]struct{}
	_ [unsafe.Offsetof(clientBookState{}.rewardActive) - C.book_reward_active_offset]struct{}
	_ [C.book_show_detail_offset - unsafe.Offsetof(clientBookState{}.showDetailPage)]struct{}
	_ [unsafe.Offsetof(clientBookState{}.showDetailPage) - C.book_show_detail_offset]struct{}
	_ [C.book_list_drag_index_offset - unsafe.Offsetof(clientBookState{}.listDragIndex)]struct{}
	_ [unsafe.Offsetof(clientBookState{}.listDragIndex) - C.book_list_drag_index_offset]struct{}
)

//export nox_book_state_storage
func nox_book_state_storage() *C.nox_book_state_t { return bookState }

//export nox_book_details_storage
func nox_book_details_storage() *C.nox_book_details_t { return bookDetails }

//export nox_book_ui_storage
func nox_book_ui_storage() *C.nox_book_ui_slots {
	return bookUI
}

//export nox_xxx_bookWndProc_45B070
func nox_xxx_bookWndProc_45B070(unused1 *C.nox_window, event C.int) C.int {
	return C.int(handleBookNextPage(int(event)))
}

//export nox_xxx_book_45B210
func nox_xxx_book_45B210(unused1 *C.nox_window, event C.int) C.int {
	return C.int(handleBookPreviousPage(int(event)))
}

//export nox_xxx_bookChildWndProcMB_45B360
func nox_xxx_bookChildWndProcMB_45B360(window *C.uint32_t, event C.uint) C.int {
	return C.int(handleBookTab(uint32(*window), uint32(event)))
}

//export nox_xxx_bookListWndProc_45B5F0
func nox_xxx_bookListWndProc_45B5F0(win *C.nox_window, event, pos C.uint) C.int {
	return C.int(handleBookList(asWindow(win), uint32(event), uint32(pos)))
}

//export nox_xxx_bookMoveToPage_45B930
func nox_xxx_bookMoveToPage_45B930(index C.int) C.int {
	return C.int(moveBookToPage(int32(index)))
}

//export nox_xxx_book_45BD30
func nox_xxx_book_45BD30(unused1 *C.nox_window, unused2 *C.nox_window_data) C.int { return 1 }

//export nox_xxx_bookInit_45B9D0
func nox_xxx_bookInit_45B9D0() C.int {
	bookState.player_word = C.uintptr_t(worldOwnerStorage.local_player_word)
	loadImage := func(name string) *C.nox_video_bag_image_t {
		p := CString(name)
		defer C.free(unsafe.Pointer(p))
		return nox_xxx_gLoadImg_42F970(p)
	}
	for i, name := range []string{"ArrowNW", "ArrowN", "ArrowNE", "ArrowW", "ArrowE", "ArrowSW", "ArrowS", "ArrowSE"} {
		image := loadImage(name)
		bookUI.arrows[i] = image
		if image == nil {
			return 0
		}
	}
	bookUI.background = loadImage("BookOfKnowledge")
	if bookUI.background == nil {
		return 0
	}
	bookUI.guide_tab_lit = loadImage("GuideTabLit")
	if bookUI.guide_tab_lit == nil {
		return 0
	}
	bookUI.spell_tab_lit = loadImage("SpellTabLit")
	if bookUI.spell_tab_lit == nil {
		return 0
	}
	loadAnim := func(name string) *C.nox_things_imageRef_t {
		p := CString(name)
		defer C.free(unsafe.Pointer(p))
		return nox_xxx_gLoadAnim_42FA20(p)
	}
	bookDetails.forward = loadAnim("BookPageForward")
	if bookDetails.forward == nil {
		return 0
	}
	nox_book_anim_set_end(bookDetails.forward, unsafe.Pointer(C.nox_xxx_bookClickSpell_45B1F0))
	bookDetails.backward = loadAnim("BookPageBackward")
	if bookDetails.backward == nil {
		return 0
	}
	nox_book_anim_set_end(bookDetails.backward, unsafe.Pointer(C.nox_xxx_bookClickSpell_45B1F0))
	bookUI.list_window = nox_window_new(nil, 1196, 5, clientDisplayStorage.height-323, 285, 168, nil)
	root := bookUI.list_window
	asWindow(root).AddCleanup(func() {
		if bookUI.list_window == root {
			bookUI.list_window = nil
			bookDetails.left_arrow, bookDetails.right_arrow, bookDetails.page_icon = nil, nil, nil
		}
	})
	nox_window_set_all_funcs(bookUI.list_window, unsafe.Pointer(C.nox_xxx_bookListWndProc_45B5F0), unsafe.Pointer(C.nox_xxx_bookDrawList_45BD40), nil)
	game2BookHide(bookUI.list_window, 1)
	first := nox_window_new(bookUI.list_window, 8, 257, 15, 27, 40, nil)
	if first == nil {
		return 0
	}
	nox_window_set_all_funcs(first, unsafe.Pointer(C.nox_xxx_bookChildWndProcMB_45B360), unsafe.Pointer(C.nox_xxx_book_45BD30), unsafe.Pointer(C.nox_xxx_book_45CF00))
	first.id = 1320
	second := nox_window_new(bookUI.list_window, 8, 253, 61, 27, 40, nil)
	if second == nil {
		return 0
	}
	nox_window_set_all_funcs(second, unsafe.Pointer(C.nox_xxx_bookChildWndProcMB_45B360), unsafe.Pointer(C.nox_xxx_book_45BD30), unsafe.Pointer(C.nox_xxx_book_45CF00))
	second.id = 1310
	bookDetails.left_arrow = nox_window_new(bookUI.list_window, 136, 24, 138, 20, 20, nil)
	nox_window_set_all_funcs(bookDetails.left_arrow, unsafe.Pointer(C.nox_xxx_book_45B210), nil, nil)
	nox_xxx_wndSetIcon_46AE60(bookDetails.left_arrow, loadImage("ArrowW"))
	bookDetails.right_arrow = nox_window_new(bookUI.list_window, 136, 233, 138, 20, 20, nil)
	nox_window_set_all_funcs(bookDetails.right_arrow, unsafe.Pointer(C.nox_xxx_bookWndProc_45B070), nil, nil)
	nox_xxx_wndSetIcon_46AE60(bookDetails.right_arrow, loadImage("ArrowE"))
	bookDetails.page_icon = nox_window_new(bookUI.list_window, 8, 63, 19, 30, 30, nil)
	nox_window_set_all_funcs(bookDetails.page_icon, unsafe.Pointer(C.nox_xxx_bookWndFn_45CC10), unsafe.Pointer(C.nox_xxx_bookDrawIconFn_45CB30), nil)
	game2BookHide(bookDetails.page_icon, 1)
	bookDetails.reward = nox_window_new(nil, 40, 0, 0, 30, 30, nil)
	reward := bookDetails.reward
	asWindow(reward).AddCleanup(func() {
		if bookDetails.reward == reward {
			bookDetails.reward = nil
		}
	})
	nox_window_set_all_funcs(bookDetails.reward, nil, unsafe.Pointer(C.nox_xxx_bookDrawFn_45C7D0), nil)
	game2BookHide(bookDetails.reward, 1)
	bookState.page_mode = 0
	bookState.guide_mode = 0
	bookState.show_detail_page = 1
	bookState.list_page = 0
	return 1
}

//export nox_xxx_bookDrawIconFn_45CB30
func nox_xxx_bookDrawIconFn_45CB30(window *C.uint32_t) C.int {
	return C.int(drawBookPageIcon(AsWindowP(unsafe.Pointer(window)), nil))
}

//export nox_xxx_bookWndFn_45CC10
func nox_xxx_bookWndFn_45CC10(window *C.uint32_t, event C.int, pos C.uint) C.int {
	return C.int(handleBookPageIcon(AsWindowP(unsafe.Pointer(window)), int(event), uint32(pos)))
}
