package legacy

/*
#include "defs.h"
void nox_common_list_clear_425760(nox_list_item_t* list);
void nox_common_scanAddMap(char* filename);
void nox_common_maplist_add_4D0760(nox_map_list_item* mp);
void* sub_425770(void* a1p);
*/
import "C"
import "unsafe"

var _ = [1]struct{}{}[unsafe.Sizeof(C.nox_map_list_item{})-unsafe.Sizeof(Nox_map_list_item{})]

type nox_map_list_item = C.nox_map_list_item

//export nox_xxx_mapGetTypeMB_4CFFA0
func nox_xxx_mapGetTypeMB_4CFFA0(record unsafe.Pointer) C.int {
	return C.int(mapMetadataFlags4CFFA0(record))
}

//export sub_4CFFC0
func sub_4CFFC0(entry *C.nox_map_list_item) C.int {
	return C.int(mapListGameFlags4CFFC0((*Nox_map_list_item)(unsafe.Pointer(entry))))
}

//export nox_common_maplist_first_4D09B0
func nox_common_maplist_first_4D09B0() *C.nox_map_list_item {
	return (*C.nox_map_list_item)(unsafe.Pointer(firstMapListItem()))
}

//export nox_common_maplist_next_4D09C0
func nox_common_maplist_next_4D09C0(entry *C.nox_map_list_item) *C.nox_map_list_item {
	return (*C.nox_map_list_item)(unsafe.Pointer(nextMapListItem((*Nox_map_list_item)(unsafe.Pointer(entry)))))
}

//export nox_common_maplist_add_4D0760
func nox_common_maplist_add_4D0760(entry *C.nox_map_list_item) {
	Nox_common_maplist_add_4D0760((*Nox_map_list_item)(unsafe.Pointer(entry)))
}

//export nox_common_maplist_free_4D0970
func nox_common_maplist_free_4D0970() { Nox_common_maplist_free_4D0970() }
