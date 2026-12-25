package legacy

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"github.com/opennox/noxscript/ns/asm"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
	"os"
	"path/filepath"
	"testing"
)

func scriptHandlerNameTestProgram() []byte {
	data := append([]byte("SCRIPT03STRG"), 0, 0, 0, 0)
	data = append(data, "CODE"...)
	names := [...]string{"GLOBAL", "GLOBAL", "DoorCue", ""}
	data = binary.LittleEndian.AppendUint32(data, uint32(len(names)))
	for _, name := range names {
		data = append(data, "FUNC"...)
		data = binary.LittleEndian.AppendUint32(data, uint32(len(name)))
		data = append(data, name...)
		data = binary.LittleEndian.AppendUint32(data, 0) // returns
		data = binary.LittleEndian.AppendUint32(data, 0) // arguments
		data = append(data, "SYMB"...)
		data = binary.LittleEndian.AppendUint32(data, 0) // variables
		data = binary.LittleEndian.AppendUint32(data, 0) // variable storage
		data = append(data, "DATA"...)
		data = binary.LittleEndian.AppendUint32(data, 4)
		data = binary.LittleEndian.AppendUint32(data, uint32(asm.OpReturn))
	}
	return append(data, "DONE"...)
}

// GAME.EXE 004F5580 transfers every name byte and passes the resulting C
// string to either the editor name buffer or the compiled function lookup.
func TestOriginalMapScriptHandlerName4F5580(t *testing.T) {
	fixture, err := os.ReadFile("testdata/script_handler_names_4f5580_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name                string
		Editor              bool
		BeforeName, Context []byte
		Wire                []byte
		Flags               uint32
		Function            int32
	}
	if err := json.Unmarshal(fixture, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 20 {
		t.Fatalf("original fixture contains %d cases, want 20", len(cases))
	}
	obj, _ := newMonsterActionDataTestObject(t)
	world := obj.Server()
	if err := world.NoxScriptVM.ReadScript(bytes.NewReader(scriptHandlerNameTestProgram())); err != nil {
		t.Fatal(err)
	}
	oldServer, oldGame := GetServer, noxflags.GetGame()
	GetServer = func() Server { return &playerAttackLegacyServer538960{srv: world} }
	t.Cleanup(func() {
		GetServer = oldServer
		noxflags.ResetGame()
		noxflags.SetGame(oldGame)
	})
	for _, row := range cases {
		t.Run(row.Name, func(t *testing.T) {
			noxflags.ResetGame()
			if row.Editor {
				noxflags.SetGame(noxflags.GameMapEditor)
			}
			const marker = 0xdeadbeef
			path := filepath.Join(t.TempDir(), "callback.bin")
			if err := os.WriteFile(path, binary.LittleEndian.AppendUint32(row.Wire, marker), 0o600); err != nil {
				t.Fatal(err)
			}
			cf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
			if err != nil {
				t.Fatal(err)
			}
			defer cf.Close()
			handler := server.ScriptCallback{Func: 55, Flags: 0x99aabbcc}
			var context server.MapScriptCallbackName
			copy(context[:], row.BeforeName)
			if got := scriptHandlerXferNative4F5580(&handler, &context, scriptHandlerXferRuntimeDeps4F5580(cf, nil)); got != 1 {
				t.Fatalf("callback result = %d, want 1", got)
			}
			if got, err := monsterRWU32(cf, 0); err != nil || got != marker {
				t.Errorf("DWORD after callback = %#x, err %v", got, err)
			}
			if handler.Func != row.Function || handler.Flags != row.Flags || !bytes.Equal(context[:], row.Context) {
				t.Errorf("callback = {%#x, %d}, context = %q; want {%#x, %d}, context = %q",
					handler.Flags, handler.Func, context, row.Flags, row.Function, row.Context)
			}
		})
	}
}
