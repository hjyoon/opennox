package legacy

/*
#include "GAME4_2.h"
*/
import "C"

import "unsafe"

//export nox_mapgenSelectBackdropNative_524070
func nox_mapgenSelectBackdropNative_524070(raw, room *C.uint8_t) C.int {
	return selectMapgenBackdrop((*mapgenThemeRecord)(unsafe.Pointer(raw)), (*mapgenRoomRecord)(unsafe.Pointer(room)))
}

//export sub_524070
func sub_524070(theme, room C.int) C.int {
	return selectMapgenBackdrop((*mapgenThemeRecord)(unsafe.Pointer(mapgenThemeByToken(theme))), mapgenRoomByToken(uint32(room)))
}

//export sub_524090
func sub_524090(room C.int, raw *C.int) C.int {
	settings := (*mapgenDecorSettings)(unsafe.Pointer(raw))
	return C.int(selectMapgenRoomDecoration_524090(mapgenRoomByToken(uint32(room)), settings))
}

//export nox_xxx_mapGenDecorChkConstaint_5241C0
func nox_xxx_mapGenDecorChkConstaint_5241C0(definition, room C.int) C.int {
	return C.int(bool2int(mapgenDecorMatchesBucket(mapgenResolveDecorDefinition(C.uint32_t(definition)),
		mapgenRoomByToken(uint32(room)))))
}

//export nox_xxx_mapGenChkDecorFillsRoom_5241F0
func nox_xxx_mapGenChkDecorFillsRoom_5241F0(definition, room C.int) C.int {
	return C.int(bool2int(mapgenDecorFitsRoom(mapgenResolveDecorDefinition(C.uint32_t(definition)),
		mapgenRoomByToken(uint32(room)))))
}

//export nox_xxx_mapGenDecorChkLimit_524220
func nox_xxx_mapGenDecorChkLimit_524220(raw *C.int, token C.int) C.char {
	mapgenConsumeDecorLimit((*mapgenDecorSettings)(unsafe.Pointer(raw)), C.uint32_t(token))
	return 0
}

//export nox_mapgenMakeRoomsNative_524310
func nox_mapgenMakeRoomsNative_524310(theme *C.uint8_t) C.int {
	return legacyMapgenLayout.assignRoomDecor((*mapgenDecorTheme)(unsafe.Pointer(theme)))
}

//export nox_xxx_mapGenMakeRooms_524310
func nox_xxx_mapGenMakeRooms_524310(theme C.int) C.int {
	return nox_mapgenMakeRoomsNative_524310(mapgenThemeByToken(theme))
}
