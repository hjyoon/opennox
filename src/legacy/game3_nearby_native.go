package legacy

/*
#include "cgo_const.h"
#include "game3_widgets_native.h"
typedef const nox_gui_server_ent_t nox_const_gui_server_ent;
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

//export sub_4A2560
func sub_4A2560(xy *C.nox_cgo_const_uint32, s *C.nox_const_gui_server_ent) C.int {
	if xy == nil || s == nil {
		return 0
	}
	// The record is packed. Copy the two scalar coordinates without an aligned
	// native short load; the record's fixed 169-byte format is not a native node.
	b := unsafe.Slice((*byte)(unsafe.Pointer(s)), 169)
	mapX, mapY := int16(uint16(b[44])|uint16(b[45])<<8), int16(uint16(b[46])|uint16(b[47])<<8)
	point := (*[2]uint32)(unsafe.Pointer(xy))
	if withinNearbyServerRadius_4A2560(point[0], point[1], mapX, mapY, memmap.Float64(0x581450, nearbyServerRadiusOffset_583A48)) {
		return 1
	}
	return 0
}

//export sub_4A25C0
func sub_4A25C0(xy *C.uint32_t, head *C.nox_list_item_t) C.int {
	return C.int(countNearbyWOLServers_4A25C0((*[2]uint32)(unsafe.Pointer(xy)), (*intrusiveListNode425760)(unsafe.Pointer(head))))
}

//export sub_4A2610
func sub_4A2610(owner *C.nox_window, xy *C.uint32_t, head *C.nox_list_item_t) *C.nox_window {
	var callback unsafe.Pointer
	if owner != nil {
		callback = unsafe.Pointer(owner.field_94)
	}
	return (*C.nox_window)(showNearbyWOLServers_4A2610(asWindow(owner), (*[2]uint32)(unsafe.Pointer(xy)),
		(*intrusiveListNode425760)(unsafe.Pointer(head)), callback).C())
}

//export sub_4A2830
func sub_4A2830(x, y C.int, out *C.uint32_t) *C.uint32_t {
	if out != nil {
		left, top := nearbyWOLPopupPosition_4A2830(int32(x), int32(y))
		p := unsafe.Slice(out, 2)
		p[0] = C.uint32_t(left)
		p[1] = C.uint32_t(top)
	}
	return out
}

//export sub_4A2890
func sub_4A2890() C.int { return C.int(closeNearbyWOLServers_4A2890()) }

//export sub_4A28B0
func sub_4A28B0() C.int {
	if nearbyWOLPopup_7139D8 != nil {
		return 1
	}
	return 0
}

//export sub_4A28C0
func sub_4A28C0(i C.int) *C.nox_gui_server_ent_t {
	return nearbyWOLServerAtIndex_4A28C0(int32(i)).C()
}
