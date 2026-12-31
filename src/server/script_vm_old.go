package server

import (
	"errors"
	"fmt"
	"image"
	"io"
	"math"
	"strings"

	"github.com/opennox/libs/script"
	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/asm"
	ns4 "github.com/opennox/noxscript/ns/v4"
)

// ScriptFunc holds a compiled function from the GAME.EXE table at 0075AE28.
// Each PE32 descriptor is 0x30 bytes. Name is at +0x00, return count at +0x04,
// argument count at +0x08, declaration sizes and word offsets at +0x14 and
// +0x18, and code at +0x20.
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

const (
	scriptOperandWordLimit_507235  = 1024
	scriptStringSlotLimit_512E45   = 1024
	scriptFunctionNameLimit_5054D7 = 1024
)

// ErrStopClassicScript is the builtin status 1 at GAME.EXE 005089E2.
var ErrStopClassicScript = errors.New("noxscript: exit")

type NoxScriptVM struct {
	s  *Server
	vm struct {
		scriptStringTable_97BB40 []string            // Length is the active GAME.EXE string count at 0075AE24.
		loadedStringCount_75AE1C int                 // Map strings occupy the prefix of the table.
		funcs                    []ScriptFunc        // GAME.EXE descriptor table at 0075AE28, count at 0075AE2C.
		operandWords_979740      []uint32            // Length is the GAME.EXE operand count at 0075AE40.
		dpos                     image.Point         // GAME.EXE 009795D8 (X) and 009795DC (Y).
		nameSuffix               string              // GAME.EXE 009795E0. Appended to builtin names at 005134C9.
		builtinDispatchWord      uint32              // ECX at the call through 005C308C.
		caller                   *Object             // GAME.EXE 00979720. Read at 00511B6D for handle -1.
		trigger                  *Object             // GAME.EXE 00979724. Read at 00511B8E for handle -2.
		callbacks                []noxScriptCallback // GAME.EXE queue at 0075AC00 with count at 0075AD80.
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

// ResetCompiledScript_5058F0 releases the map script's strings and compiled
// functions. GAME.EXE PE32 file offset 0x1058F0.
func (s *NoxScriptVM) ResetCompiledScript_5058F0() {
	clear(s.vm.scriptStringTable_97BB40)
	s.vm.scriptStringTable_97BB40 = s.vm.scriptStringTable_97BB40[:0]
	s.vm.loadedStringCount_75AE1C = 0
	s.vm.funcs = nil
}

// Deprecated: Use ResetCompiledScript_5058F0.
func (s *NoxScriptVM) Reset() {
	s.ResetCompiledScript_5058F0()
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
	functionName = classicScriptCString(functionName)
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
	s.vm.builtinDispatchWord = 0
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

// NewString registers a narrow script string and returns its table index.
// GAME.EXE 00512E40, PE32 file offset 0x112E40.
func (s *NoxScriptVM) NewString(value string) uint32 {
	slot := len(s.vm.scriptStringTable_97BB40)
	if slot >= scriptStringSlotLimit_512E45 {
		return uint32(slot - 1)
	}
	s.vm.scriptStringTable_97BB40 = append(s.vm.scriptStringTable_97BB40, classicScriptCString(value))
	return uint32(slot)
}

// classicScriptCString keeps the bytes visible to the native NoxScript VM.
func classicScriptCString(value string) string {
	if end := strings.IndexByte(value, 0); end >= 0 {
		return strings.Clone(value[:end])
	}
	return value
}

func (s *NoxScriptVM) PushString(value string) {
	s.PushU32(s.NewString(value))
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

func (s *NoxScriptVM) LookupString(slot uint32) (string, bool) {
	if slot >= uint32(len(s.vm.scriptStringTable_97BB40)) {
		return "", false
	}
	return s.vm.scriptStringTable_97BB40[slot], true
}

func (s *NoxScriptVM) GetString(slot uint32) string {
	value, _ := s.LookupString(slot)
	return value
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
	waypointIndex := int(s.PopI32())
	waypoint := s.s.WPs.ByInd(waypointIndex)
	if waypoint == nil {
		return nil
	}
	return waypoint
}

func (s *NoxScriptVM) PopGroup() *MapGroup {
	return s.s.MapGroups.GroupByIndex_57C0A0(int(s.PopI32()))
}

// PopWpGroupNS resolves the index at GAME.EXE 005126FF. The group walker
// at 00502670 selects waypoint leaves as it traverses the raw group tree.
func (s *NoxScriptVM) PopWpGroupNS() ns4.WaypointGroupObj {
	group := s.PopGroup()
	if group == nil {
		return nil
	}
	return nsWpGroup{server: s.s, group: group}
}

// RunFirst initializes the four reserved global words and optionally runs
// the global initializer. GAME.EXE 00507290, PE32 file offset 0x107290.
func (s *NoxScriptVM) RunFirst(restoringSoloMap bool) {
	s.ResetBuiltin()
	functions := s.Funcs()
	if len(functions) <= globalScriptVariableDescriptor || len(functions[globalScriptVariableDescriptor].Values) < 4 {
		ScriptLog.Printf("noxscript: no init function")
		return
	}
	globalValues := functions[globalScriptVariableDescriptor].Values
	globalValues[0] = ^uint32(1) // TRIGGER, signed handle -2.
	globalValues[1] = ^uint32(0) // CALLER, signed handle -1.
	globalValues[2] = 1          // TRUE.
	globalValues[3] = 0          // FALSE.
	if !restoringSoloMap {
		if err := s.CallByIndex(globalScriptVariableDescriptor, nil, nil); err != nil {
			ScriptLog.Println(err)
		}
	}
}

func (s *NoxScriptVM) ReadScript(reader io.Reader) error {
	compiled, err := asm.ReadScript(reader)
	if err != nil {
		return err
	}
	// GAME.EXE 005053AB loads the STRG entries and sets both narrow string counts.
	for slot, value := range compiled.Strings {
		compiled.Strings[slot] = classicScriptCString(value)
	}
	s.vm.scriptStringTable_97BB40 = compiled.Strings
	s.vm.loadedStringCount_75AE1C = len(compiled.Strings)
	s.vm.funcs = nil
	if len(compiled.Funcs) != 0 {
		s.vm.funcs = make([]ScriptFunc, 0, len(compiled.Funcs))
	}
	for _, definition := range compiled.Funcs {
		// 005054D7 checks the name after the complete wire field has been read.
		definition.Name = classicScriptCString(definition.Name)
		if len(definition.Name) >= scriptFunctionNameLimit_5054D7 {
			return fmt.Errorf("function name too long: %d", len(definition.Name))
		}
		function := ScriptFunc{FuncDef: definition}
		if suffix, offset, complete := scriptFunctionQualifier505360(definition.Name); complete {
			function.NamePref, function.PosOff = suffix, offset
		}
		if definition.VarsSz != 0 {
			function.Values = make([]uint32, definition.VarsSz)
		}
		s.vm.funcs = append(s.vm.funcs, function)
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
