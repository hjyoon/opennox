package legacy

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/opennox/noxscript/ns/asm"

	"github.com/opennox/opennox/v1/server"
)

func TestPlacePrefabScriptsKeepsMergesAndOrdinalsInTheirWorlds(t *testing.T) {
	root := t.TempDir()
	active := filepath.Join(root, asm.NCobjName)
	const activeContents = "active map script"
	if err := os.WriteFile(active, []byte(activeContents), 0600); err != nil {
		t.Fatal(err)
	}
	oldServer, oldOrdinal := GetServer, legacyWords.mapgenPlacementOrdinal_97CB44
	counters := legacyScriptMergeCounts()
	oldGlobals, oldStrings, oldFunctions := *counters.globals, *counters.strings, *counters.functions
	GetServer = func() Server {
		t.Fatal("world-owned script placement used the active server")
		return nil
	}
	legacyWords.mapgenPlacementOrdinal_97CB44 = 57
	*counters.globals, *counters.strings, *counters.functions = 61, 73, 83
	t.Cleanup(func() {
		GetServer, legacyWords.mapgenPlacementOrdinal_97CB44 = oldServer, oldOrdinal
		*counters.globals, *counters.strings, *counters.functions = oldGlobals, oldStrings, oldFunctions
	})
	newWorld := func() *server.Server {
		world := server.New(nil, nil, nil)
		world.MapgenWorkspace.Directory = root
		t.Cleanup(func() {
			ReleaseMapgenScriptWorkspace_4D3C30(world)
			world.Close()
		})
		return world
	}
	first, second := newWorld(), newWorld()
	place := func(world *server.Server, name string, x, y int32) {
		payload := prefabWorkspaceScriptWithFunction(name)
		world.MapgenStaging.ScriptPayload = payload
		world.MapgenStaging.ScriptSize = uint32(len(payload))
		deps := mapgenPlaceRuntimeDeps503B30(world)
		deps.finishScriptPayload([2]int32{x, y})
		deps.advancePlacementIndex()
	}
	place(first, "FirstEntry", 13, -29)
	place(second, "SecondEntry", -91, 37)
	mapgenPlaceRuntimeDeps503B30(first).advancePlacementIndex() // A placement with no ScriptObject still consumes an ordinal.
	place(first, "FirstExit", 28, 37)
	place(second, "SecondExit", -41, -22)
	firstDir, secondDir := first.MapgenWorkspace.Script.Directory, second.MapgenWorkspace.Script.Directory
	if firstDir == "" || secondDir == "" || firstDir == secondDir {
		t.Fatalf("expected two private script directories, got %q and %q", firstDir, secondDir)
	}
	for _, test := range []struct {
		world     *server.Server
		ordinal   uint32
		strings   []string
		qualified []string
	}{
		{first, 3, []string{"FirstEntry", "FirstExit"}, []string{"GLOBAL", "GLOBAL", "FirstEntry%0%13%-29", "FirstExit%2%28%37"}},
		{second, 2, []string{"SecondEntry", "SecondExit"}, []string{"GLOBAL", "GLOBAL", "SecondEntry%0%-91%37", "SecondExit%1%-41%-22"}},
	} {
		if !finalizeMapgenObjectScriptInWorld_4D4376(test.world, true) {
			t.Fatal("could not finalize a world's merged script")
		}
		state := &test.world.MapgenWorkspace.Script
		if state.PlacementOrdinal != test.ordinal || state.PlacedCount != 2 || state.MergeStarted != 1 || !state.ReadyToSave {
			t.Fatalf("script state = %+v", *state)
		}
		data, err := os.ReadFile(state.ObjectPath)
		if err != nil {
			t.Fatal(err)
		}
		program, err := asm.ReadScript(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		names := make([]string, 0, len(program.Funcs))
		for _, fn := range program.Funcs {
			names = append(names, fn.Name)
		}
		if !slices.Equal(names, test.qualified) || !slices.Equal(program.Strings, test.strings) {
			t.Fatalf("merged functions = %v and strings = %v, want %v and %v", names, program.Strings, test.qualified, test.strings)
		}
		for i := range test.strings {
			code := program.Funcs[2+i].Code
			if !slices.Equal(code, []uint32{uint32(asm.OpPushString), uint32(i), uint32(asm.OpReturn)}) {
				t.Errorf("function %s did not relocate its own string index: %v", names[2+i], code)
			}
		}
	}
	if got, err := os.ReadFile(active); err != nil || string(got) != activeContents || legacyWords.mapgenPlacementOrdinal_97CB44 != 57 {
		t.Fatalf("world placement touched legacy globals or the active script: %q, %v", got, err)
	}
	if *counters.globals != 61 || *counters.strings != 73 || *counters.functions != 83 {
		t.Error("world script placement overwrote the legacy relocation counters")
	}
	ReleaseMapgenScriptWorkspace_4D3C30(first)
	if _, err := os.Stat(firstDir); !os.IsNotExist(err) {
		t.Fatalf("completed world's directory remains: %v", err)
	}
	if _, err := os.Stat(second.MapgenWorkspace.Script.ObjectPath); err != nil {
		t.Fatalf("clearing the first world removed the second world's output: %v", err)
	}
}

func prefabWorkspaceScriptWithFunction(name string) []byte {
	data := binary.LittleEndian.AppendUint32([]byte("SCRIPT03STRG"), 1)
	data = append(binary.LittleEndian.AppendUint32(data, uint32(len(name))), name...)
	data = binary.LittleEndian.AppendUint32(append(data, "CODE"...), 3)
	for i, function := range []string{"GLOBAL", "GLOBAL", name} {
		data = append(binary.LittleEndian.AppendUint32(append(data, "FUNC"...), uint32(len(function))), function...)
		data = binary.LittleEndian.AppendUint64(data, 0)
		data = append(data, "SYMB"...)
		if i == 1 {
			for _, word := range []uint32{4, 0, 1, 1, 1, 1} {
				data = binary.LittleEndian.AppendUint32(data, word)
			}
		} else {
			data = binary.LittleEndian.AppendUint64(data, 0)
		}
		data = append(data, "DATA"...)
		if i == 2 {
			for _, word := range []uint32{12, uint32(asm.OpPushString), 0} {
				data = binary.LittleEndian.AppendUint32(data, word)
			}
		} else {
			data = binary.LittleEndian.AppendUint32(data, 4)
		}
		data = binary.LittleEndian.AppendUint32(data, uint32(asm.OpReturn))
	}
	return append(data, "DONE"...)
}
