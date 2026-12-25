package legacy

import (
	"bytes"
	"encoding/json"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// GAME.EXE 004F56AB and 004F56E4 transfer the length before the
// original context or reloaded compiled function name at 004F5701.
func TestOriginalMapScriptHandlerWrite4F5580(t *testing.T) {
	fixture, err := os.ReadFile("testdata/script_name_slot_write_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Rebind                         string
		Mode                                 int32
		Context, Compiled, Replacement, Wire []byte
		Sizes                                []int
	}
	if err := json.Unmarshal(fixture, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 10 {
		t.Fatalf("original writer fixture contains %d cases, want 10", len(cases))
	}

	for _, row := range cases {
		t.Run(row.Name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "callback.bin")
			cf, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
			if err != nil {
				t.Fatal(err)
			}

			handler := server.ScriptCallback{Flags: 0x10293847, Func: -1}
			names := make(map[int32][]byte)
			if row.Compiled != nil {
				handler.Func = 1
				names[handler.Func] = row.Compiled
			}
			var storage server.MapScriptCallbackName
			var slot *server.MapScriptCallbackName
			if row.Context != nil {
				copy(storage[:], row.Context)
				slot = &storage
			}

			deps := scriptHandlerXferRuntimeDeps4F5580(cf, nil)
			version, nameLength, nameBytes, flags := deps.rwVersion, deps.rwNameLength, deps.rwNameBytes, deps.rwFlags
			var sizes []int
			deps.rwVersion = func(value uint16) uint16 {
				sizes = append(sizes, 2)
				return version(value)
			}
			deps.gameFlagCheck = func(mask uint32) int32 {
				if mask != scriptHandlerMapBuildMask_4F5580 {
					t.Fatalf("game flags mask = %#x", mask)
				}
				return row.Mode
			}
			deps.rwNameLength = func(value uint32) uint32 {
				sizes = append(sizes, 4)
				value = nameLength(value)
				switch row.Rebind {
				case "slot":
					copy(storage[:], row.Replacement)
				case "function":
					names[2] = row.Replacement
					handler.Func = 2
				case "table":
					names = map[int32][]byte{1: row.Replacement}
				}
				return value
			}
			deps.rwNameBytes = func(value []byte) {
				sizes = append(sizes, len(value))
				nameBytes(value)
			}
			deps.callbackName = func(function int32) []byte {
				name, ok := names[function]
				if !ok {
					t.Fatalf("unexpected compiled callback index %d", function)
				}
				return name
			}
			deps.rwFlags = func(handler *server.ScriptCallback) {
				sizes = append(sizes, 4)
				flags(handler)
			}

			result := scriptHandlerXferNative4F5580(&handler, slot, deps)
			if err := cf.Close(); err != nil {
				t.Fatal(err)
			}
			if result != 1 {
				t.Fatalf("callback transfer returned %d, want 1", result)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(sizes, row.Sizes) || !bytes.Equal(got, row.Wire) {
				t.Fatalf("transfers = %v, wire = %q; want %v, %q", sizes, got, row.Sizes, row.Wire)
			}
		})
	}
}
