package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/noxscript/ns/asm"
	ns4 "github.com/opennox/noxscript/ns/v4"

	noxflags "github.com/opennox/opennox/v1/common/flags"
)

type originalScriptCallbackBinding struct {
	NameOffset     int
	Record         string
	FunctionOffset uintptr
	ScriptIndex    int32
}

type originalScriptCallbackLayouts struct {
	Bindings []struct {
		Event int
		originalScriptCallbackBinding
	}
	Classes []struct {
		Class  object.Class
		Events []int
	}
	Direct []struct {
		Event          int
		FunctionOffset *uintptr
	}
}

func readOriginalScriptCallbackLayouts(t *testing.T) originalScriptCallbackLayouts {
	t.Helper()
	data, err := os.ReadFile("testdata/script_callback_bindings_game_exe.json")
	if err != nil {
		t.Fatal(err)
	}
	var layouts originalScriptCallbackLayouts
	if err := json.Unmarshal(data, &layouts); err != nil {
		t.Fatal(err)
	}
	return layouts
}

func (layout originalScriptCallbackLayouts) forEvent(t *testing.T, event int) originalScriptCallbackBinding {
	t.Helper()
	for _, binding := range layout.Bindings {
		if binding.Event == event {
			return binding.originalScriptCallbackBinding
		}
	}
	t.Fatalf("missing original binding for event %d", event)
	return originalScriptCallbackBinding{}
}

const originalScriptCallbackReplacement = 20
const originalScriptCallbackEmpty = 21

func originalScriptCallbackFixture(class object.Class) (*scriptCallbackFixture509120, *NoxScriptVM, []*ScriptCallback) {
	f := newScriptCallbackFixture509120(class)
	// Match the native fixture's indices, which are assigned in record offset
	// order, not by the name table or the event dispatch order.
	callbacks := []*ScriptCallback{
		nil,
		&f.object.ScriptPickup, &f.hole.Script,
		&f.trigger.ScriptCollide, &f.trigger.ScriptActivate, &f.trigger.ScriptDeactivate,
		&f.monster.ScriptLookingForEnemy, &f.monster.ScriptEnemySighted, &f.monster.ScriptChangeFocus,
		&f.monster.ScriptIsHit, &f.monster.ScriptRetreat, &f.monster.ScriptDeath, &f.monster.ScriptCollision,
		&f.monster.ScriptHearEnemy, &f.monster.ScriptEndOfWaypoint, &f.monster.ScriptLostEnemy,
		&f.generator.ScriptDamage, &f.generator.ScriptDeath, &f.generator.ScriptSpawn, &f.generator.ScriptCollision,
	}
	vm := &NoxScriptVM{s: &Server{}}
	vm.vm.funcs = make([]ScriptFunc, originalScriptCallbackEmpty+1)
	for i, callback := range callbacks[1:] {
		index := i + 1
		callback.Func = int32(index)
		vm.vm.funcs[index].FuncDef = asm.FuncDef{Name: fmt.Sprintf("Compiled%02d", index)}
	}
	vm.vm.funcs[originalScriptCallbackReplacement].FuncDef = asm.FuncDef{Name: "Rebound"}
	vm.vm.funcs[0].FuncDef = asm.FuncDef{Name: "Unused"}
	// The last compiled entry has an empty name.
	for offset := 0; offset < len(f.names); offset += 128 {
		copy(f.names[offset:], fmt.Sprintf("Stored%02d\x00", offset/128))
	}
	return f, vm, callbacks
}

func scriptCallbackTestGameMode(t *testing.T) func(noxflags.GameFlag) {
	t.Helper()
	const mask = noxflags.GameMapEditor | noxflags.GameMapGeneration
	old := noxflags.GetGame() & mask
	setMode := func(mode noxflags.GameFlag) {
		noxflags.UnsetGame(mask)
		noxflags.SetGame(mode)
	}
	t.Cleanup(func() { setMode(old) })
	return setMode
}

