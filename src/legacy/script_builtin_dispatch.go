package legacy

import (
	"unsafe"

	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server/noxscript"
)

const (
	scriptStringDataBase_973F18  = 0x973F18
	scriptWideStringTable_97A740 = 0x97A740 - scriptStringDataBase_973F18
	scriptWideStringLimit_512E85 = 1024
)

// StoreLegacyScriptString_512E80 retains a UTF-16 string in the script table.
// A full table returns the last index. GAME.EXE PE32 file offset 0x112E80.
func StoreLegacyScriptString_512E80(value string) int {
	stringCount := worldWordStorage.scriptWideStringCount_75AE20
	if int32(stringCount) >= scriptWideStringLimit_512E85 {
		return int(int32(stringCount - 1))
	}
	persistentText, _ := alloc.CString16(value)
	return int(storeScriptWideString(persistentText))
}

func CallScriptBuiltin(opcode asm.Builtin) (int, bool) {
	if opcode < 0 || int(opcode) >= len(noxScriptBuiltins) {
		return 0, false
	}
	builtin := noxScriptBuiltins[opcode]
	if builtin == nil {
		return 0, false
	}
	return builtin(GetServer().NoxScriptC()), true
}

var noxScriptBuiltins = [asm.BuiltinGetScore + 1]noxscript.Builtin{
	asm.BuiltinIsTalking: noxScriptIsTalkingBuiltin5166A0,
	asm.BuiltinIsTrading: noxScriptPlayerIsTradingBuiltin5166E0,
}

func storeScriptWideString(value *uint16) int32 {
	slotIndex := worldWordStorage.scriptWideStringCount_75AE20
	nextSlotIndex := slotIndex
	if int32(slotIndex) < scriptWideStringLimit_512E85 {
		offset := uint32(scriptWideStringTable_97A740) + 4*slotIndex
		slot := memmap.PtrPtr(scriptStringDataBase_973F18, uintptr(offset))
		if unsafe.Sizeof(uintptr(0)) == 4 {
			// Packed C slots may contain uninitialized bytes. Store the native
			// C pointer without shading the old word through a Go barrier.
			*(*uintptr)(unsafe.Pointer(slot)) = uintptr(unsafe.Pointer(value))
		} else {
			// On 64-bit builds this is an initialized Go pointer side slot.
			*slot = unsafe.Pointer(value)
		}
		nextSlotIndex = slotIndex + 1
		worldWordStorage.scriptWideStringCount_75AE20 = nextSlotIndex
	}
	return int32(nextSlotIndex - 1)
}
