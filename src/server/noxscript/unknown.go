package noxscript

import "github.com/opennox/noxscript/ns/asm"

func init() {
	// GAME.EXE lists these opcode entry points in the table at 0x5C308C.
	Register(asm.BuiltinUnused1f, resolveReservedObjectOperand_5129C0)
	Register(asm.BuiltinUnused20, resolveReservedObjectOperand_5129E0)
	Register(asm.BuiltinUnused50, returnFromReservedCall_513C60)
	Register(asm.BuiltinUnused58, discardReservedOperandPair_513F10)
	Register(asm.BuiltinUnused59, discardReservedOperandPair_513F20)
	Register(asm.BuiltinUnused5a, discardReservedOperandPair_513F30)
	Register(asm.BuiltinUnused5b, discardReservedOperandPair_513F40)
	Register(asm.BuiltinUnused5c, discardReservedOperandPair_513F50)
	Register(asm.BuiltinUnused5d, discardReservedOperandPair_513F60)
	Register(asm.BuiltinUnused5e, storeReservedLocalizedText_513F70)
	Register(asm.BuiltinUnused74, discardReservedOperandPair_514BA0)
	Register(asm.BuiltinUnknownb8, nsObjectHasSubclassBit8_516790)
	Register(asm.BuiltinUnknownb9, nsObjectHasSubclassBit7_516850)
	Register(asm.BuiltinUnknownc4, nsStopScreenFades_516C10)
}

func resolveReservedObjectOperand_5129C0(vm VM) int {
	objectID := int(vm.PopI32())
	vm.NoxScript().Unused1f(objectID)
	return 0
}

func resolveReservedObjectOperand_5129E0(vm VM) int {
	objectID := int(vm.PopI32())
	vm.NoxScript().Unused20(objectID)
	return 0
}

func returnFromReservedCall_513C60(vm VM) int {
	vm.NoxScript().Unused50()
	return 0
}

func discardReservedOperandPair_513F10(vm VM) int {
	secondOperand := int(vm.PopI32())
	firstOperand := int(vm.PopI32())
	vm.NoxScript().Unused58(firstOperand, secondOperand)
	return 0
}

func discardReservedOperandPair_513F20(vm VM) int {
	secondOperand := int(vm.PopI32())
	firstOperand := int(vm.PopI32())
	vm.NoxScript().Unused59(firstOperand, secondOperand)
	return 0
}

func discardReservedOperandPair_513F30(vm VM) int {
	secondOperand := int(vm.PopI32())
	firstOperand := int(vm.PopI32())
	vm.NoxScript().Unused5a(firstOperand, secondOperand)
	return 0
}

func discardReservedOperandPair_513F40(vm VM) int {
	secondOperand := int(vm.PopI32())
	firstOperand := int(vm.PopI32())
	vm.NoxScript().Unused5b(firstOperand, secondOperand)
	return 0
}

func discardReservedOperandPair_513F50(vm VM) int {
	secondOperand := int(vm.PopI32())
	firstOperand := int(vm.PopI32())
	vm.NoxScript().Unused5c(firstOperand, secondOperand)
	return 0
}

func discardReservedOperandPair_513F60(vm VM) int {
	secondOperand := int(vm.PopI32())
	firstOperand := int(vm.PopI32())
	vm.NoxScript().Unused5d(firstOperand, secondOperand)
	return 0
}

func storeReservedLocalizedText_513F70(vm VM) int {
	stringLabel := vm.PopString()
	wideStringIndex := vm.NoxScript().Unused5e(stringLabel)
	vm.PushI32(int32(wideStringIndex))
	return 0
}

func discardReservedOperandPair_514BA0(vm VM) int {
	secondOperand := int(vm.PopI32())
	firstOperand := int(vm.PopI32())
	vm.NoxScript().Unused74(firstOperand, secondOperand)
	return 0
}

func nsObjectHasSubclassBit8_516790(vm VM) int {
	objectID := int(vm.PopI32())
	vm.PushBool(vm.NoxScript().Unknownb8(objectID))
	return 0
}

func nsObjectHasSubclassBit7_516850(vm VM) int {
	objectID := int(vm.PopI32())
	vm.PushBool(vm.NoxScript().Unknownb9(objectID))
	return 0
}

// nsStopScreenFades_516C10 invokes GAME.EXE 0044E040, which stops
// screen fades and clears the blackout. PE32 file offset 0x116C10.
func nsStopScreenFades_516C10(vm VM) int {
	vm.NoxScript().Unknownc4()
	return 0
}
