package legacy

/*
#include "GAME3_1.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/ntype"
)

type summonNativeRecord = C.nox_gui_summon_record

var (
	_ [unsafe.Sizeof(summonRecord{}) - C.sizeof_nox_gui_summon_record]struct{}
	_ [C.sizeof_nox_gui_summon_record - unsafe.Sizeof(summonRecord{})]struct{}
)

func summonRecordNative(record *summonRecord) *summonNativeRecord {
	return (*summonNativeRecord)(unsafe.Pointer(record))
}

//export nox_xxx_wndSummonGet_4C2410
func nox_xxx_wndSummonGet_4C2410(pos *C.nox_summon_const_position_t) *summonNativeRecord {
	return summonRecordNative(summonAtPosition((*ntype.Point32)(unsafe.Pointer(pos))))
}

//export sub_4C2BF0
func sub_4C2BF0() *C.int { return (*C.int)(unsafe.Pointer(clearSummonGrid())) }

//export sub_4C2D60
func sub_4C2D60() *summonNativeRecord { return summonRecordNative(firstSummon()) }

//export sub_4C2D90
func sub_4C2D90(record *summonNativeRecord) *summonNativeRecord {
	return summonRecordNative(nextSummon(asSummonRecord(unsafe.Pointer(record))))
}

//export sub_4C2DD0
func sub_4C2DD0(record *C.nox_summon_const_record_t) C.int {
	return C.int(bool2int(summonMayMove(asSummonRecord(unsafe.Pointer(record)))))
}

//export sub_4C2E00
func sub_4C2E00() C.int { return C.int(summonHasMobile()) }

//export nox_xxx_cliSummonCreat_4C2E50
func nox_xxx_cliSummonCreat_4C2E50(code, thing, silent C.int) {
	addSummonCreature(int32(code), int32(thing), silent != 0)
}

//export sub_4C2EF0
func sub_4C2EF0(thing C.int) C.int { return C.int(summonCreatureSize(int32(thing))) }

//export sub_4C2F20
func sub_4C2F20() *summonNativeRecord { return summonRecordNative(allocateSummon()) }

//export sub_4C2F70
func sub_4C2F70() *summonNativeRecord { packSummonGrid(); return nil }

//export sub_4C2FD0
func sub_4C2FD0(record *summonNativeRecord) C.int {
	return C.int(placeSummonInGrid(asSummonRecord(unsafe.Pointer(record))))
}

//export sub_4C3030
func sub_4C3030(pos *C.nox_summon_const_i32_t, size C.int, record *summonNativeRecord) C.int {
	point := (*ntype.Point32)(unsafe.Pointer(pos))
	return C.int(setSummonGridRect(point.X, point.Y, int32(size), asSummonRecord(unsafe.Pointer(record))))
}

//export sub_4C30C0
func sub_4C30C0(pos *C.nox_summon_const_i32_t, size C.int) C.int {
	if size <= 0 {
		return 1
	}
	point := (*ntype.Point32)(unsafe.Pointer(pos))
	return C.int(bool2int(summonGridHasSpace(point.X, point.Y, int32(size))))
}

//export nox_xxx_cliSummonOnDieOrBanish_4C3140
func nox_xxx_cliSummonOnDieOrBanish_4C3140(code C.int, silent unsafe.Pointer) {
	removeSummonCreature(int32(code), silent != nil)
}

//export sub_4C31D0
func sub_4C31D0(code C.int) *summonNativeRecord { return summonRecordNative(findSummon(int32(code))) }

//export sub_4C3210
func sub_4C3210(record *summonNativeRecord) *summonNativeRecord {
	return summonRecordNative(deactivateSummon(asSummonRecord(unsafe.Pointer(record))))
}

//export nox_xxx_sprite_4C3220
func nox_xxx_sprite_4C3220(sprite *nox_drawable) C.int {
	return C.int(DrawableHasActiveSummon_4C3220(asDrawable(sprite)))
}

//export sub_4C3260
func sub_4C3260() C.int { return C.int(bool2int(hasActiveSummon())) }
