package server

import "github.com/opennox/noxscript/ns/asm"

const (
	objectScriptVariableDescriptor = 0 // GAME.EXE 00507418 and 00507507.
	globalScriptVariableDescriptor = 1 // GAME.EXE 005073D2 and 005074D6.
)

// A variable reference on the operand stack contains the raw storage selector
// followed by the signed word offset. A negative offset with selector zero
// encodes an object variable.
type scriptVariableReference struct {
	globalSelector uint32
	wordOffset     int32
}

func (reference scriptVariableReference) isObjectVariable() bool {
	return reference.globalSelector == 0 && reference.wordOffset < 0
}

func (s *NoxScriptVM) compiledFunctionAt(functionIndex int) *ScriptFunc {
	functions := s.Funcs()
	if functionIndex < 0 || functionIndex >= len(functions) {
		return nil
	}
	return &functions[functionIndex]
}

func (function *ScriptFunc) variableDefinition(variableIndex int) *asm.VarDef {
	if function == nil || variableIndex < 0 || variableIndex >= len(function.Vars) {
		return nil
	}
	return &function.Vars[variableIndex]
}

func (function *ScriptFunc) variableWordAt(wordOffset int) *uint32 {
	if function == nil || wordOffset < 0 || wordOffset >= len(function.Values) {
		return nil
	}
	return &function.Values[wordOffset]
}

func (s *NoxScriptVM) declaredFunctionVariable(functionIndex, variableIndex int) *uint32 {
	function := s.compiledFunctionAt(functionIndex)
	if definition := function.variableDefinition(variableIndex); definition != nil {
		return function.variableWordAt(definition.Offs)
	}
	return nil
}

func (s *NoxScriptVM) GetGlobal(variableIndex int) (uint32, bool) {
	return s.GetFuncVar(globalScriptVariableDescriptor, variableIndex)
}

func (s *NoxScriptVM) SetGlobal(variableIndex int, value uint32) bool {
	return s.SetFuncVar(globalScriptVariableDescriptor, variableIndex, value)
}

func (s *NoxScriptVM) GetFuncVar(functionIndex, variableIndex int) (uint32, bool) {
	word := s.declaredFunctionVariable(functionIndex, variableIndex)
	if word == nil {
		return 0, false
	}
	return *word, true
}

func (s *NoxScriptVM) SetFuncVar(functionIndex, variableIndex int, value uint32) bool {
	word := s.declaredFunctionVariable(functionIndex, variableIndex)
	if word == nil {
		return false
	}
	*word = value
	return true
}

// GAME.EXE 005073AF and 005074B3 select the live descriptor before looking up
// the declaration in its size and word-offset tables at PE32 +0x14 and +0x18.
func (s *NoxScriptVM) scriptVariableDeclaration(functionIndex int, globalSelector uint32, variableIndex int32) (*ScriptFunc, *asm.VarDef) {
	switch {
	case globalSelector != 0:
		functionIndex = globalScriptVariableDescriptor
	case variableIndex < 0:
		functionIndex = objectScriptVariableDescriptor
		variableIndex = -variableIndex
	}
	function := s.compiledFunctionAt(functionIndex)
	return function, function.variableDefinition(int(variableIndex))
}

func scriptObjectVariableWord(trigger *Object, descriptor *ScriptFunc, wordOffset int) *uint32 {
	if descriptor == nil || wordOffset <= -descriptor.VarsSz || wordOffset >= descriptor.VarsSz {
		return nil
	}
	return trigger.ScriptVarPtr(wordOffset)
}

func scriptVariableValue(word *uint32) uint32 {
	if word == nil {
		return 0
	}
	return *word
}

// loadDeclaredScriptVariable_5073AF translates the declaration index before
// reading the value. GAME.EXE PE32 file offset 0x1073AF.
func (s *NoxScriptVM) loadDeclaredScriptVariable_5073AF(functionIndex int, globalSelector uint32, variableIndex int32, trigger *Object) uint32 {
	function, definition := s.scriptVariableDeclaration(functionIndex, globalSelector, variableIndex)
	if definition == nil {
		return 0
	}
	if globalSelector == 0 && variableIndex < 0 {
		return scriptVariableValue(scriptObjectVariableWord(trigger, function, definition.Offs))
	}
	return scriptVariableValue(function.variableWordAt(definition.Offs))
}

// pushDeclaredVariableReference_5074B3 emits the optional array length, raw
// selector and encoded word offset. GAME.EXE PE32 file offset 0x1074B3.
func (s *NoxScriptVM) pushDeclaredVariableReference_5074B3(functionIndex int, globalSelector uint32, variableIndex int32) {
	_, definition := s.scriptVariableDeclaration(functionIndex, globalSelector, variableIndex)
	var wordOffset int32
	if definition != nil {
		length := int32(definition.Size)
		if length > 1 {
			s.PushI32(length)
		}
		wordOffset = int32(definition.Offs)
		if globalSelector == 0 && variableIndex < 0 {
			wordOffset = -wordOffset
		}
	}
	s.PushU32(globalSelector)
	s.PushI32(wordOffset)
}

