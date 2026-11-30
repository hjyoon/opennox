package legacy

/*
#include "GAME5_2.h"
typedef const wchar2_t rule_const_wchar2_t;
*/
import "C"

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

var (
	_ [unsafe.Sizeof(mapRuleNote{})]byte        = [C.sizeof_nox_rule_list_item_t]byte{}
	_ [unsafe.Offsetof(mapRuleNote{}.text)]byte = [unsafe.Offsetof(C.nox_rule_list_item_t{}.text)]byte{}
)

//export sub_57A3F0
func sub_57A3F0(filename, data *C.char, notes *C.int, mode C.int) C.int {
	settings := (*server.Settings2)(unsafe.Pointer(data))
	list := (*intrusiveListNode425760)(unsafe.Pointer(notes))
	return C.int(bool2int(readMapRuleFile(GoString(filename), settings, list, noxflags.GameFlag(uint32(mode)))))
}

//export sub_57A4D0
func sub_57A4D0(line *C.wchar2_t, data *C.char, notes *C.int, mode C.int) {
	settings := (*server.Settings2)(unsafe.Pointer(data))
	list := (*intrusiveListNode425760)(unsafe.Pointer(notes))
	readMapRuleLine(mapRuleWide(unsafe.Pointer(line)), settings, list, noxflags.GameFlag(uint32(mode)))
}

//export sub_57A620
func sub_57A620(count C.uchar, args **C.rule_const_wchar2_t, data *C.char, mode C.int) C.int {
	tokens := make([][]uint16, int(count))
	for i, p := range unsafe.Slice(args, len(tokens)) {
		tokens[i] = mapRuleWide(unsafe.Pointer(p))
	}
	settings := (*server.Settings2)(unsafe.Pointer(data))
	return C.int(bool2int(applyMapRuleTokens(tokens, settings, noxflags.GameFlag(uint32(mode)))))
}

//export sub_57ADF0
func sub_57ADF0(notes *C.int) *C.int {
	first := clearMapRuleNotes((*intrusiveListNode425760)(unsafe.Pointer(notes)))
	return (*C.int)(unsafe.Pointer(first))
}
