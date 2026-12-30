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
func sub_4A0020() *C.nox_list_item_t {
	return (*C.nox_list_item_t)(unsafe.Pointer(lobbyServerListHead_4A0020()))
}

//export nox_wol_servers_addResult_4A0030
func nox_wol_servers_addResult_4A0030(record *C.nox_gui_server_ent_t) C.int {
	return C.int(addWOLServer((*Nox_gui_server_ent_t)(unsafe.Pointer(record))))
}

//export nox_wol_servers_sortBtnHandler_4A0290
func nox_wol_servers_sortBtnHandler_4A0290(id C.int) {
	SelectWOLServerSortMode_4A0290(int(id))
}

//export sub_4A0360
func sub_4A0360() *C.nox_list_item_t {
	RefreshLobbyMapRows_4A0360()
	return nil
}

//export sub_4A0390
func sub_4A0390() *C.nox_list_item_t {
	resortLobbyResults_4A0390()
	return nil
}

//export sub_4A0410
func sub_4A0410(address *C.nox_cgo_const_char, port C.short) C.int {
	return C.int(bool2int(IsNewLobbyServerEndpoint_4A0410(GoStringP(unsafe.Pointer(address)), int(port))))
}

//export sub_4A0490
func sub_4A0490(id C.int) *C.nox_gui_server_ent_t {
	return findLobbyServerByResultID_4A0490(uint32(id)).C()
}

//export sub_4A04C0
func sub_4A04C0(index C.int) *C.nox_gui_server_ent_t {
	return lobbyServerAtIndex_4A04C0(int32(index)).C()
}
