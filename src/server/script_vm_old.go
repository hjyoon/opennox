package server

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"io"
	"math"
	"strings"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/script"
	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/asm"
	ns4 "github.com/opennox/noxscript/ns/v4"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/internal/noxscriptqueue"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// ScriptFunc holds a compiled function from the GAME.EXE table at 0075AE28.
// Each PE32 descriptor is 0x30 bytes. Name is at +0x00, return count at +0x04,
// argument count at +0x08, and code at +0x20.
type ScriptFunc struct {
	asm.FuncDef
	Values []uint32 // PE32 +0x1C points to this function's argument and local words.
}

func (s *ScriptFunc) Name() string {
	return s.FuncDef.Name
}

func (s *ScriptFunc) Args() []uint32 {
	argumentCount := s.FuncDef.Args
	if argumentCount == 0 {
		return nil
	}
	return s.Values[:argumentCount]
}

func (s *ScriptFunc) Locals() []uint32 {
	argumentCount := s.FuncDef.Args
	if argumentCount >= len(s.Values) {
		return nil
	}
	return s.Values[argumentCount:]
}

func (s *ScriptFunc) AllLocals() []uint32 {
	return s.Values
}

type nsCallback struct {
	Name string
	Fnc  func() error
}

// GAME.EXE 005025A0 queues three PE32 pointers in records of 12 bytes.
type noxScriptCallback struct {
	Block   *ScriptCallback // PE32 +0x00, first entry at 0075AC00.
	Caller  *Object         // PE32 +0x04, first entry at 0075AC04.
	Trigger *Object         // PE32 +0x08, first entry at 0075AC08.
}

const (
	noxScriptCallbackQueueCap     = noxscriptqueue.Capacity
	scriptCallbackDisabled        = 0x1 // GAME.EXE 005024A0 skips a disabled callback.
	scriptCallbackOneShot         = 0x2 // GAME.EXE 005024B4 disables the callback before running it.
	scriptOperandWordLimit_507235 = 1024
)

// ErrStopClassicScript is the builtin status 1 at GAME.EXE 005089E2.
var ErrStopClassicScript = errors.New("noxscript: exit")

type NoxScriptVM struct {
	s  *Server
	vm struct {
		strings             []string
		stringsBase         int
		funcs               []ScriptFunc        // GAME.EXE descriptor table at 0075AE28, count at 0075AE2C.
		operandWords_979740 []uint32            // Length is the GAME.EXE operand count at 0075AE40.
		dpos                image.Point         // GAME.EXE 009795D8 (X) and 009795DC (Y).
		nameSuffix          string              // GAME.EXE 009795E0. Appended to builtin names at 005134C9.
		caller              *Object             // GAME.EXE 00979720. Read at 00511B6D for handle -1.
		trigger             *Object             // GAME.EXE 00979724. Read at 00511B8E for handle -2.
		callbacks           []noxScriptCallback // GAME.EXE queue at 0075AC00 with count at 0075AD80.
	}
	timers  script.Timers
	virtual struct {
		last   int
		funcs  map[int]nsCallback
		byAddr map[uintptr]int
		byName map[string]int
	}
	panic noxScriptPanic

	CallBuiltinNative func(fi asm.Builtin) error
}

func (s *NoxScriptVM) Init(srv *Server) {
	s.s = srv
	s.resetVirtualFuncs()
}

func (s *NoxScriptVM) Reset() {
	for i := range s.vm.strings {
		s.vm.strings[i] = ""
	}
	s.vm.strings = s.vm.strings[:0]
	s.vm.stringsBase = 0
	s.vm.funcs = nil
}

func (s *NoxScriptVM) resetVirtualFuncs() {
	s.virtual.last = math.MaxInt32
	s.virtual.funcs = make(map[int]nsCallback)
	s.virtual.byAddr = make(map[uintptr]int)
	s.virtual.byName = make(map[string]int)
}

func (s *NoxScriptVM) FuncsCnt() int {
	return len(s.vm.funcs)
}

func (s *NoxScriptVM) Funcs() []ScriptFunc {
	return s.vm.funcs
}

func (s *NoxScriptVM) FuncByPref(name string) (*ScriptFunc, int) {
	scripts := s.Funcs()
	for i := range scripts {
		sc := &scripts[i]
		if strings.HasPrefix(sc.Name(), name) {
			return sc, i
		}
	}
	return nil, -1
}

// FuncByName finds the first case-sensitive match in the compiled table.
// GAME.EXE 005071D0, PE32 file offset 0x1071D0.
func (s *NoxScriptVM) FuncByName(functionName string) (*ScriptFunc, int) {
	functions := s.Funcs()
	for functionIndex := range functions {
		function := &functions[functionIndex]
		if function.Name() == functionName {
			return function, functionIndex
		}
	}
	return nil, -1
}

func (s *NoxScriptVM) ResetBuiltin() {
	s.vm.dpos = image.Point{}
	s.vm.nameSuffix = ""
}

func (s *NoxScriptVM) NameSuff() string {
	return s.vm.nameSuffix
}

func (s *NoxScriptVM) DPos() image.Point {
	return s.vm.dpos
}

