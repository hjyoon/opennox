package legacy

import (
	"encoding/binary"
	"io"
	"math"

	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/internal/binfile"
)

func readScriptWord(file *binfile.File) (uint32, bool) {
	var bytes [4]byte
	n, _ := file.Read(bytes[:])
	return binary.LittleEndian.Uint32(bytes[:]), n == 4
}

func writeScriptWord(file *binfile.File, value uint32) int32 {
	var bytes [4]byte
	binary.LittleEndian.PutUint32(bytes[:], value)
	n, _ := file.Write(bytes[:])
	return int32(n / 4)
}

func readScriptInt32(file *binfile.File) (int32, bool) {
	value, ok := readScriptWord(file)
	return int32(value), ok
}

func relocateScriptCallArgument(file *binfile.File, offset int64, adjustment int32) {
	file.Seek(offset, io.SeekCurrent)
	value := scriptReadIntValue(file)
	file.Seek(-4, io.SeekCurrent)
	writeScriptInt(value+adjustment, file)
}

func relocateScriptBytecode(source, destination *binfile.File, relocate int32) int32 {
	for {
		opcode, ok := readScriptInt32(source)
		if !ok {
			return 0
		}
		switch asm.Op(opcode) {
		case asm.OpLoadVarInt, asm.OpLoadVarFloat, asm.OpLoadVarPtr:
			global := scriptReadIntValue(source)
			index := scriptReadIntValue(source)
			if relocate != 0 && global != 0 && index >= 4 {
				index += int32(legacyWords.scriptMergeFirstGlobalCount_8341E0) - 4
			}
			writeScriptInt(opcode, destination)
			writeScriptInt(global, destination)
			writeScriptInt(index, destination)
		case asm.OpLoadVarString:
			global := scriptReadIntValue(source)
			index := int8(scriptReadIntValue(source))
			if relocate != 0 && global != 0 {
				index += int8(legacyWords.scriptMergeFirstStringCount_8341E4)
			}
			writeScriptInt(opcode, destination)
			writeScriptInt(global, destination)
			writeScriptInt(int32(index), destination)
		case asm.OpPushInt, asm.OpPushString:
			value := int8(scriptReadIntValue(source))
			if asm.Op(opcode) == asm.OpPushString && relocate != 0 {
				value += int8(legacyWords.scriptMergeFirstStringCount_8341E4)
			}
			writeScriptInt(opcode, destination)
			writeScriptInt(int32(value), destination)
		case asm.OpPushFloat:
			value := float32(scriptReadFloatValue(source))
			writeScriptInt(opcode, destination)
			writeScriptFloat(value, destination)
		case asm.OpJump, asm.OpJumpIf, asm.OpJumpIfNot:
			writeScriptInt(opcode, destination)
			value := int8(scriptReadIntValue(source))
			writeScriptInt(int32(value), destination)
		case asm.OpCallBuiltin:
			builtin := scriptReadIntValue(source)
			if relocate != 0 && Nox_script_shouldReadMoreXxx(asm.Builtin(builtin)) {
				adjustment := int32(legacyWords.scriptMergeFirstFunctionCount_8341E8) - 2
				relocateScriptCallArgument(destination, -4, adjustment)
				if Nox_script_shouldReadEvenMoreXxx(asm.Builtin(builtin)) {
					relocateScriptCallArgument(destination, -12, adjustment)
					destination.Seek(8, io.SeekCurrent)
				}
			}
			writeScriptInt(opcode, destination)
			writeScriptInt(builtin, destination)
		case asm.OpCallScript:
			index := scriptReadIntValue(source)
			if relocate != 0 {
				index += int32(legacyWords.scriptMergeFirstFunctionCount_8341E8) - 2
			}
			writeScriptInt(opcode, destination)
			writeScriptInt(index, destination)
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
