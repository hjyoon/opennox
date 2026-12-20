package server

import (
	"bytes"
	"encoding/json"
	"image"
	"os"
	"testing"
)

// GAME.EXE 00504D2 checks the C-string length, and 005071D0 resolves
// a name through its first NUL. The declared name bytes still get consumed.
func TestOriginalCompiledScriptNameVisibility505360(t *testing.T) {
	fixture, err := os.ReadFile("testdata/compiled_script_name_visibility_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, NameByIndex string
		WireName          []byte
		Matched, Missing  int
	}
	if err := json.Unmarshal(fixture, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 7 {
		t.Fatalf("original compiled name fixture contains %d cases, want 7", len(cases))
	}
	for _, row := range cases {
		t.Run(row.Name, func(t *testing.T) {
			var vm NoxScriptVM
			if err := vm.ReadScript(bytes.NewReader(scriptQualifierStreamR317(string(row.WireName)))); err != nil {
				t.Fatal(err)
			}
			if vm.FuncsCnt() != 3 {
				t.Fatalf("function count = %d, want three", vm.FuncsCnt())
			}
			function := &vm.Funcs()[row.Matched]
			if got := vm.ScriptNameByIndex(row.Matched); got != row.NameByIndex {
				t.Errorf("visible function name = %q, want %q", got, row.NameByIndex)
			}
			if function.NamePref != "" || function.PosOff != (image.Point{}) {
				t.Errorf("unqualified function has metadata %q/%v", function.NamePref, function.PosOff)
			}
			if _, index := vm.FuncByName(row.NameByIndex); index != row.Matched {
				t.Errorf("visible name lookup = %d, want %d", index, row.Matched)
			}
			if _, index := vm.FuncByName(row.NameByIndex + "\x00ClientTail"); index != row.Matched {
				t.Errorf("NUL-terminated query = %d, want %d", index, row.Matched)
			}
			if _, index := vm.FuncByName(row.NameByIndex + "X"); index != row.Missing {
				t.Errorf("different name lookup = %d, want %d", index, row.Missing)
			}
		})
	}
}
