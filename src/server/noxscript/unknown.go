package noxscript

import "github.com/opennox/noxscript/ns/asm"

func init() {
	// GAME.EXE lists these opcode entry points in the table at 0x5C308C.
	Register(asm.BuiltinUnused1f, nsIgnoreObjectArgument_5129C0)
	Register(asm.BuiltinUnused20, nsIgnoreObjectArgument_5129E0)
	Register(asm.BuiltinUnused50, nsNoOp_513C60)
	Register(asm.BuiltinUnused58, nsIgnoreTwoArguments_513F10)
	Register(asm.BuiltinUnused59, nsIgnoreTwoArguments_513F20)
	Register(asm.BuiltinUnused5a, nsIgnoreTwoArguments_513F30)
	Register(asm.BuiltinUnused5b, nsIgnoreTwoArguments_513F40)
	Register(asm.BuiltinUnused5c, nsIgnoreTwoArguments_513F50)
	Register(asm.BuiltinUnused5d, nsIgnoreTwoArguments_513F60)
	Register(asm.BuiltinUnused5e, nsLookupLocalizedString_513F70)
	Register(asm.BuiltinUnused74, nsIgnoreTwoArguments_514BA0)
	Register(asm.BuiltinUnknownb8, nsObjectHasSubclassBit8_516790)
	Register(asm.BuiltinUnknownb9, nsObjectHasSubclassBit7_516850)
	Register(asm.BuiltinUnknownc4, nsStopScreenFades_516C10)
}

func nsIgnoreObjectArgument_5129C0(vm VM) int {
	objectID := int(vm.PopI32())
	vm.NoxScript().Unused1f(objectID)
	return 0
}

func nsIgnoreObjectArgument_5129E0(vm VM) int {
	objectID := int(vm.PopI32())
	vm.NoxScript().Unused20(objectID)
	return 0
}

func nsNoOp_513C60(vm VM) int {
	vm.NoxScript().Unused50()
	return 0
}

func nsIgnoreTwoArguments_513F10(vm VM) int {
	secondArg := int(vm.PopI32())
	firstArg := int(vm.PopI32())
	vm.NoxScript().Unused58(firstArg, secondArg)
	return 0
}

func nsIgnoreTwoArguments_513F20(vm VM) int {
	secondArg := int(vm.PopI32())
	firstArg := int(vm.PopI32())
	vm.NoxScript().Unused59(firstArg, secondArg)
	return 0
}

func nsIgnoreTwoArguments_513F30(vm VM) int {
	secondArg := int(vm.PopI32())
	firstArg := int(vm.PopI32())
	vm.NoxScript().Unused5a(firstArg, secondArg)
	return 0
}

func nsIgnoreTwoArguments_513F40(vm VM) int {
	secondArg := int(vm.PopI32())
	firstArg := int(vm.PopI32())
	vm.NoxScript().Unused5b(firstArg, secondArg)
	return 0
}

func nsIgnoreTwoArguments_513F50(vm VM) int {
	secondArg := int(vm.PopI32())
	firstArg := int(vm.PopI32())
	vm.NoxScript().Unused5c(firstArg, secondArg)
	return 0
}

func nsIgnoreTwoArguments_513F60(vm VM) int {
	secondArg := int(vm.PopI32())
	firstArg := int(vm.PopI32())
	vm.NoxScript().Unused5d(firstArg, secondArg)
	return 0
}

func nsLookupLocalizedString_513F70(vm VM) int {
	stringID := vm.PopString()
	wideStringIndex := vm.NoxScript().Unused5e(stringID)
	vm.PushI32(int32(wideStringIndex))
	return 0
}

func nsIgnoreTwoArguments_514BA0(vm VM) int {
	secondArg := int(vm.PopI32())
	firstArg := int(vm.PopI32())
	vm.NoxScript().Unused74(firstArg, secondArg)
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

func nsStopScreenFades_516C10(vm VM) int {
	vm.NoxScript().Unknownc4()
	return 0
}
