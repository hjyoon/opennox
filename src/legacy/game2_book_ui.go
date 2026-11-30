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
	if game2BookInputBlocked() {
		return 1
	}
	var id uint32
	if event == 5 {
		id = uint32(*window)
	}
	return C.int(handleBookTab(id, uint32(event)))
}

//export nox_xxx_bookListWndProc_45B5F0
func nox_xxx_bookListWndProc_45B5F0(win *C.nox_window, event, pos C.uint) C.int {
	// Busy and summary inputs can arrive without a full native window record.
	if game2BookInputBlocked() {
		return 1
	}
	if clientBookStateStorage.showDetailPage == 0 {
		return C.int(handleBookList(nil, uint32(event), uint32(pos)))
	}
	return C.int(handleBookList(asWindow(win), uint32(event), uint32(pos)))
}

//export nox_xxx_bookMoveToPage_45B930
func nox_xxx_bookMoveToPage_45B930(index C.int) C.int {
	return C.int(moveBookToPage(int32(index)))
}

//export nox_xxx_book_45BD30
func nox_xxx_book_45BD30(unused1 *C.nox_window, unused2 *C.nox_window_data) C.int { return 1 }

func init() {
	bookWindowABI.list = bookWidgetCallbacks{event: unsafe.Pointer(C.nox_xxx_bookListWndProc_45B5F0), draw: unsafe.Pointer(C.nox_xxx_bookDrawList_45BD40)}
	bookWindowABI.tab = bookWidgetCallbacks{unsafe.Pointer(C.nox_xxx_bookChildWndProcMB_45B360), unsafe.Pointer(C.nox_xxx_book_45BD30), unsafe.Pointer(C.nox_xxx_book_45CF00)}
	bookWindowABI.previous = bookWidgetCallbacks{event: unsafe.Pointer(C.nox_xxx_book_45B210)}
	bookWindowABI.next = bookWidgetCallbacks{event: unsafe.Pointer(C.nox_xxx_bookWndProc_45B070)}
	bookWindowABI.icon = bookWidgetCallbacks{event: unsafe.Pointer(C.nox_xxx_bookWndFn_45CC10), draw: unsafe.Pointer(C.nox_xxx_bookDrawIconFn_45CB30)}
	bookWindowABI.reward = bookWidgetCallbacks{draw: unsafe.Pointer(C.nox_xxx_bookDrawFn_45C7D0)}
}

//export nox_xxx_bookInit_45B9D0
func nox_xxx_bookInit_45B9D0() C.int { return C.int(Nox_xxx_bookInit_45B9D0()) }

//export nox_xxx_bookDrawIconFn_45CB30
func nox_xxx_bookDrawIconFn_45CB30(window *C.uint32_t) C.int {
	return C.int(drawBookPageIcon(AsWindowP(unsafe.Pointer(window)), nil))
}

//export nox_xxx_bookWndFn_45CC10
func nox_xxx_bookWndFn_45CC10(window *C.uint32_t, event C.int, pos C.uint) C.int {
	return C.int(handleBookPageIcon(AsWindowP(unsafe.Pointer(window)), int(event), uint32(pos)))
}