func TestObjectScriptCallbackBindingsOriginal(t *testing.T) {
	layout := readOriginalScriptCallbackLayouts(t)
	if len(layout.Bindings) != 19 || len(layout.Classes) != 16 {
		t.Fatal("incomplete original table")
	}
	setMode := scriptCallbackTestGameMode(t)
	for _, mode := range []noxflags.GameFlag{
		0, noxflags.GameMapEditor, noxflags.GameMapGeneration, noxflags.GameMapEditor | noxflags.GameMapGeneration,
	} {
		setMode(mode)
		for _, result := range layout.Classes {
			for event := -1; event <= 19; event++ {
				f, vm, callbacks := originalScriptCallbackFixture(result.Class)
				got, ok := vm.ObjectScriptCallbackName_508CB0(&f.object, event)
				accepted := slices.Contains(result.Events, event)
				if ok != accepted {
					t.Fatalf("class %#x mode %#x event %d: callback presence = %t, want %t", result.Class, mode, event, ok, accepted)
				}
				if !accepted {
					before := f.state509120()
					beforeNames := bytes.Clone(f.names)
					vm.SetObjectScriptCallback_509120(&f.object, event, "Rebound")
					for name, value := range f.state509120() {
						if value != before[name] {
							t.Fatalf("class %#x event %d: rejected event changed %s", result.Class, event, name)
						}
					}
					if !bytes.Equal(f.names, beforeNames) {
						t.Fatalf("class %#x event %d: rejected event changed the name table", result.Class, event)
					}
					continue
				}
				want := layout.forEvent(t, event)
				name := fmt.Sprintf("Compiled%02d", want.ScriptIndex)
				if mode != 0 {
					name = fmt.Sprintf("Stored%02d", want.NameOffset/128)
				}
				if got != name {
					t.Fatalf("class %#x mode %#x event %d: name = %q, want %q", result.Class, mode, event, got, name)
				}
				if unsafe.Sizeof(uintptr(0)) == 4 {
					var base unsafe.Pointer
					switch want.Record {
					case "object":
						base = unsafe.Pointer(&f.object)
					case "update":
						base = f.object.UpdateData
					case "collide":
						base = f.object.CollideData
					default:
						t.Fatalf("unknown original record %q", want.Record)
					}
					offset := uintptr(unsafe.Pointer(&callbacks[want.ScriptIndex].Func)) - uintptr(base)
					if offset != want.FunctionOffset {
						t.Fatalf("event %d: PE32 callback index offset = %#x, want %#x", event, offset, want.FunctionOffset)
					}
				}
				vm.SetObjectScriptCallback_509120(&f.object, event, "Rebound")
				if rebound, ok := vm.ObjectScriptCallbackName_508CB0(&f.object, event); !ok || rebound != "Rebound" {
					t.Fatalf("class %#x mode %#x event %d: rebound callback name = %q, %t", result.Class, mode, event, rebound, ok)
				}
			}
		}
	}
}

func TestObjectScriptCallbackCStringOriginal(t *testing.T) {
	layout := readOriginalScriptCallbackLayouts(t)
	setMode := scriptCallbackTestGameMode(t)
	for _, input := range []struct {
		class object.Class
		event int
	}{
		{object.ClassTrigger, 1}, {object.ClassMonster, 3}, {object.ClassHole, 12},
		{object.ClassMonsterGenerator, 17}, {0, 14},
	} {
		want := layout.forEvent(t, input.event)
		for _, test := range []struct {
			name  string
			index int32
		}{{"Rebound", originalScriptCallbackReplacement}, {"", originalScriptCallbackEmpty}} {
			setMode(0)
			f, vm, callbacks := originalScriptCallbackFixture(input.class)
			vm.SetObjectScriptCallback_509120(&f.object, input.event, test.name+"\x00ignored")
			if got := callbacks[want.ScriptIndex].Func; got != test.index {
				t.Errorf("event %d name %q: compiled index = %d, want %d", input.event, test.name, got, test.index)
			}

			setMode(noxflags.GameMapEditor)
			f, vm, _ = originalScriptCallbackFixture(input.class)
			before := bytes.Clone(f.names)
			copy(before[want.NameOffset:], test.name+"\x00")
			f.object.UpdateData, f.object.CollideData = nil, nil
			vm.SetObjectScriptCallback_509120(&f.object, input.event, test.name+"\x00ignored")
			if got, ok := vm.ObjectScriptCallbackName_508CB0(&f.object, input.event); !ok || got != test.name {
				t.Errorf("event %d: stored name = %q, %t, want %q", input.event, got, ok, test.name)
			}
			if !bytes.Equal(f.names, before) {
				t.Errorf("event %d name %q: setter wrote past the first NUL", input.event, test.name)
			}

			f.object.ExtendedMapData = nil
			if _, ok := vm.ObjectScriptCallbackName_508CB0(&f.object, input.event); ok {
				t.Errorf("event %d: accepted an object without extended map data", input.event)
			}
		}
	}
}