func (s *NoxScriptVM) DPosf() types.Pointf {
	return types.Point2f(s.vm.dpos)
}

func (s *NoxScriptVM) AsValue(val any) uint32 {
	switch val := val.(type) {
	case nil:
		return 0
	case bool:
		if val {
			return 1
		}
		return 0
	case int:
		return uint32(int32(val))
	case int32:
		return uint32(val)
	case uint32:
		return val
	case float32:
		return math.Float32bits(val)
	case ns4.Handle:
		return uint32(val.ScriptID())
	}
	panic(fmt.Errorf("unsupported type: %T", val))
}

func (s *NoxScriptVM) AsFuncIndex(defname string, fnc ns4.Func) int {
	switch fnc := fnc.(type) {
	case nil:
		return -1
	case int:
		if fnc < 0 || fnc >= s.FuncsCnt() {
			return -1
		}
		return fnc
	case string:
		return s.ScriptIndexByName(fnc)
	case func():
		addr := interfaceAddr(fnc)
		ind, ok := s.virtual.byAddr[addr]
		if ok {
			return ind
		}
		ind = s.addVirtual(defname, func() (gerr error) {
			defer func() {
				if r := recover(); r != nil {
					if e, ok := r.(error); ok {
						gerr = e
					} else {
						gerr = fmt.Errorf("panic in %s: %v", defname, r)
					}
				}
			}()
			fnc()
			return nil
		})
		s.virtual.byAddr[addr] = ind
		return ind
	default:
		panic(fmt.Errorf("unsupported function type: %T", fnc))
	}
}

// addVirtual assigns a virtual function index for NoxScript.
func (s *NoxScriptVM) addVirtual(name string, fnc func() error) int {
	// Are we conflicting with the original NoxScript func indexes?
	if s.virtual.last-1 <= s.FuncsCnt() {
		panic("no more space for virtual script func handles")
	}
	id := s.virtual.last
	s.virtual.last--
	cb := nsCallback{Name: name, Fnc: fnc}
	s.virtual.funcs[id] = cb
	return id
}

// ScriptIndexByName looks up NoxScript function ID (handle).
// It returns -1 if the function was not found.
//
// Originally only compiled NoxScript from the map was considered,
// in which case returned handle is just an index into the functions slice.
//
// Since new runtimes were introduced, this function will now return "virtual"
// function indexes, which are set really large to avoid collisions, for functions
// from the new runtimes. CallByIndex and ScriptCallback will recognize them later.
func (s *NoxScriptVM) ScriptIndexByName(name string) int {
	if ind, ok := s.virtual.byName[name]; ok {
		return ind
	}
	// Prefer map scripts from new script runtimes.
	for _, vm := range s.s.VMs.VMs {
		fnc, err := script.GetVMSymbol[func()](vm, name)
		if err != nil {
			// Pretend we found it, but return an error on all calls instead.
			ind := s.addVirtual(name, func() error {
				return err
			})
			s.virtual.byName[name] = ind
			return ind
		}
		if fnc != nil {
			// Found, returning virtual handle.
			ind := s.addVirtual(name, func() error {
				fnc()
				return nil
			})
			s.virtual.byName[name] = ind
			return ind
		}
	}
	_, functionIndex := s.FuncByName(name)
	return functionIndex
}

func (s *NoxScriptVM) ScriptNameByIndex(h int) string {
	if cb, ok := s.virtual.funcs[h]; ok {
		return cb.Name
	}
	return s.Funcs()[h].Name()
}

func (s *NoxScriptVM) Caller() *Object {
	return s.vm.caller
}

func (s *NoxScriptVM) Trigger() *Object {
	return s.vm.trigger
}

// resetCallbackOperands_502520 resets the count and keeps the operand slots.
// GAME.EXE PE32 file offset 0x102520.
func (s *NoxScriptVM) resetCallbackOperands_502520() {
	s.vm.operandWords_979740 = s.vm.operandWords_979740[:0]
}

// OperandStackDepth reports the active DWORD count at GAME.EXE 0075AE40.
func (s *NoxScriptVM) OperandStackDepth() int {
	return len(s.vm.operandWords_979740)
}

// restoreCallerOperands_50882B preserves the top result word when completing
// a returning function. GAME.EXE PE32 file offset 0x10882B.
func (s *NoxScriptVM) restoreCallerOperands_50882B(callerDepth, returnWordCount int) {
	depth := s.OperandStackDepth()
	if depth == callerDepth+returnWordCount {
		return
	}
	var returnWord uint32
	if returnWordCount != 0 && depth != 0 {
		returnWord = s.PopU32()
	}
	s.vm.operandWords_979740 = s.vm.operandWords_979740[:callerDepth]
	if returnWordCount != 0 {
		s.PushU32(returnWord)
	}
}

func (s *NoxScriptVM) stackAt(wordIndex int) uint32 {
	if wordIndex < 0 || wordIndex >= s.OperandStackDepth() {
		return 0
	}
	return s.vm.operandWords_979740[wordIndex]
}

