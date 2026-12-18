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
	_ [unsafe.Sizeof(mapRuleNote{})]byte                 = [C.sizeof_nox_rule_list_item_t]byte{}
	_ [unsafe.Offsetof(mapRuleNote{}.preservedLine)]byte = [unsafe.Offsetof(C.nox_rule_list_item_t{}.text)]byte{}
)

//export sub_57A3F0
func sub_57A3F0(filename, settingsData *C.char, notes *C.int, selectedMode C.int) C.int {
	settings := (*server.GameSettingsRecord)(unsafe.Pointer(settingsData))
	list := (*intrusiveListNode425760)(unsafe.Pointer(notes))
	return C.int(bool2int(loadMapRuleFile_57A3F0(GoString(filename), settings, list, noxflags.GameFlag(uint32(selectedMode)))))
}

//export sub_57A4D0
func sub_57A4D0(line *C.wchar2_t, settingsData *C.char, notes *C.int, selectedMode C.int) {
	settings := (*server.GameSettingsRecord)(unsafe.Pointer(settingsData))
	list := (*intrusiveListNode425760)(unsafe.Pointer(notes))
	parseMapRuleLine_57A4D0(mapRuleWide(unsafe.Pointer(line)), settings, list, noxflags.GameFlag(uint32(selectedMode)))
}

//export sub_57A620
func sub_57A620(tokenCount C.uchar, wideTokens **C.rule_const_wchar2_t, settingsData *C.char, selectedMode C.int) C.int {
	tokens := make([][]uint16, int(tokenCount))
	for i, p := range unsafe.Slice(wideTokens, len(tokens)) {
		tokens[i] = mapRuleWide(unsafe.Pointer(p))
	}
	settings := (*server.GameSettingsRecord)(unsafe.Pointer(settingsData))
	return C.int(bool2int(applyMapRuleTokens_57A620(tokens, settings, noxflags.GameFlag(uint32(selectedMode)))))
}

//export sub_57ADF0
func sub_57ADF0(notes *C.int) *C.int {
	first := clearMapRuleNotes_57ADF0((*intrusiveListNode425760)(unsafe.Pointer(notes)))
	return (*C.int)(unsafe.Pointer(first))
}
