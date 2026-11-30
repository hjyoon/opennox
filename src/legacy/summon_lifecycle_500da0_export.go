package legacy

/*
#include "GAME1_1.h"
#include "summon_lifecycle_500da0.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func summonStartExportCall500DA0(record *server.DurSpell) int32 {
	return int32(C.nox_xxx_summonStart_500DA0(
		(*C.nox_dur_spell_t)(unsafe.Pointer(record)),
	))
}

func summonFinishExportCall5010D0(record *server.DurSpell) int32 {
	return int32(C.nox_xxx_summonFinish_5010D0(
		(*C.nox_dur_spell_t)(unsafe.Pointer(record)),
	))
}

func summonCancelExportCall5011C0(record *server.DurSpell) {
	C.nox_xxx_summonCancel_5011C0((*C.nox_dur_spell_t)(unsafe.Pointer(record)))
}

//export nox_xxx_summonStart_500DA0
func nox_xxx_summonStart_500DA0(record *C.nox_dur_spell_t) C.int32_t {
	return C.int32_t(summonStartCall500DA0((*server.DurSpell)(unsafe.Pointer(record))))
}

//export nox_xxx_summonFinish_5010D0
func nox_xxx_summonFinish_5010D0(record *C.nox_dur_spell_t) C.int32_t {
	return C.int32_t(summonFinishCall5010D0((*server.DurSpell)(unsafe.Pointer(record))))
}

//export nox_xxx_summonCancel_5011C0
func nox_xxx_summonCancel_5011C0(record *C.nox_dur_spell_t) {
	summonCancelCall5011C0((*server.DurSpell)(unsafe.Pointer(record)))
}