// PushU32 pushes a DWORD if a PE32 operand slot is available.
// GAME.EXE 00507230, PE32 file offset 0x107230.
func (s *NoxScriptVM) PushU32(word uint32) {
	if s.OperandStackDepth() < scriptOperandWordLimit_507235 {
		s.vm.operandWords_979740 = append(s.vm.operandWords_979740, word)
	}
}

func (s *NoxScriptVM) PushI32(value int32) {
	s.PushU32(uint32(value))
}

func (s *NoxScriptVM) PushF32(value float32) {
	s.PushU32(math.Float32bits(value))
}

func (s *NoxScriptVM) PushBool(value bool) {
	if value {
		s.PushU32(1)
	} else {
		s.PushU32(0)
	}
}

func (s *NoxScriptVM) NewString(str string) uint32 {
	i := len(s.vm.strings)
	s.vm.strings = append(s.vm.strings, str)
	return uint32(i)
}

func (s *NoxScriptVM) PushString(str string) {
	s.PushU32(s.NewString(str))
}

func (s *NoxScriptVM) PopI32() int32 {
	return int32(s.PopU32())
}

// PopU32 pops a DWORD. At depth zero GAME.EXE 00507250 reads slot zero
// without changing the count. PE32 file offset 0x107250.
func (s *NoxScriptVM) PopU32() uint32 {
	if depth := s.OperandStackDepth(); depth != 0 {
		word := s.vm.operandWords_979740[depth-1]
		s.vm.operandWords_979740 = s.vm.operandWords_979740[:depth-1]
		return word
	}
	if cap(s.vm.operandWords_979740) != 0 {
		return s.vm.operandWords_979740[:1][0]
	}
	return 0
}

func (s *NoxScriptVM) PopF32() float32 {
	return math.Float32frombits(s.PopU32())
}

func (s *NoxScriptVM) PopBool() bool {
	return s.PopU32() != 0
}

func (s *NoxScriptVM) LookupString(i uint32) (string, bool) {
	if i < 0 || i >= uint32(len(s.vm.strings)) {
		return "", false
	}
	return s.vm.strings[i], true
}

func (s *NoxScriptVM) GetString(i uint32) string {
	v, _ := s.LookupString(i)
	return v
}

func (s *NoxScriptVM) PopString() string {
	return s.GetString(s.PopU32())
}

func (s *NoxScriptVM) PopPoint() image.Point {
	y := s.PopI32()
	x := s.PopI32()
	return image.Point{X: int(x), Y: int(y)}
}

func (s *NoxScriptVM) PopPointf() types.Pointf {
	y := s.PopF32()
	x := s.PopF32()
	return types.Pointf{X: x, Y: y}
}

func (s *NoxScriptVM) PushHandleNS(obj ns4.Handle) {
	if obj == nil {
		s.PushI32(0)
	} else {
		s.PushI32(int32(obj.ScriptID()))
	}
}

func (s *NoxScriptVM) PopWaypointNS() ns4.WaypointObj {
	wp := s.s.WPs.ByInd(int(s.PopI32()))
	if wp == nil {
		return nil
	}
	return wp
}

func (s *NoxScriptVM) PopGroup() *MapGroup {
	return s.s.MapGroups.GroupByIndex_57C0A0(int(s.PopI32()))
}

func (s *NoxScriptVM) PopWpGroupNS() ns4.WaypointGroupObj {
	g := s.PopGroup()
	if g == nil || s.s.MapGroups.MapGroupType(g) != MapGroupWaypoints {
		return nil
	}
	return nsWpGroup{s.s, g}
}

func (s *NoxScriptVM) queueScriptCallback_5025A0(callback *ScriptCallback, caller, trigger *Object) {
	s.vm.callbacks = noxscriptqueue.Append(s.vm.callbacks, noxScriptCallback{
		Block: callback, Caller: caller, Trigger: trigger,
	})
}

func (s *NoxScriptVM) resetCallbackStrings() {
	base := s.vm.stringsBase
	if base > len(s.vm.strings) {
		base = len(s.vm.strings)
	}
	clear(s.vm.strings[base:])
	s.vm.strings = s.vm.strings[:base]
}

func (s *NoxScriptVM) removeScriptCallback_5025E0(callback *ScriptCallback, caller, trigger *Object) {
	s.vm.callbacks = noxscriptqueue.Remove(s.vm.callbacks, noxScriptCallback{
		Block: callback, Caller: caller, Trigger: trigger,
	})
}

func (s *NoxScriptVM) OnEvent(event script.EventType) {
	scripts := s.Funcs()
	for i := range scripts {
		sc := &scripts[i]
		name := sc.Name()
		if strings.HasPrefix(name, string(event)) {
			if err := s.CallByIndex(i, nil, nil); err != nil {
				ScriptLog.Println(err)
			}
		}
	}
}