func (s *NoxScriptVM) popScriptVariableReference() scriptVariableReference {
	wordOffset := s.PopI32()
	return scriptVariableReference{globalSelector: s.PopU32(), wordOffset: wordOffset}
}

func (s *NoxScriptVM) scriptVariableWordInScope(functionIndex int, reference scriptVariableReference, wordOffset int32, trigger *Object) *uint32 {
	if reference.globalSelector != 0 {
		functionIndex = globalScriptVariableDescriptor
	} else if reference.isObjectVariable() {
		descriptor := s.compiledFunctionAt(objectScriptVariableDescriptor)
		return scriptObjectVariableWord(trigger, descriptor, int(wordOffset))
	}
	return s.compiledFunctionAt(functionIndex).variableWordAt(int(wordOffset))
}

// scriptVariableWriteTarget_5077F7 uses the already resolved offset from the
// stack. GAME.EXE 00507853 negates the offset for an object write.
func (s *NoxScriptVM) scriptVariableWriteTarget_5077F7(functionIndex int, reference scriptVariableReference, trigger *Object) *uint32 {
	wordOffset := reference.wordOffset
	if reference.isObjectVariable() {
		wordOffset = -wordOffset
	}
	return s.scriptVariableWordInScope(functionIndex, reference, wordOffset, trigger)
}

// GAME.EXE PE32 0x1077F7 stores integers and string slots. The float branch
// at 0x107865 stores through x87 for local and global variables and copies
// the raw DWORD for object variables. Both paths push the original operand.
func (s *NoxScriptVM) assignClassicVariable_5077F7(op asm.Op, functionIndex int, trigger *Object) {
	value := s.PopU32()
	reference := s.popScriptVariableReference()
	if target := s.scriptVariableWriteTarget_5077F7(functionIndex, reference, trigger); target != nil {
		storedWord := value
		if op == asm.OpStoreFloat && !reference.isObjectVariable() {
			storedWord = scriptFloatLoadWord_50749A(value)
		}
		*target = storedWord
	}
	s.PushU32(value)
}

// GAME.EXE PE32 0x1078E3 starts the integer addition assignment. The other
// integer assignments follow the same operand and variable-reference order.
func (s *NoxScriptVM) updateClassicIntegerVariable_5078E3(op asm.Op, functionIndex int, trigger *Object) {
	right := s.PopI32()
	reference := s.popScriptVariableReference()
	var result int32
	if target := s.scriptVariableWriteTarget_5077F7(functionIndex, reference, trigger); target != nil {
		result = classicScriptIntegerArithmetic_507310(op, int32(*target), right)
		*target = uint32(result)
	}
	s.PushI32(result)
}

// GAME.EXE PE32 0x107986 starts float addition assignment. Push the stored
// binary32 result, as in the other arithmetic assignment opcodes.
func (s *NoxScriptVM) updateClassicFloatVariable_507986(op asm.Op, functionIndex int, trigger *Object) {
	rightWord := s.PopU32()
	reference := s.popScriptVariableReference()
	var result uint32
	if target := s.scriptVariableWriteTarget_5077F7(functionIndex, reference, trigger); target != nil {
		result = scriptFloatArithmeticWord_50758D(op, *target, rightWord)
		*target = result
	}
	s.PushU32(result)
}

// GAME.EXE PE32 0x1079EE appends the suffix and pushes the new string slot.
func (s *NoxScriptVM) appendClassicStringVariable_5079EE(functionIndex int, trigger *Object) {
	suffix := s.PopString()
	reference := s.popScriptVariableReference()
	var result uint32
	if target := s.scriptVariableWriteTarget_5077F7(functionIndex, reference, trigger); target != nil {
		result = s.NewString(s.GetString(*target) + suffix)
		*target = result
	}
	s.PushU32(result)
}

// indexScriptVariable_5087B1 emits the indexed value or reference before
// telling the interpreter whether to continue. The original int read uses
// a strict upper bound, while 00508879 and 00508904 admit the end index.
// GAME.EXE PE32 file offsets 0x1087B1, 0x108879 and 0x108904.
func (s *NoxScriptVM) indexScriptVariable_5087B1(op asm.Op, functionIndex int, trigger *Object) bool {
	arrayIndex := s.PopI32()
	base := s.popScriptVariableReference()
	length := s.PopI32()
	outsideArray := arrayIndex < 0 || arrayIndex > length || (op == asm.OpIndexInt && arrayIndex == length)
	wordOffset := base.wordOffset + arrayIndex
	if base.wordOffset < 0 && (op == asm.OpIndexPtr || base.isObjectVariable()) {
		wordOffset = base.wordOffset - arrayIndex
	}
	if op == asm.OpIndexPtr {
		s.PushU32(base.globalSelector)
		s.PushI32(wordOffset)
	} else {
		value := scriptVariableValue(s.scriptVariableWordInScope(functionIndex, base, wordOffset, trigger))
		if op == asm.OpIndexFloat {
			value = scriptFloatLoadWord_50749A(value)
		}
		s.PushU32(value)
	}
	return !outsideArray
}
