package legacy

import (
	"unicode/utf16"
	"unsafe"

	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server/noxscript"
)

const scriptWideStringTableOffset_97A740 = 26664 // GAME.EXE 0x512E90 writes four-byte pointer slots here.

func StoreLegacyScriptString_512E80(value string) int {
	words := utf16.Encode([]rune(value))
	stringBuffer, _ := alloc.Make([]uint16{}, len(words)+1)
	copy(stringBuffer, words)
	return int(storeScriptWideString(&stringBuffer[0]))
}

func CallScriptBuiltin(fi asm.Builtin) (int, bool) {
	if fi < 0 || int(fi) >= len(noxScriptBuiltins) {
		return 0, false
	}
	fnc := noxScriptBuiltins[fi]
	if fnc == nil {
		return 0, false
	}
	res := fnc(GetServer().NoxScriptC())
	return res, true
}

var noxScriptBuiltins = [asm.BuiltinGetScore + 1]noxscript.Builtin{
	asm.BuiltinIsTalking: noxScriptIsTalkingBuiltin5166A0,
	asm.BuiltinIsTrading: noxScriptPlayerIsTradingBuiltin5166E0,
}

func storeScriptWideString(value *uint16) int32 {
	count := uint32(worldWordStorage.scriptWideStringCount_75AE20)
	result := count
	if int32(count) < 1024 {
		offset := uint32(scriptWideStringTableOffset_97A740) + 4*count
		slot := memmap.PtrPtr(0x973F18, uintptr(offset))
		if unsafe.Sizeof(uintptr(0)) == 4 {
			// Packed C slots may contain uninitialized bytes. Store the native
			// C pointer without shading the old word through a Go barrier.
			*(*uintptr)(unsafe.Pointer(slot)) = uintptr(unsafe.Pointer(value))
		} else {
			// On 64-bit builds this is an initialized Go pointer side slot.
			*slot = unsafe.Pointer(value)
		}
		result = count + 1
		worldWordStorage.scriptWideStringCount_75AE20 = uint32(result)
	}
	return int32(result - 1)
}