// RunFirst initializes the four reserved global words and optionally runs
// the global initializer. GAME.EXE 00507290, PE32 file offset 0x107290.
func (s *NoxScriptVM) RunFirst(restoringSoloMap bool) {
	s.ResetBuiltin()
	const globalInitializerIndex = 1
	functions := s.Funcs()
	if len(functions) <= globalInitializerIndex || len(functions[globalInitializerIndex].Values) < 4 {
		ScriptLog.Printf("noxscript: no init function")
		return
	}
	globalValues := functions[globalInitializerIndex].Values
	globalValues[0] = ^uint32(1) // TRIGGER, signed handle -2.
	globalValues[1] = ^uint32(0) // CALLER, signed handle -1.
	globalValues[2] = 1          // TRUE.
	globalValues[3] = 0          // FALSE.
	if !restoringSoloMap {
		if err := s.CallByIndex(globalInitializerIndex, nil, nil); err != nil {
			ScriptLog.Println(err)
		}
	}
}

func (s *NoxScriptVM) getFuncVarPtr(fi int, vari int) *uint32 {
	if fi < 0 || vari < 0 {
		return nil
	}
	scripts := s.Funcs()
	if fi >= len(scripts) {
		return nil
	}
	sc := &scripts[fi]
	return s.getFuncVarPtrFor(sc, vari)
}

func (s *NoxScriptVM) getFuncVarPtrFor(sc *ScriptFunc, vari int) *uint32 {
	if sc == nil {
		return nil
	}
	if vari < 0 || vari >= len(sc.Vars) {
		return nil
	}
	off := sc.Vars[vari].Offs
	if off < 0 || off >= len(sc.Values) {
		return nil
	}
	return &sc.Values[off]
}

func (s *NoxScriptVM) GetGlobal(gvar int) (uint32, bool) {
	return s.GetFuncVar(1, gvar)
}

func (s *NoxScriptVM) SetGlobal(gvar int, val uint32) bool {
	return s.SetFuncVar(1, gvar, val)
}

func (s *NoxScriptVM) GetFuncVar(fnc int, vari int) (uint32, bool) {
	ptr := s.getFuncVarPtr(fnc, vari)
	if ptr == nil {
		return 0, false
	}
	return *ptr, true
}

func (s *NoxScriptVM) SetFuncVar(fnc int, vari int, val uint32) bool {
	ptr := s.getFuncVarPtr(fnc, vari)
	if ptr == nil {
		return false
	}
	*ptr = val
	return true
}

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

	scripts := s.Funcs()
	remainingCode := function.Code // GAME.EXE 00507385 saves the initial instruction pointer.
	readInstructionWord := func() uint32 {
		word := remainingCode[0]
		remainingCode = remainingCode[1:]
		return word
	}
	readInt := func() int32 {
		return int32(readInstructionWord())
	}
	readFloat := func() float32 {
		return math.Float32frombits(readInstructionWord())
	}
	// TODO: varOffPtr and varPtr are very similar; maybe they are the same, and it's a bug?
	varOffPtr := func(isGlobal bool, vari int32) *uint32 {
		if isGlobal {
			if len(scripts[1].Vars) != 0 && len(scripts[1].Values) != 0 {
				off := scripts[1].Vars[vari].Offs
				return &scripts[1].Values[off]
			}
		} else if vari < 0 {
			off := scripts[1].Vars[-vari].Offs
			return trigger.ScriptVarPtr(off)
		} else if len(function.Vars) != 0 && len(function.Values) != 0 {
			off := function.Vars[vari].Offs
			return &function.Values[off]
		}
		return nil
	}
	varPtr := func(isGlobal bool, vari int32) *uint32 {
		if isGlobal {
			if len(scripts[1].Values) != 0 {
				return &scripts[1].Values[vari]
			}
		} else if vari < 0 {
			return trigger.ScriptVarPtr(int(-vari))
		} else if len(function.Values) != 0 {
			return &function.Values[vari]
		}
		return nil
	}
	varIndPtr := func(isGlobal bool, vari int32, i int32) *uint32 {
		if isGlobal {
			if len(scripts[1].Values) != 0 {
				return &scripts[1].Values[vari+i]
			}
		} else if vari < 0 {
			return trigger.ScriptVarPtr(int(vari - i))
		} else if len(function.Values) != 0 {
			return &function.Values[vari+i]
		}
		return nil
	}
