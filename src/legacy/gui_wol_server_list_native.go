package legacy

/*
#include <stddef.h>
#include "GAME2_3.h"
#include "client__shell__noxworld.h"
#include "cgo_const.h"

typedef const nox_gui_server_ent_t nox_wol_const_server_t;


enum {
    nox_wol_record_offset = offsetof(nox_gui_server_node_t, server),
    nox_wol_row_offset = offsetof(nox_gui_server_node_t, row),
};
*/
import "C"

import "unsafe"

var (
	_ [C.nox_wol_record_offset - unsafe.Offsetof(wolServerListNode{}.record)]byte
	_ [unsafe.Offsetof(wolServerListNode{}.record) - C.nox_wol_record_offset]byte
	_ [C.nox_wol_row_offset - unsafe.Offsetof(wolServerListNode{}.row)]byte
	_ [unsafe.Offsetof(wolServerListNode{}.row) - C.nox_wol_row_offset]byte
	_ [C.sizeof_nox_gui_server_node_t - unsafe.Sizeof(wolServerListNode{})]byte
	_ [unsafe.Sizeof(wolServerListNode{}) - C.sizeof_nox_gui_server_node_t]byte
)

func wolServerNode(record unsafe.Pointer) *C.nox_gui_server_node_t {
	return (*C.nox_gui_server_node_t)(unsafe.Add(record, -int(C.nox_wol_record_offset)))
}

func wolServerRecord(item *C.nox_list_item_t) *Nox_gui_server_ent_t {
	return (*Nox_gui_server_ent_t)(unsafe.Add(unsafe.Pointer(item), C.nox_wol_record_offset))
}

func wolServerHead() *C.nox_list_item_t { return (*C.nox_list_item_t)(unsafe.Pointer(&wolServerList)) }

//export nox_wol_server_row_get
func nox_wol_server_row_get(record *C.nox_wol_const_server_t) *nox_window {
	if record == nil {
		return nil
	}
	return wolServerNode(unsafe.Pointer(record)).row
}

//export nox_wol_server_row_set
func nox_wol_server_row_set(record *C.nox_gui_server_ent_t, row *nox_window) {
	if record != nil {
		wolServerNode(unsafe.Pointer(record)).row = row
	}
}

//export sub_49FFA0
func sub_49FFA0(destroy C.int) *C.nox_list_item_t { clearWOLServers(destroy != 0); return nil }

//export sub_4A0020
func sub_4A0020() *C.nox_list_item_t { return wolServerHead() }

func insertWOLServer(node *C.nox_list_item_t) C.int {
	return C.int(insertWOLServerNode((*intrusiveListNode425760)(unsafe.Pointer(node))))
}

//export nox_wol_servers_addResult_4A0030
func nox_wol_servers_addResult_4A0030(record *C.nox_gui_server_ent_t) C.int {
	return C.int(addWOLServer((*Nox_gui_server_ent_t)(unsafe.Pointer(record))))
}

//export nox_wol_servers_sortBtnHandler_4A0290
func nox_wol_servers_sortBtnHandler_4A0290(id C.int) {
	column := id - 10047
	if column < 0 || column >= 5 {
		return
	}
	mode := uint32(2 * column)
	if *wolServerSortMode() == mode {
		mode++
	}
	*wolServerSortMode() = mode
}

//export sub_4A0360
func sub_4A0360() *C.nox_list_item_t {
	for item := nox_common_list_getFirstSafe_425890(wolServerHead()); item != nil; item = nox_common_list_getNextSafe_4258A0(item) {
		nox_gui_wol_newServerLine_43B7C0(wolServerRecord(item).C())
	}
	return nil
}

//export sub_4A0390
func sub_4A0390() *C.nox_list_item_t {
	var items []*C.nox_list_item_t
	for item := nox_common_list_getFirstSafe_425890(wolServerHead()); item != nil; {
		next := nox_common_list_getNextSafe_4258A0(item)
		nox_common_list_remove_425920(unsafe.Pointer(item))
		items = append(items, item)
		item = next
	}
	for _, item := range items {
		insertWOLServer(item)
	}
	return sub_4A0360()
}

//export sub_4A0410
func sub_4A0410(address *C.nox_cgo_const_char, port C.short) C.int {
	return C.int(bool2int(Sub_4A0410(GoStringP(unsafe.Pointer(address)), int(port))))
}

//export sub_4A0490
func sub_4A0490(id C.int) *C.nox_gui_server_ent_t {
	for item := nox_common_list_getFirstSafe_425890(wolServerHead()); item != nil; item = nox_common_list_getNextSafe_4258A0(item) {
		if record := wolServerRecord(item); record.Field_9 == uint32(id) {
			return record.C()
		}
	}
	return nil
}

//export sub_4A04C0
func sub_4A04C0(index C.int) *C.nox_gui_server_ent_t {
	for item := nox_common_list_getFirstSafe_425890(wolServerHead()); item != nil; item = nox_common_list_getNextSafe_4258A0(item) {
		if index == 0 {
			return wolServerRecord(item).C()
		}
		index--
	}
	return nil
}
