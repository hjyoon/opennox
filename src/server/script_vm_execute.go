package server

import (
	"errors"
	"fmt"

	"github.com/opennox/noxscript/ns/asm"
)

func (s *NoxScriptVM) CallFunc(functionName string, arguments []uint32) (uint32, error) {
	_, functionIndex := s.FuncByName(functionName)
	if functionIndex < 0 {
		return 0, fmt.Errorf("function %q not found", functionName)
	}
	return s.CallFuncInd(functionIndex, arguments)
}

// CallFuncInd calls a compiled function with explicitly ordered arguments and
// takes its result off the VM stack before returning to Go.
func (s *NoxScriptVM) CallFuncInd(functionIndex int, arguments []uint32) (uint32, error) {
	functions := s.Funcs()
	if functionIndex < 0 || functionIndex >= len(functions) {
		return 0, errors.New("function not found")
	}
	function := &functions[functionIndex]
	argumentCount := function.FuncDef.Args
	if len(arguments) != argumentCount {
		return 0, fmt.Errorf("function %q expects %d arguments, but got %d", function.Name(), argumentCount, len(arguments))
	}
	if argumentCount > len(function.Values) {
		return 0, fmt.Errorf("function %q has no storage for %d arguments", function.Name(), argumentCount)
	}
	copy(function.Args(), arguments)
	callerDepth := s.OperandStackDepth()
	s.vm.caller = nil
	s.vm.trigger = nil
	if err := s.executeClassicFunction_507310(functionIndex, function, nil, nil); err != nil {
		return 0, err
	}
	if s.OperandStackDepth() == callerDepth {
		return 0, nil
	}
	resultWord := s.PopU32()
	s.vm.operandWords_979740 = s.vm.operandWords_979740[:callerDepth]
	return resultWord, nil
}

// CallByIndex consumes arguments from the VM stack in pop order and leaves
// the script result there. GAME.EXE 00507310, PE32 file offset 0x107310.
func (s *NoxScriptVM) CallByIndex(functionIndex int, caller, trigger *Object) (gerr error) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(error); ok {
				gerr = e
			} else {
				gerr = fmt.Errorf("panic: %v", r)
			}
			ScriptLog.Println("ERROR:", gerr)
		}
	}()
	if cb, ok := s.virtual.funcs[functionIndex]; ok && cb.Fnc != nil {
		s.vm.caller = caller
		s.vm.trigger = trigger
		return cb.Fnc()
	}
	functions := s.Funcs()
	if len(functions) == 0 {
		return errors.New("no map script functions")
	}
	if functionIndex < 0 || functionIndex >= len(functions) {
		return fmt.Errorf("invalid function index: %d (%x)", functionIndex, functionIndex)
	}
	function := &functions[functionIndex]
	s.vm.caller = caller
	s.vm.trigger = trigger

	argumentSlots := function.Args()
	for i := range argumentSlots {
		argumentSlots[i] = s.PopU32()
	}
	return s.executeClassicFunction_507310(functionIndex, function, caller, trigger)
}

func (s *NoxScriptVM) executeClassicFunction_507310(functionIndex int, function *ScriptFunc, caller, trigger *Object) (runErr error) {
	callerDepth := s.OperandStackDepth() // Saved after argument pops at GAME.EXE 00507381.
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(error); ok {
				runErr = e
			} else {
				runErr = fmt.Errorf("panic: %v", r)
			}
			ScriptLog.Println("ERROR:", runErr)
		}
		if runErr != nil {
			s.vm.operandWords_979740 = s.vm.operandWords_979740[:callerDepth]
		}
	}()

	remainingCode := function.Code // GAME.EXE 00507385 saves the initial instruction pointer.
	readInstructionWord := func() uint32 {
		word := remainingCode[0]
		remainingCode = remainingCode[1:]
		return word
	}
	readInt := func() int32 {
		return int32(readInstructionWord())
	}