func TestSetMonsterScriptIndexOriginal(t *testing.T) {
	layout := readOriginalScriptCallbackLayouts(t)
	for _, result := range layout.Direct {
		f, _, callbacks := originalScriptCallbackFixture(object.ClassMonster)
		f.monster.SetScriptCallbackIndex_5169AA(ns4.ObjectEvent(result.Event), originalScriptCallbackReplacement)
		var changedIndex int32
		if result.FunctionOffset != nil {
			changedIndex = layout.forEvent(t, result.Event).ScriptIndex
		}
		for i, callback := range callbacks[1:] {
			index := int32(i + 1)
			want := index
			if index == changedIndex {
				want = originalScriptCallbackReplacement
			}
			if callback.Func != want {
				t.Fatalf("event %d: callback %d function = %d, want %d", result.Event, index, callback.Func, want)
			}
		}
	}
}

func TestObjectScriptCallbackNameSlotCapacity(t *testing.T) {
	scriptCallbackTestGameMode(t)(noxflags.GameMapEditor)
	f, vm, _ := originalScriptCallbackFixture(object.ClassTrigger)
	name := strings.Repeat("X", 127)
	vm.SetObjectScriptCallback_509120(&f.object, 1, name)
	if got, ok := vm.ObjectScriptCallbackName_508CB0(&f.object, 1); !ok || got != name {
		t.Fatalf("127-byte callback name = %q, %t", got, ok)
	}
	before := bytes.Clone(f.names)
	vm.SetObjectScriptCallback_509120(&f.object, 1, name+"X")
	if !bytes.Equal(f.names, before) {
		t.Fatal("a name without room for the terminator changed the map table")
	}
}

func TestScriptCallbackSetterCapturesDataBeforeGameMode(t *testing.T) {
	for _, editor := range []bool{false, true} {
		f := newScriptCallbackFixture509120(object.ClassHole)
		replacement := newScriptCallbackFixture509120(object.ClassHole)
		before := f.hole.Script.Func
		if ok := scriptCallbackSet509120(&f.object, 12, "OnHole", func() bool {
			f.object.ExtendedMapData = replacement.object.ExtendedMapData
			f.object.CollideData = replacement.object.CollideData
			return editor
		}, func(string) int32 {
			if editor {
				t.Fatal("editor mode consulted the compiled name table")
			}
			return 91
		}); !ok {
			t.Fatal("hole callback was rejected")
		}
		want := int32(91)
		if editor {
			want = before
			if got := f.names[128:135]; string(got) != "OnHole\x00" {
				t.Fatalf("editor mode did not use the captured name table: %q", got)
			}
		}
		if f.hole.Script.Func != want || replacement.hole.Script.Func != before {
			t.Fatalf("original and replacement function indices = %d, %d", f.hole.Script.Func, replacement.hole.Script.Func)
		}
		if !bytes.Equal(replacement.names, bytes.Repeat([]byte{0xa5}, len(replacement.names))) {
			t.Fatal("setter changed the replacement name table")
		}
	}
}
