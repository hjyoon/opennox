package legacy

/*
#include "GAME1.h"
#include "GAME1_1.h"
#include "GAME1_2.h"
#include "GAME1_3.h"
#include "GAME2.h"
#include "GAME2_1.h"
#include "GAME2_2.h"
#include "GAME2_3.h"
#include "client__gui__guispell.h"
#include "client__gui__window.h"

*/
import "C"

import "unsafe"

func init() {
	quickbarWindowABI.blankDraw = unsafe.Pointer(C.nox_xxx_quickbarButtonBookDraw_45EF30)
	quickbarWindowABI.frame = unsafe.Pointer(C.nox_xxx_quickbar_45F8D0)
	quickbarWindowABI.arrow = quickbarWindowCallbacks{event: unsafe.Pointer(C.nox_xxx_quickbarTrapUpDownProc_45F630), draw: unsafe.Pointer(C.nox_xxx_quickbarTrapUpDownDraw_45F6F0)}
	quickbarWindowABI.slot = unsafe.Pointer(C.nox_xxx_quickBarWnd_45EF50)
	quickbarWindowABI.spell = unsafe.Pointer(C.nox_xxx_quickBarWarriorDraw_45FDE0)
	quickbarWindowABI.ability = unsafe.Pointer(C.nox_xxx_quickBarDrawFn_45FBD0)
	quickbarWindowABI.activate = quickbarWindowCallbacks{event: unsafe.Pointer(C.nox_xxx_quickbarTrapButtonProc_45F7A0), draw: unsafe.Pointer(C.nox_xxx_quickbarDrawFn_460000)}
	quickbarWindowABI.construct = unsafe.Pointer(C.nox_xxx_quickbarTrapProc_45FB90)
	quickbarWindowABI.trapLabel = unsafe.Pointer(C.nox_xxx_quickbarDraw_45FAC0)
	quickbarWindowABI.spellLabel = unsafe.Pointer(C.sub_45F9B0)
	quickbarWindowABI.key = unsafe.Pointer(C.sub_45F5D0)
	quickbarWindowABI.book = quickbarWindowCallbacks{unsafe.Pointer(C.nox_xxx_quickbarButtonBookWnd_45F450), unsafe.Pointer(C.nox_xxx_quickbarButtonBookDraw_45EF30), unsafe.Pointer(C.nox_xxx_quickbarButtonBook_45F3F0)}
	quickbarWindowABI.drag = quickbarWindowCallbacks{event: unsafe.Pointer(C.sub_45EF40), draw: unsafe.Pointer(C.sub_45F8F0)}
	quickbarWindowABI.nugget = quickbarWindowCallbacks{unsafe.Pointer(C.sub_45F520), unsafe.Pointer(C.nox_xxx_quickbarButtonBookDraw_45EF30), unsafe.Pointer(C.sub_45F480)}
}

//export nox_xxx_quickBarCreate_45E190
func nox_xxx_quickBarCreate_45E190() C.int { return C.int(bool2int(createQuickbarWindows_45E190())) }
