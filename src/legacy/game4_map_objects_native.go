package legacy

/*
#include "game4_list_vote_native.h"
*/
import "C"

import "unsafe"

func firstMapgenStagedObjectNode_5049D0() *C.nox_map_object_list_node_5048A0 {
	return game4Mapgen.object_head
}
func game4SetMapObjectHead(node *C.nox_map_object_list_node_5048A0) {
	game4Mapgen.object_head = node
}

//export nox_xxx_unitAddToList_5048A0
func nox_xxx_unitAddToList_5048A0(object *C.nox_object_t) *C.nox_map_object_list_node_5048A0 {
	return (*C.nox_map_object_list_node_5048A0)(unsafe.Pointer(mapObjectListAdd5048A0(asObjectS(object))))
}

//export sub_504910
func sub_504910(deltaX, deltaY C.int32_t) C.int32_t {
	return C.int32_t(placeMapgenStagedObjects(int32(deltaX), int32(deltaY)))
}

//export sub_504980
func sub_504980() *C.nox_object_t {
	return asObjectC(firstMapgenStagedObject_504980())
}

//export sub_5049C0
func sub_5049C0(object *C.nox_object_t) *C.nox_object_t {
	return asObjectC(nextMapgenStagedObject_5049C0(asObjectS(object)))
}

//export sub_5049D0
func sub_5049D0() *C.nox_map_object_list_node_5048A0 { return firstMapgenStagedObjectNode_5049D0() }

//export sub_5049E0
func sub_5049E0(node *C.nox_map_object_list_node_5048A0) *C.nox_map_object_list_node_5048A0 {
	next := nextMapgenStagedObjectNode_5049E0((*mapStagedObject)(unsafe.Pointer(node)))
	return (*C.nox_map_object_list_node_5048A0)(unsafe.Pointer(next))
}

//export sub_504A10
func sub_504A10(object *C.nox_object_t) C.int32_t {
	return C.int32_t(bool2int(removeMapgenStagedObject(asObjectS(object))))
}

//export nox_map_object_list_node_object_5048A0
func nox_map_object_list_node_object_5048A0(node *C.nox_map_object_list_node_5048A0) *C.nox_object_t {
	return node.object
}

//export nox_map_object_list_node_next_5048A0
func nox_map_object_list_node_next_5048A0(node *C.nox_map_object_list_node_5048A0) *C.nox_map_object_list_node_5048A0 {
	return node.next
}

//export nox_map_object_list_node_free_5048A0
func nox_map_object_list_node_free_5048A0(node *C.nox_map_object_list_node_5048A0) {
	FreeMapObjectListNode5048A0(unsafe.Pointer(node))
}
