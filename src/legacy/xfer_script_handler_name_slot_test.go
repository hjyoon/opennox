package legacy

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func scriptHandlerNameRecordForTest(name string, flags uint32) []byte {
	record := binary.LittleEndian.AppendUint16(nil, scriptHandlerXferVersion4F5580)
	record = binary.LittleEndian.AppendUint32(record, uint32(len(name)))
	record = append(record, name...)
	return binary.LittleEndian.AppendUint32(record, flags)
}

func TestScriptHandlerReadNameSlot4F5580(t *testing.T) {
	lastName := strings.Repeat("N", server.MapScriptCallbackNameSize-1)
	for _, row := range []struct {
		label     string
		wireName  string
		name      string
		noContext bool
		result    int32
	}{
		{label: "last-terminator", wireName: lastName, name: lastName, result: 1},
		{label: "long-record-with-short-name", wireName: "DoorCue\x00" + lastName, name: "DoorCue", result: 1},
		{label: "no-room-for-terminator", wireName: lastName + "N", result: 0},
		{label: "missing-context", wireName: "DoorCue", noContext: true, result: 0},
		{label: "missing-context-empty-record", noContext: true, result: 1},
	} {
		t.Run(row.label, func(t *testing.T) {
			const flags, nextField = 0x56281243, 0x71234218
			path := filepath.Join(t.TempDir(), "callback.bin")
			wire := binary.LittleEndian.AppendUint32(scriptHandlerNameRecordForTest(row.wireName, flags), nextField)
			if err := os.WriteFile(path, wire, 0o600); err != nil {
				t.Fatal(err)
			}
			cf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
			if err != nil {
				t.Fatal(err)
			}
			defer cf.Close()

			var names [2]server.MapScriptCallbackName
			copy(names[0][:], "Existing\x00")
			copy(names[1][:], "Adjacent\x00")
			wantNames := names
			if row.result == 1 && row.wireName != "" {
				copy(wantNames[0][:], row.name+"\x00")
			}

			context := &names[0]
			if row.noContext {
				context = nil
			}
			deps := scriptHandlerXferRuntimeDeps4F5580(cf, nil)
			deps.gameFlagCheck = func(uint32) int32 { return 1 }
			handler := server.ScriptCallback{Func: 27}
			if got := scriptHandlerXferNative4F5580(&handler, context, deps); got != row.result {
				t.Fatalf("result = %d, want %d", got, row.result)
			}
			if names != wantNames || handler.Flags != flags || handler.Func != 27 {
				t.Fatalf("names and handler = %q, {%#x,%d}; want %q, {%#x,27}",
					names, handler.Flags, handler.Func, wantNames, flags)
			}
			if got, err := cf.ReadU32(); err != nil || got != nextField {
				t.Fatalf("field after handler = %#x, %v; want %#x", got, err, nextField)
			}
		})
	}
}

func TestScriptHandlerWriteNameSlotRejections4F5580(t *testing.T) {
	for _, row := range []struct {
		label    string
		rebind   int32
		wireName string
		result   int32
	}{
		{label: "unterminated-slot", result: 0},
		{label: "shorter-compiled-name", rebind: 2, wireName: "New\x00\x00\x00", result: 1},
		{label: "compiled-name-removed", rebind: -1, wireName: "\x00\x00\x00\x00\x00\x00", result: 1},
	} {
		t.Run(row.label, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "callback.bin")
			cf, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
			if err != nil {
				t.Fatal(err)
			}

			handler := server.ScriptCallback{Func: 1, Flags: 0x45678232}
			deps := scriptHandlerXferRuntimeDeps4F5580(cf, nil)
			var context *server.MapScriptCallbackName
			if row.rebind == 0 {
				context = new(server.MapScriptCallbackName)
				copy(context[:], strings.Repeat("Q", len(context)))
				deps.gameFlagCheck = func(uint32) int32 { return 1 }
			} else {
				deps.gameFlagCheck = func(uint32) int32 { return 0 }
				length := deps.rwNameLength
				deps.rwNameLength = func(value uint32) uint32 {
					value = length(value)
					handler.Func = row.rebind
					return value
				}
				deps.callbackName = func(index int32) []byte {
					switch index {
					case 1:
						return []byte("OldCue")
					case 2:
						return []byte("New")
					default:
						t.Fatalf("unexpected compiled callback index %d", index)
						return nil
					}
				}
			}

			result := scriptHandlerXferNative4F5580(&handler, context, deps)
			if err := cf.Close(); err != nil {
				t.Fatal(err)
			}
			if result != row.result {
				t.Fatalf("result = %d, want %d", result, row.result)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if want := scriptHandlerNameRecordForTest(row.wireName, handler.Flags); !bytes.Equal(got, want) {
				t.Fatalf("callback record = %q, want %q", got, want)
			}
		})
	}
}

func TestMapPolygonTransfersTwoScriptNameSlots(t *testing.T) {
	path := filepath.Join(t.TempDir(), "polygon-callbacks.bin")
	wire := append(scriptHandlerNameRecordForTest("OnEnter", 17), scriptHandlerNameRecordForTest("OnExit", 21)...)
	if err := os.WriteFile(path, wire, 0o600); err != nil {
		t.Fatal(err)
	}
	cf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer cf.Close()

	const mask = noxflags.GameMapEditor | noxflags.GameMapGeneration
	old := noxflags.GetGame() & mask
	noxflags.SetGame(noxflags.GameMapEditor)
	t.Cleanup(func() {
		noxflags.UnsetGame(mask)
		noxflags.SetGame(old)
	})

	polygon := &mapPolygonRecord{}
	var names mapPolygonScriptNames
	if err := mapPolygonHandlers(cf, polygon, &names, nil); err != nil {
		t.Fatal(err)
	}
	if enter, exit := scriptHandlerNamePrefix4F5580(names[0][:]), scriptHandlerNamePrefix4F5580(names[1][:]); string(enter) != "OnEnter" || string(exit) != "OnExit" {
		t.Fatalf("polygon callback slots = %q/%q, want OnEnter/OnExit", enter, exit)
	}
	if polygon.Handlers[0].Flags != 17 || polygon.Handlers[1].Flags != 21 {
		t.Fatalf("polygon callback flags = %#x/%#x, want 17/21", polygon.Handlers[0].Flags, polygon.Handlers[1].Flags)
	}
}
