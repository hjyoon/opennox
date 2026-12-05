package legacy

/*
#include "defs.h"
#include "game4_mapgen_state.h"
#include "client__gui__guitrade.h"
#include "client__gui__guirank.h"
#include "client__gui__guisumn.h"
#include "server__script__internal.h"
#include "client_ui_words.h"
*/
import "C"
import "unsafe"

//export sub_435F60
func sub_435F60() C.int {
	return C.int(toggleClientMapInfoOverlay_435F60())
}

func Get_nox_alloc_magicEnt_1569668() unsafe.Pointer {
	return legacyPointers.magicEntityAllocator
}

func Set_nox_alloc_magicEnt_1569668(v unsafe.Pointer) {
	legacyPointers.magicEntityAllocator = v
}