scriptInstructions:
	for {
		op := asm.Op(readInstructionWord())
		switch op {
		case asm.OpLoadVarInt, asm.OpLoadVarString:
			isGlobal := readInt() != 0
			vari := readInt()
			ptr := varOffPtr(isGlobal, vari)
			if ptr != nil {
				s.PushI32(int32(*ptr))
			} else {
				s.PushI32(0)
			}
			continue
		case asm.OpLoadVarFloat:
			isGlobal := readInt() != 0
			vari := readInt()
			ptr := varOffPtr(isGlobal, vari)
			if ptr != nil {
				s.PushF32(math.Float32frombits(*ptr))
			} else {
				s.PushF32(0)
			}
			continue
		case asm.OpLoadVarPtr:
			isGlobal := readInt() != 0
			vari := readInt()
			var sz, off int32
			if isGlobal {
				def := &scripts[1].Vars[vari]
				sz = int32(def.Size)
				off = int32(def.Offs)
			} else if vari < 0 {
				def := &scripts[1].Vars[-vari]
				sz = int32(def.Size)
				off = int32(-def.Offs) // TODO: this doesn't look right
			} else if len(function.Vars) != 0 {
				def := &function.Vars[vari]
				sz = int32(def.Size)
				off = int32(def.Offs)
			} else {
				sz = 0
				off = 0
			}
			if sz > 1 {
				s.PushI32(sz)
			}
			s.PushBool(isGlobal)
			s.PushI32(off)
			continue
		case asm.OpPushInt, asm.OpPushString:
			v := readInt()
			s.PushI32(v)
			continue
		case asm.OpPushFloat:
			v := readFloat()
			s.PushF32(v)
			continue
		case asm.OpIntAdd:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushI32(lhs + rhs)
			continue
		case asm.OpFloatAdd:
			rhs := s.PopF32()
			lhs := s.PopF32()
			s.PushF32(lhs + rhs)
			continue
		case asm.OpIntSub:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushI32(lhs - rhs)
			continue
		case asm.OpFloatSub:
			rhs := s.PopF32()
			lhs := s.PopF32()
			s.PushF32(lhs - rhs)
			continue
		case asm.OpIntMul:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushI32(lhs * rhs)
			continue
		case asm.OpFloatMul:
			rhs := s.PopF32()
			lhs := s.PopF32()
			s.PushF32(lhs * rhs)
			continue
		case asm.OpIntDiv:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushI32(lhs / rhs)
			continue
		case asm.OpFloatDiv:
			rhs := s.PopF32()
			lhs := s.PopF32()
			s.PushF32(lhs / rhs)
			continue
		case asm.OpIntMod:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushI32(lhs % rhs)
			continue
		case asm.OpIntAnd:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushI32(lhs & rhs)
			continue
		case asm.OpIntOr:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushI32(lhs | rhs)
			continue
		case asm.OpIntXOr:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushI32(lhs ^ rhs)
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
			rhs := s.PopI32()
			vari := s.PopI32()
			isGlobal := s.PopBool()
			ptr := varPtr(isGlobal, vari)
			if ptr != nil {
				*ptr = uint32(rhs)
			}
			s.PushI32(rhs)
			continue
		case asm.OpStoreFloat:
			val := s.PopF32()
			vari := s.PopI32()
			isGlobal := s.PopBool()
			ptr := varPtr(isGlobal, vari)
			if ptr != nil {
				*ptr = math.Float32bits(val)
			}
			s.PushF32(val)
			continue
		case asm.OpStoreIntMul, asm.OpStoreIntDiv, asm.OpStoreIntAdd, asm.OpStoreIntSub, asm.OpStoreIntMod,
			asm.OpStoreIntLSh, asm.OpStoreIntRSh, asm.OpStoreIntAnd, asm.OpStoreIntOr, asm.OpStoreIntXOr:
			rhs := s.PopI32()
			vari := s.PopI32()
			isGlobal := s.PopBool()
			ptr := varPtr(isGlobal, vari)
			if ptr != nil {
				lhs := int32(*ptr)
				switch op {
				case asm.OpStoreIntMul:
					lhs *= rhs
				case asm.OpStoreIntDiv:
					lhs /= rhs
				case asm.OpStoreIntAdd:
					lhs += rhs
				case asm.OpStoreIntSub:
					lhs -= rhs
				case asm.OpStoreIntMod:
					lhs %= rhs
				case asm.OpStoreIntLSh:
					lhs <<= rhs
				case asm.OpStoreIntRSh:
					lhs >>= rhs
				case asm.OpStoreIntAnd:
					lhs &= rhs
				case asm.OpStoreIntOr:
					lhs |= rhs
				case asm.OpStoreIntXOr:
					lhs ^= rhs
				}
				*ptr = uint32(lhs)
				s.PushI32(lhs)
			} else {
				s.PushI32(0)
			}
			continue
		case asm.OpStoreFloatMul, asm.OpStoreFloatDiv, asm.OpStoreFloatAdd, asm.OpStoreFloatSub:
			rhs := s.PopF32()
			vari := s.PopI32()
			isGlobal := s.PopBool()
			ptr := varPtr(isGlobal, vari)
			if ptr != nil {
				lhs := math.Float32frombits(*ptr)
				switch op {
				case asm.OpStoreFloatMul:
					lhs *= rhs
				case asm.OpStoreFloatDiv:
					lhs /= rhs
				case asm.OpStoreFloatAdd:
					lhs += rhs
				case asm.OpStoreFloatSub:
					lhs -= rhs
				}
				*ptr = math.Float32bits(lhs)
				s.PushF32(lhs)
			} else {
				s.PushF32(0)
			}
			continue
		case asm.OpStoreStringAdd:
			dval := s.PopString()
			vari := s.PopI32()
			isGlobal := s.PopBool()
			ptr := varPtr(isGlobal, vari)
			if ptr != nil {
				val := s.GetString(*ptr)
				val += dval
				*ptr = s.NewString(val)
				s.PushU32(*ptr)
			} else {
				s.PushU32(0)
			}
			continue
		case asm.OpIntEq:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushBool(lhs == rhs)
			continue
		case asm.OpFloatEq:
			rhs := s.PopF32()
			lhs := s.PopF32()
			s.PushBool(lhs == rhs)
			continue
		case asm.OpStringEq:
			rhs := s.PopString()
			lhs := s.PopString()
			s.PushBool(lhs == rhs)
			continue
		case asm.OpIntLSh:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushI32(lhs << rhs)
			continue
		case asm.OpIntRSh:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushI32(lhs >> rhs)
			continue
		case asm.OpIntLt:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushBool(lhs < rhs)
			continue
		case asm.OpFloatLt:
			rhs := s.PopF32()
			lhs := s.PopF32()
			s.PushBool(lhs < rhs)
			continue
		case asm.OpStringLt:
			rhs := s.PopString()
			lhs := s.PopString()
			s.PushBool(lhs < rhs)
			continue
		case asm.OpIntGt:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushBool(lhs > rhs)
			continue
		case asm.OpFloatGt:
			rhs := s.PopF32()
			lhs := s.PopF32()
			s.PushBool(lhs > rhs)
			continue
		case asm.OpStringGt:
			rhs := s.PopString()
			lhs := s.PopString()
			s.PushBool(lhs > rhs)
			continue
		case asm.OpIntLte:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushBool(lhs <= rhs)
			continue
		case asm.OpFloatLte:
			rhs := s.PopF32()
			lhs := s.PopF32()
			s.PushBool(lhs <= rhs)
			continue
		case asm.OpStringLte:
			rhs := s.PopString()
			lhs := s.PopString()
			s.PushBool(lhs <= rhs)
			continue
		case asm.OpIntGte:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushBool(lhs >= rhs)
			continue
		case asm.OpFloatGte:
			rhs := s.PopF32()
			lhs := s.PopF32()
			s.PushBool(lhs >= rhs)
			continue
		case asm.OpStringGte:
			rhs := s.PopString()
			lhs := s.PopString()
			s.PushBool(lhs >= rhs)
			continue
		case asm.OpIntNeq:
			rhs := s.PopI32()
			lhs := s.PopI32()
			s.PushBool(lhs != rhs)
			continue
		case asm.OpFloatNeq:
			rhs := s.PopF32()
			lhs := s.PopF32()
			s.PushBool(lhs != rhs)
			continue
		case asm.OpStringNeq:
			rhs := s.PopString()
			lhs := s.PopString()
			s.PushBool(lhs != rhs)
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
		case asm.OpFloatNeg:
			x := -s.PopF32()
			s.PushF32(x)
			continue
		case asm.OpIndexInt:
			i := s.PopI32()
			vari := s.PopI32()
			isGlobal := s.PopBool()
			sz := s.PopI32()
			failed := i < 0 || i >= sz
			ptr := varIndPtr(isGlobal, vari, i)
			var val int32
			if ptr != nil {
				val = int32(*ptr)
			}
			s.PushI32(val)
			if failed {
				return fmt.Errorf("noxscript: index out of bounds: [%d:%d]", i, sz)
			}
			continue
		case asm.OpIndexFloat:
			i := s.PopI32()
			vari := s.PopI32()
			isGlobal := s.PopBool()
			sz := s.PopI32()
			failed := i < 0 || i >= sz
			ptr := varIndPtr(isGlobal, vari, i)
			var val float32
			if ptr != nil {
				val = math.Float32frombits(*ptr)
			}
			s.PushF32(val)
			if failed {
				return fmt.Errorf("noxscript: index out of bounds: [%d:%d]", i, sz)
			}
			continue
		case asm.OpIndexPtr:
			i := s.PopI32()
			vari := s.PopI32()
			isGlobal := s.PopBool()
			sz := s.PopI32()
			failed := i < 0 || i > sz
			s.PushBool(isGlobal)
			if vari < 0 {
				s.PushI32(vari - i)
			} else {
				s.PushI32(vari + i)
			}
			if failed {
				return fmt.Errorf("noxscript: index out of bounds: [%d:%d]", i, sz)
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
		case asm.OpStringAdd:
			rhs := s.PopString()
			lhs := s.PopString()
			s.PushString(lhs + rhs)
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

// RunScriptCallback_502490 executes or queues one NoxScript callback.
// The original DWORD result lives at 0075ABF8.
func (s *NoxScriptVM) RunScriptCallback_502490(callback *ScriptCallback, caller, trigger *Object, resultWord *uint32) *uint32 {
	*resultWord = 0
	flags := callback.Flags
	if flags&scriptCallbackDisabled != 0 {
		return nil
	}
	functionIndex := int(callback.Func)
	if cb, ok := s.virtual.funcs[functionIndex]; ok && cb.Fnc != nil {
		s.vm.caller = caller
		s.vm.trigger = trigger
		if err := cb.Fnc(); err != nil {
			ScriptLog.Printf("ScriptCallback: %s: %v", cb.Name, err)
		}
		*resultWord = 0
		return resultWord
	}
	if functionIndex == -1 {
		return nil
	}
	if flags&scriptCallbackOneShot != 0 {
		callback.Flags |= scriptCallbackDisabled
	}
	if s.OperandStackDepth() != 0 {
		s.queueScriptCallback_5025A0(callback, caller, trigger)
		return resultWord
	}
	if err := s.CallByIndex(functionIndex, caller, trigger); err != nil {
		ScriptLog.Println(err)
	} else {
		functions := s.Funcs()
		functionIndex = int(callback.Func)
		if functionIndex >= 0 && functionIndex < len(functions) && functions[functionIndex].Return != 0 {
			*resultWord = s.PopU32()
		}
	}
	s.resetCallbackOperands_502520()
	s.resetCallbackStrings()
	s.removeScriptCallback_5025E0(callback, caller, trigger)
	if len(s.vm.callbacks) > 0 {
		s.RunScriptCallback_502490(s.vm.callbacks[0].Block, s.vm.callbacks[0].Caller, s.vm.callbacks[0].Trigger, resultWord)
	}
	return resultWord
}

func (s *NoxScriptVM) ObjectScriptCallbackName_508CB0(obj *Object, event int) (string, bool) {
	mapData := obj.ExtendedMapData
	if mapData == nil {
		return "", false
	}
	funcs := s.Funcs()
	switch event {
	case 14:
		if noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameMapGeneration) {
			return alloc.GoString((*byte)(mapData)), true
		}
		return funcs[obj.ScriptPickup.Func].Name(), true
	}
	cl := obj.Class()
	switch {
	default:
		return "", false
	case cl.Has(object.ClassTrigger):
		ud := obj.UpdateDataTrigger()
		switch event {
		case 0:
			if noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameMapGeneration) {
				return alloc.GoString((*byte)(unsafe.Add(mapData, 512))), true
			}
			return funcs[ud.ScriptCollide.Func].Name(), true
		case 1:
			if noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameMapGeneration) {
				return alloc.GoString((*byte)(unsafe.Add(mapData, 256))), true
			}
			return funcs[ud.ScriptActivate.Func].Name(), true
		case 2:
			if noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameMapGeneration) {
				return alloc.GoString((*byte)(unsafe.Add(mapData, 384))), true
			}
			return funcs[ud.ScriptDeactivate.Func].Name(), true
		}
		return "", false
	case cl.Has(object.ClassMonster):
		ud := obj.UpdateDataMonster()
		switch ns4.ObjectEvent(event) {
		case ns4.EventEnemySighted:
			if noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameMapGeneration) {
				return alloc.GoString((*byte)(unsafe.Add(mapData, 640))), true
			}
			return funcs[ud.ScriptEnemySighted.Func].Name(), true
		case ns4.EventLookingForEnemy:
			if noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameMapGeneration) {
				return alloc.GoString((*byte)(unsafe.Add(mapData, 768))), true
			}
			return funcs[ud.ScriptLookingForEnemy.Func].Name(), true
		case ns4.EventDeath:
			if noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameMapGeneration) {
				return alloc.GoString((*byte)(unsafe.Add(mapData, 896))), true
			}
			return funcs[ud.ScriptDeath.Func].Name(), true
		case ns4.EventChangeFocus:
			if noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameMapGeneration) {
				return alloc.GoString((*byte)(unsafe.Add(mapData, 1024))), true
			}
			return funcs[ud.ScriptChangeFocus.Func].Name(), true
		case ns4.EventIsHit:
			if noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameMapGeneration) {
				return alloc.GoString((*byte)(unsafe.Add(mapData, 1152))), true
			}
			return funcs[ud.ScriptIsHit.Func].Name(), true
		case ns4.EventRetreat:
			if noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameMapGeneration) {
				return alloc.GoString((*byte)(unsafe.Add(mapData, 1280))), true
			}
			return funcs[ud.ScriptRetreat.Func].Name(), true
		case ns4.EventCollision:
			if noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameMapGeneration) {
				return alloc.GoString((*byte)(unsafe.Add(mapData, 1408))), true
			}
			return funcs[ud.ScriptCollision.Func].Name(), true
		case ns4.EventEnemyHeard:
			if noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameMapGeneration) {
				return alloc.GoString((*byte)(unsafe.Add(mapData, 1536))), true
			}
			return funcs[ud.ScriptHearEnemy.Func].Name(), true
		case ns4.EventEndOfWaypoint:
			if noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameMapGeneration) {
				return alloc.GoString((*byte)(unsafe.Add(mapData, 1664))), true
			}
			return funcs[ud.ScriptEndOfWaypoint.Func].Name(), true
		case ns4.EventLostEnemy:
			if noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameMapGeneration) {
				return alloc.GoString((*byte)(unsafe.Add(mapData, 1792))), true
			}
			return funcs[ud.ScriptLostEnemy.Func].Name(), true
		}
		return "", false
	case cl.Has(object.ClassHole):
		switch event {
		case 12:
			if noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameMapGeneration) {
				return alloc.GoString((*byte)(unsafe.Add(mapData, 128))), true
			}
			cd := obj.CollideData
			ind := *(*uint32)(unsafe.Add(cd, 4))
			return funcs[ind].Name(), true
		}
		return "", false
	case cl.Has(object.ClassMonsterGenerator):
		ud := obj.UpdateDataMonsterGen()
		switch event {
		case 15:
			if noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameMapGeneration) {
				return alloc.GoString((*byte)(unsafe.Add(mapData, 1920))), true
			}
			return funcs[ud.ScriptDamageFunc].Name(), true
		case 16:
			if noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameMapGeneration) {
				return alloc.GoString((*byte)(unsafe.Add(mapData, 2048))), true
			}
			return funcs[ud.ScriptDeathFunc].Name(), true
		case 17:
			if noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameMapGeneration) {
				return alloc.GoString((*byte)(unsafe.Add(mapData, 2304))), true
			}
			return funcs[ud.ScriptSpawnFunc].Name(), true
		case 18:
			if noxflags.HasGame(noxflags.GameMapEditor | noxflags.GameMapGeneration) {
				return alloc.GoString((*byte)(unsafe.Add(mapData, 2176))), true
			}
			return funcs[ud.ScriptCollision.Func].Name(), true
		}
		return "", false
	}
}

