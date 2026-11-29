package legacy

/*
#include <stdlib.h>
#include "quest_journal_500540.h"
*/
import "C"

import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

var (
	_ [unsafe.Sizeof(questJournalEntry{}) - C.sizeof_nox_quest_journal_native]struct{}
	_ [C.sizeof_nox_quest_journal_native - unsafe.Sizeof(questJournalEntry{})]struct{}
	_ = [1]struct{}{}[unsafe.Offsetof(C.nox_quest_journal_native{}.kind)-unsafe.Offsetof(questJournalEntry{}.kind)]
	_ = [1]struct{}{}[unsafe.Offsetof(C.nox_quest_journal_native{}.value)-unsafe.Offsetof(questJournalEntry{}.value)]
	_ = [1]struct{}{}[unsafe.Offsetof(C.nox_quest_journal_native{}.next)-unsafe.Offsetof(questJournalEntry{}.next)]
	_ = [1]struct{}{}[unsafe.Offsetof(C.nox_quest_journal_native{}.prev)-unsafe.Offsetof(questJournalEntry{}.prev)]
)

func releaseQuestJournalEntry(entry *questJournalEntry) {
	ptr := unsafe.Pointer(entry)
	if !alloc.TryFreePtr(ptr) {
		C.free(ptr)
	}
}

func questJournalSetExportCall500540(name string, value int32) *questJournalEntry {
	cname := CString(name)
	defer C.free(unsafe.Pointer(cname))
	return (*questJournalEntry)(unsafe.Pointer(C.nox_xxx_journalQuestSet_500540(cname, C.int32_t(value))))
}

func questJournalGetIntExportCall500750(name string) int32 {
	cname := CString(name)
	defer C.free(unsafe.Pointer(cname))
	return int32(C.sub_500750(cname))
}

func questJournalGetFloatExportCall500770(name string) float64 {
	cname := CString(name)
	defer C.free(unsafe.Pointer(cname))
	return float64(C.sub_500770(cname))
}

func questJournalDeleteEntryExportCall500790(entry *questJournalEntry) {
	C.sub_500790((*C.nox_quest_journal_native)(unsafe.Pointer(entry)))
}

func questJournalDeletePatternExportCall5007E0(pattern string) {
	cpattern := CString(pattern)
	defer C.free(unsafe.Pointer(cpattern))
	C.sub_5007E0(cpattern)
}

func questJournalQualifyExportCall5009B0(name string) uint32 {
	cname := CString(name)
	defer C.free(unsafe.Pointer(cname))
	return uint32(C.sub_5009B0(cname))
}

func questJournalWriteExportCall500A60() int32 {
	return int32(C.sub_500A60())
}

func questJournalReadExportCall500B70() int32 {
	return int32(C.sub_500B70())
}

//export nox_xxx_journalQuestSet_500540
func nox_xxx_journalQuestSet_500540(name *C.char, value C.int32_t) *C.nox_quest_journal_native {
	_, result := questJournalSetResult500540(GoString(name), 0, uint32(value))
	return (*C.nox_quest_journal_native)(unsafe.Pointer(result))
}

//export nox_xxx_scriptGetJournal_5005E0
func nox_xxx_scriptGetJournal_5005E0(name *C.char) *C.char {
	return (*C.char)(unsafe.Pointer(questJournalFind5005E0(GoString(name))))
}

//export nox_xxx_journalQuestSetBool_5006B0
func nox_xxx_journalQuestSetBool_5006B0(name *C.char, value C.int32_t) *C.nox_quest_journal_native {
	_, result := questJournalSetResult500540(GoString(name), 1, uint32(value))
	return (*C.nox_quest_journal_native)(unsafe.Pointer(result))
}

//export sub_500750
func sub_500750(name *C.char) C.int32_t {
	return C.int32_t(QuestJournalGetInt500750(GoString(name)))
}

//export sub_500770
func sub_500770(name *C.char) C.double {
	return C.double(QuestJournalGetFloat500770(GoString(name)))
}

//export sub_500790
func sub_500790(entry *C.nox_quest_journal_native) {
	questJournalDeleteEntry500790((*questJournalEntry)(unsafe.Pointer(entry)))
}

//export sub_5007E0
func sub_5007E0(pattern *C.char) {
	QuestJournalDelete5007E0(GoString(pattern))
}

//export sub_5009B0
func sub_5009B0(name *C.char) C.uint32_t {
	return C.uint32_t(questJournalQualifyNative5009B0(GoString(name)))
}

//export sub_500A60
func sub_500A60() C.int32_t {
	if err := questJournalWriteNative500A60(cryptfile.Global()); err != nil {
		return 0
	}
	return 1
}

//export sub_500B70
func sub_500B70() C.int32_t {
	if err := questJournalReadNative500B70(cryptfile.Global()); err != nil {
		return 0
	}
	return 1
}
