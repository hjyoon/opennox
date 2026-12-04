package legacy

/*
#include "client__gui__guiquit.h"
#include "GAME1_1.h"
#include "GAME1_3.h"
#include "GAME3_2.h"
#include "GAME4_1.h"
*/
import "C"
import (
	"unsafe"
)

//export nox_xxx____setargv_4_44B000
func nox_xxx____setargv_4_44B000() {
	MarkWOLConnectionLost_44B000()
}

//export sub_446380
func sub_446380() { FinishShutdown_446380() }

//export sub_445B40
func sub_445B40() int32 { return int32(LoadCoopAutosave_445B40()) }

func quitMenuWindowC() *nox_window { return (*nox_window)(escapeMenuWindow_69DF34.C()) }

func Get_nox_xxx_menuGameOnButton_445840() unsafe.Pointer {
	return C.nox_xxx_menuGameOnButton_445840
}
