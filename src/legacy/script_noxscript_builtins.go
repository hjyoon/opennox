package legacy

/*
#include "defs.h"
int nox_script_RetreatLevel_515DF0();
int nox_script_RetreatLevelGroup_515E50();
int nox_script_SetResumeLevel_515E80();
int nox_script_SetResumeLevelGroup_515EE0();
int sub_512E80(wchar2_t* a1);
*/
import "C"
import (
	"github.com/opennox/noxscript/ns/asm"
)

//export nox_script_shouldReadMoreXxx
func nox_script_shouldReadMoreXxx(builtinWord int32) C.bool {
	return C.bool(hasTrailingBuiltinCallbackOperand_542904(asm.Builtin(builtinWord)))
}

//export nox_script_shouldReadEvenMoreXxx
func nox_script_shouldReadEvenMoreXxx(builtinWord int32) C.bool {
	return C.bool(hasDialogStartCallbackOperand_54297F(asm.Builtin(builtinWord)))
}
