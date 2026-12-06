package legacy

/*
#include "client__gui__guicon.h"
#include "client__gui__guimsg.h"
#include "common__system__settings.h"
*/
import "C"

import "unsafe"

func init() {
	centerMessageMemory = game1CenterMemory
}

//export nox_xxx_printCentered_445490
func nox_xxx_printCentered_445490(text *C.wchar2_t) {
	printCenteredText445490((*uint16)(unsafe.Pointer(text)))
}

func centerMessageWithNumber(format *wchar2_t, value C.int) {
	var text [centerMessageTextCapacity]wchar2_t
	formatWideNumber(text[:], format, value)
	nox_xxx_printCentered_445490(&text[0])
}

func centerMessageWithName(format, name *wchar2_t) {
	var text [centerMessageTextCapacity]wchar2_t
	formatWideStrings(text[:], format, name, nil)
	nox_xxx_printCentered_445490(&text[0])
}

//export sub_409FB0_settings
func sub_409FB0_settings(mode C.short, limit C.ushort) {
	setGameModeScoreLimit_409FB0(int16(mode), uint16(limit))
}