func (s *NoxScriptVM) ReadScript(r io.Reader) error {
	scr, err := asm.ReadScript(r)
	if err != nil {
		return err
	}
	s.vm.strings = scr.Strings
	s.vm.stringsBase = len(scr.Strings)
	s.vm.funcs = nil
	if len(scr.Funcs) != 0 {
		s.vm.funcs = make([]ScriptFunc, 0, len(scr.Funcs))
	}
	for _, fnc := range scr.Funcs {
		cur := ScriptFunc{FuncDef: fnc}
		if len(fnc.Name) >= 1024 {
			return fmt.Errorf("function name too long: %d", len(fnc.Name))
		}
		if suffix, offset, complete := scriptFunctionQualifier505360(fnc.Name); complete {
			cur.NamePref, cur.PosOff = suffix, offset
		}
		if fnc.VarsSz != 0 {
			cur.Values = make([]uint32, fnc.VarsSz)
		}
		s.vm.funcs = append(s.vm.funcs, cur)
	}
	return nil
}

// ActRun dispatches the due classic script timers. GAME.EXE 0051ADF0,
// PE32 file offset 0x11ADF0.
func (s *NoxScriptVM) ActRun() {
	s.s.Activators.runDueTimers_51ADF0(s.s.Frame, func(args ActivatorArgs) {
		// TODO: support arguments for virtual funcs
		scripts := s.Funcs()
		if args.Callback >= 0 && args.Callback < len(scripts) && scripts[args.Callback].FuncDef.Args != 0 {
			s.PushU32(args.Arg)
		}
		if err := s.CallByIndex(args.Callback, args.Caller, args.Trigger); err != nil {
			ScriptLog.Println(err)
		}
	})
}

