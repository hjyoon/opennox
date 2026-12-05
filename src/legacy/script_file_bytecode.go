package legacy

import (
	"encoding/binary"
	"io"
	"math"

	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/internal/binfile"
)

const (
	compiledScriptWordBytes          = 4 // GAME.EXE 00542B70 reads one DWORD.
	sharedScriptGlobalSlots_5423C4   = 4 // The first four global indices keep their positions.
	sharedScriptFunctionSlots_542961 = 2 // The two GLOBAL functions are shared by the inputs.
)

func readScriptWord(file *binfile.File) (uint32, bool) {
	var word [compiledScriptWordBytes]byte
	n, _ := file.Read(word[:])
	return binary.LittleEndian.Uint32(word[:]), n == len(word)
}

func writeScriptWord(file *binfile.File, value uint32) int32 {
	var word [compiledScriptWordBytes]byte
	binary.LittleEndian.PutUint32(word[:], value)
	n, _ := file.Write(word[:])
	return int32(n / len(word))
}

func readScriptInt32(file *binfile.File) (int32, bool) {
	value, ok := readScriptWord(file)
	return int32(value), ok
}

func hasTrailingBuiltinCallbackOperand_542904(builtin asm.Builtin) bool {
	return Nox_script_shouldReadMoreXxx(builtin)
}

func hasDialogStartCallbackOperand_54297F(builtin asm.Builtin) bool {
	return Nox_script_shouldReadEvenMoreXxx(builtin)
}

func relocateBuiltinCallbackOperand_542932(destination *binfile.File, operandOffset int64, functionIndexDelta int32) {
	destination.Seek(operandOffset, io.SeekCurrent)
	functionIndex := scriptReadIntValue(destination)
	destination.Seek(-compiledScriptWordBytes, io.SeekCurrent)
	writeScriptInt(functionIndex+functionIndexDelta, destination)
}

// relocateScriptBytecode_542380 copies a function's instructions and offsets indices for the second input of a merge.
func relocateScriptBytecode_542380(source, destination *binfile.File, relocateIndices int32) int32 {
	for {
		opcode, ok := readScriptInt32(source)
		if !ok {
			return 0
		}
		switch asm.Op(opcode) {
		case asm.OpLoadVarInt, asm.OpLoadVarFloat, asm.OpLoadVarPtr:
			globalScopeWord := scriptReadIntValue(source)
			symbolIndex := scriptReadIntValue(source)
			if relocateIndices != 0 && globalScopeWord != 0 && symbolIndex >= sharedScriptGlobalSlots_5423C4 {
				symbolIndex += int32(legacyWords.scriptMergeFirstGlobalCount_8341E0) - sharedScriptGlobalSlots_5423C4
			}
			writeScriptInt(opcode, destination)
			writeScriptInt(globalScopeWord, destination)
			writeScriptInt(symbolIndex, destination)
		case asm.OpLoadVarString:
			globalScopeWord := scriptReadIntValue(source)
			stringIndex := int8(scriptReadIntValue(source))
			if relocateIndices != 0 && globalScopeWord != 0 {
				stringIndex += int8(legacyWords.scriptMergeFirstStringCount_8341E4)
			}
			writeScriptInt(opcode, destination)
			writeScriptInt(globalScopeWord, destination)
			writeScriptInt(int32(stringIndex), destination)
		case asm.OpPushInt, asm.OpPushString:
			immediate := int8(scriptReadIntValue(source))
			if asm.Op(opcode) == asm.OpPushString && relocateIndices != 0 {
				immediate += int8(legacyWords.scriptMergeFirstStringCount_8341E4)
			}
			writeScriptInt(opcode, destination)
			writeScriptInt(int32(immediate), destination)
		case asm.OpPushFloat:
			value := float32(scriptReadFloatValue(source))
			writeScriptInt(opcode, destination)
			writeScriptFloat(value, destination)
		case asm.OpJump, asm.OpJumpIf, asm.OpJumpIfNot:
			writeScriptInt(opcode, destination)
			jumpTarget := int8(scriptReadIntValue(source))
			writeScriptInt(int32(jumpTarget), destination)
		case asm.OpCallBuiltin:
			builtinWord := scriptReadIntValue(source)
			builtin := asm.Builtin(builtinWord)
			if relocateIndices != 0 && hasTrailingBuiltinCallbackOperand_542904(builtin) {
				functionIndexDelta := int32(legacyWords.scriptMergeFirstFunctionCount_8341E8) - sharedScriptFunctionSlots_542961
				relocateBuiltinCallbackOperand_542932(destination, -compiledScriptWordBytes, functionIndexDelta)
				if hasDialogStartCallbackOperand_54297F(builtin) {
					// GAME.EXE 00542988 rewrites the earlier operand, then 005429CC returns to the call site.
					relocateBuiltinCallbackOperand_542932(destination, -3*compiledScriptWordBytes, functionIndexDelta)
					destination.Seek(2*compiledScriptWordBytes, io.SeekCurrent)
				}
			}
			writeScriptInt(opcode, destination)
			writeScriptInt(builtinWord, destination)
		case asm.OpCallScript:
			functionIndex := scriptReadIntValue(source)
			if relocateIndices != 0 {
				functionIndex += int32(legacyWords.scriptMergeFirstFunctionCount_8341E8) - sharedScriptFunctionSlots_542961
			}
			writeScriptInt(opcode, destination)
			writeScriptInt(functionIndex, destination)
		case asm.OpReturn:
			return writeScriptInt(opcode, destination)
		default:
			if opcode < int32(asm.OpIntAdd) || opcode > int32(asm.OpStringAdd) {
				return opcode
			}
			writeScriptInt(opcode, destination)
		}
	}
}

func scriptReadIntValue(file *binfile.File) int32 {
	value, _ := readScriptInt32(file)
	return value
}

func scriptReadFloatValue(file *binfile.File) float64 {
	bits, _ := readScriptWord(file)
	return float64(math.Float32frombits(bits))
}

func writeScriptInt(value int32, file *binfile.File) int32 {
	return writeScriptWord(file, uint32(value))
}

func writeScriptFloat(value float32, file *binfile.File) int32 {
	return writeScriptWord(file, math.Float32bits(value))
}
