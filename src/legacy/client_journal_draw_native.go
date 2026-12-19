package legacy

/*
#include "client__gui__guijourn.h"
*/
import "C"

//export nox_xxx_cliBuildJournalString_469BC0
func nox_xxx_cliBuildJournalString_469BC0() {
	Nox_xxx_cliBuildJournalString_469BC0()
}

//export nox_xxx_guiDrawJournal_469D40
func nox_xxx_guiDrawJournal_469D40(left, top, scroll C.int) {
	drawClientJournal_469D40(int32(left), int32(top), int32(scroll))
}