// Nox_server_mapRWScriptData_504F90 handles map ScriptData at GAME.EXE
// 00504F90, PE32 file offset 0x104F90.
func (s *Server) Nox_server_mapRWScriptData_504F90(cf *cryptfile.CryptFile, _ unsafe.Pointer) error {
	if cf.ReadOnly() {
		return s.readMapScriptData_504F90(cf)
	}
	return s.writeMapScriptData_504F90(cf)
}

func (s *Server) readMapScriptData_504F90(cf *cryptfile.CryptFile) error {
	if version, err := cf.ReadU16(); err != nil {
		return err
	} else if int16(version) > 1 {
		return fmt.Errorf("unsupported script data version: %d", version)
	}
	if hasScriptData, err := cf.ReadU8(); err != nil {
		return err
	} else if hasScriptData == 0 {
		return nil
	}
	scripts := s.NoxScriptVM.Funcs()
	if len(scripts) < 2 {
		return errors.New("map script data has no global script function")
	}
	globalValues := scripts[1].AllLocals()
	// 00505011 transfers the entire global-variable array as one crypt item.
	savedValues := make([]byte, 4*len(globalValues))
	if err := readScriptDataItem(cf, savedValues); err != nil {
		return err
	}
	if err := s.LoadActivators(cf); err != nil {
		return err
	}
	for i := range globalValues {
		globalValues[i] = binary.LittleEndian.Uint32(savedValues[4*i : 4*i+4])
	}
	return nil
}

func (s *Server) writeMapScriptData_504F90(cf *cryptfile.CryptFile) error {
	if err := cf.WriteU16(1); err != nil {
		return err
	}
	scripts := s.NoxScriptVM.Funcs()
	if len(scripts) < 2 || !noxflags.HasGame(noxflags.GameHost) || noxflags.HasGame(noxflags.GameMapGeneration) {
		return cf.WriteU8(0)
	}
	if err := cf.WriteU8(1); err != nil {
		return err
	}
	globalValues := scripts[1].AllLocals()
	savedValues := make([]byte, 0, 4*len(globalValues))
	for _, value := range globalValues {
		savedValues = binary.LittleEndian.AppendUint32(savedValues, value)
	}
	if count, err := cf.Write(savedValues); err != nil {
		return err
	} else if count != len(savedValues) {
		return io.ErrShortWrite
	}
	return s.SaveActivators(cf)
}
