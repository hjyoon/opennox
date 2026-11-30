package legacy

/*
#include "GAME1_1.h"
#include "charm_lifecycle_5011f0.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func charmStartExportCall5011F0(record *server.DurSpell) int32 {
	return int32(C.nox_xxx_charmCreature1_5011F0(
		(*C.nox_dur_spell_t)(unsafe.Pointer(record)),
	))
}

func charmFinishExportCall5013E0(record *server.DurSpell) int32 {
	return int32(C.nox_xxx_charmCreatureFinish_5013E0(
		(*C.nox_dur_spell_t)(unsafe.Pointer(record)),
	))
}

func charmCancelExportCall501690(record *server.DurSpell) int32 {
	return int32(C.nox_xxx_charmCreature2_501690(
		(*C.nox_dur_spell_t)(unsafe.Pointer(record)),
	))
}

//export nox_xxx_charmCreature1_5011F0
func nox_xxx_charmCreature1_5011F0(record *C.nox_dur_spell_t) C.int32_t {
	return C.int32_t(charmStartCall5011F0((*server.DurSpell)(unsafe.Pointer(record))))
}

//export nox_xxx_charmCreatureFinish_5013E0
func nox_xxx_charmCreatureFinish_5013E0(record *C.nox_dur_spell_t) C.int32_t {
	return C.int32_t(charmFinishCall5013E0((*server.DurSpell)(unsafe.Pointer(record))))
}

//export nox_xxx_charmCreature2_501690
func nox_xxx_charmCreature2_501690(record *C.nox_dur_spell_t) C.int32_t {
	return C.int32_t(charmCancelCall501690((*server.DurSpell)(unsafe.Pointer(record))))
}