scriptInstructions:
	for {
		op := asm.Op(readInstructionWord())
		switch op {
		case asm.OpLoadVarInt, asm.OpLoadVarString, asm.OpLoadVarFloat:
			globalSelector := readInstructionWord()
			variableIndex := readInt()
			word := s.loadDeclaredScriptVariable_5073AF(functionIndex, globalSelector, variableIndex, trigger)
			if op == asm.OpLoadVarFloat {
				word = scriptFloatLoadWord_50749A(word)
			}
			s.PushU32(word)
			continue
		case asm.OpLoadVarPtr:
			globalSelector := readInstructionWord()
			variableIndex := readInt()
			s.pushDeclaredVariableReference_5074B3(functionIndex, globalSelector, variableIndex)
			continue
		case asm.OpPushInt, asm.OpPushString:
			v := readInt()
			s.PushI32(v)
			continue
		case asm.OpPushFloat: // GAME.EXE 00507551 loads and stores the immediate through x87.
			s.PushU32(scriptFloatLoadWord_50749A(readInstructionWord()))
			continue
		case asm.OpIntAdd, asm.OpIntSub, asm.OpIntMul, asm.OpIntDiv, asm.OpIntMod,
			asm.OpIntAnd, asm.OpIntOr, asm.OpIntXOr, asm.OpIntLSh, asm.OpIntRSh:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushI32(classicScriptIntegerArithmetic_507310(op, lhs, rhs))
			continue
		case asm.OpFloatAdd, asm.OpFloatSub, asm.OpFloatMul, asm.OpFloatDiv:
			rightWord := s.PopU32()
			leftWord := s.PopU32()
			s.PushU32(scriptFloatArithmeticWord_50758D(op, leftWord, rightWord))
			continue
		case asm.OpJump:
			instructionIndex := readInt()
			remainingCode = function.Code[instructionIndex:]
			continue
		case asm.OpJumpIf:
			instructionIndex := readInt()
			if s.PopBool() {
				remainingCode = function.Code[instructionIndex:]
			}
			continue
		case asm.OpJumpIfNot:
			instructionIndex := readInt()
			if !s.PopBool() {
				remainingCode = function.Code[instructionIndex:]
			}
			continue
		case asm.OpStoreInt, asm.OpStoreString:
			value := s.PopU32()
			reference := s.popScriptVariableReference()
			if target := s.scriptVariableWriteTarget_5077F7(functionIndex, reference, trigger); target != nil {
				*target = value
			}
			s.PushU32(value)
			continue
		case asm.OpStoreFloat:
			value := s.PopU32()
			reference := s.popScriptVariableReference()
			if target := s.scriptVariableWriteTarget_5077F7(functionIndex, reference, trigger); target != nil {
				if reference.isObjectVariable() {
					*target = value // 005078D4 copies the DWORD in the object branch.
				} else {
					*target = scriptFloatLoadWord_50749A(value) // 0050788D and 005078B0 store through x87.
				}
			}
			s.PushU32(value)
			continue
		case asm.OpStoreIntMul, asm.OpStoreIntDiv, asm.OpStoreIntAdd, asm.OpStoreIntSub, asm.OpStoreIntMod,
			asm.OpStoreIntLSh, asm.OpStoreIntRSh, asm.OpStoreIntAnd, asm.OpStoreIntOr, asm.OpStoreIntXOr:
			rhs := s.PopI32()
			reference := s.popScriptVariableReference()
			target := s.scriptVariableWriteTarget_5077F7(functionIndex, reference, trigger)
			if target != nil {
				lhs := classicScriptIntegerArithmetic_507310(op, int32(*target), rhs)
				*target = uint32(lhs)
				s.PushI32(lhs)
			} else {
				s.PushI32(0)
			}
			continue
		case asm.OpStoreFloatMul, asm.OpStoreFloatDiv, asm.OpStoreFloatAdd, asm.OpStoreFloatSub:
			rightWord := s.PopU32()
			reference := s.popScriptVariableReference()
			target := s.scriptVariableWriteTarget_5077F7(functionIndex, reference, trigger)
			if target != nil {
				*target = scriptFloatArithmeticWord_50758D(op, *target, rightWord)
				s.PushU32(*target)
			} else {
				s.PushU32(0)
			}
			continue
		case asm.OpStoreStringAdd: // GAME.EXE 005079EE.
			suffix := s.PopString()
			reference := s.popScriptVariableReference()
			target := s.scriptVariableWriteTarget_5077F7(functionIndex, reference, trigger)
			if target != nil {
				*target = s.NewString(s.GetString(*target) + suffix)
				s.PushU32(*target)
			} else {
				s.PushU32(0)
			}
			continue
		case asm.OpIntEq:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushBool(lhs == rhs)
			continue
		case asm.OpFloatEq, asm.OpFloatLt, asm.OpFloatGt, asm.OpFloatLte, asm.OpFloatGte, asm.OpFloatNeq:
			rightWord := s.PopU32()
			leftWord := s.PopU32()
			s.PushBool(compareScriptFloatWords_5082AC(op, leftWord, rightWord))
			continue
		case asm.OpStringEq: // GAME.EXE 005082E4 compares NUL-terminated bytes.
			right := s.PopString()
			left := s.PopString()
			s.PushBool(left == right)
			continue
		case asm.OpIntLt:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushBool(lhs < rhs)
			continue
		case asm.OpStringLt: // GAME.EXE 005083AE.
			right := s.PopString()
			left := s.PopString()
			s.PushBool(left < right)
			continue
		case asm.OpIntGt:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushBool(lhs > rhs)
			continue
		case asm.OpStringGt: // GAME.EXE 00508478.
			right := s.PopString()
			left := s.PopString()
			s.PushBool(left > right)
			continue
		case asm.OpIntLte:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushBool(lhs <= rhs)
			continue
		case asm.OpStringLte: // GAME.EXE 00508542.
			right := s.PopString()
			left := s.PopString()
			s.PushBool(left <= right)
			continue
		case asm.OpIntGte:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushBool(lhs >= rhs)
			continue
		case asm.OpStringGte: // GAME.EXE 0050860C.
			right := s.PopString()
			left := s.PopString()
			s.PushBool(left >= right)
			continue
		case asm.OpIntNeq:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushBool(lhs != rhs)
			continue
		case asm.OpStringNeq: // GAME.EXE 005086D6.
			right := s.PopString()
			left := s.PopString()
			s.PushBool(left != right)
			continue
		case asm.OpBoolAnd:
			rhs := s.PopBool()
			lhs := s.PopBool()
			s.PushBool(lhs && rhs)
			continue
		case asm.OpBoolOr:
			rhs := s.PopBool()
			lhs := s.PopBool()
			s.PushBool(lhs || rhs)
			continue
		case asm.OpBoolNot:
			x := s.PopBool()
			s.PushBool(!x)
			continue
		case asm.OpIntNot:
			x := s.PopI32()
			s.PushI32(^x)
			continue
		case asm.OpIntNeg:
			x := s.PopI32()
			s.PushI32(-x)
			continue
		case asm.OpFloatNeg: // GAME.EXE 005089A2 executes FLD/FCHS/FSTP.
			word := scriptFloatLoadWord_50749A(s.PopU32())
			s.PushU32(word ^ 0x80000000)
			continue
		case asm.OpIndexInt, asm.OpIndexFloat, asm.OpIndexPtr:
			if !s.indexScriptVariable_5087B1(op, functionIndex, trigger) {
				break scriptInstructions
			}
			continue
		case asm.OpCallBuiltin:
			builtinIndex := asm.Builtin(readInt())
			if err := s.callQualifiedBuiltin_508B70(function, builtinIndex); err != nil {
				if errors.Is(err, ErrStopClassicScript) {
					break scriptInstructions
				}
				return fmt.Errorf("in %q: %w", function.Name(), err)
			}
		case asm.OpCallScript:
			calleeIndex := int(readInt())
			if err := s.CallByIndex(calleeIndex, caller, trigger); err != nil {
				return fmt.Errorf("in %q: %w", function.Name(), err)
			}
		case asm.OpStringAdd: // GAME.EXE 005075BD.
			right := s.PopString()
			left := s.PopString()
			s.PushString(left + right)
		default:
			break scriptInstructions
		}
	}
	// 0050882B reloads the current function table before reading the return count.
	returnWordCount := 0
	if liveFunctions := s.Funcs(); functionIndex < len(liveFunctions) {
		returnWordCount = liveFunctions[functionIndex].Return
	}
	s.restoreCallerOperands_50882B(callerDepth, returnWordCount)
	return nil
}
