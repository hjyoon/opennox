package opennox

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/strman"
	"github.com/opennox/noxcrypt"
	"github.com/opennox/noxscript/ns/asm"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestScriptObjectReadAndSaveStayWithTheirWorld(t *testing.T) {
	previousData, previousServer, previousFlags := datapath.Data(), noxServer, noxflags.GetGame()
	nativePath := memmap.Slice(0x973F18, 0x97B740-0x973F18)[:1024]
	previousPath := bytes.Clone(nativePath)
	t.Cleanup(func() {
		datapath.SetData(previousData)
		noxServer = previousServer
		noxflags.ResetGame()
		noxflags.SetGame(previousFlags)
		copy(nativePath, previousPath)
		legacy.SetMapCompiledScriptSize_75AE30(0)
	})
	datapath.SetData(t.TempDir())
	noxflags.ResetGame()
	active, owner := NewServer(nil, nil, strman.New()), NewServer(nil, nil, strman.New())
	t.Cleanup(active.Close)
	t.Cleanup(owner.Close)
	noxServer = active
	scriptFor := func(label string) []byte {
		return prefabScriptStreamR318([]string{label + "Callback"}, []string{label}, 4, nil)
	}
	activeScript, ownerScript := scriptFor("active"), scriptFor("otherWorld")
	wire := func(data []byte) []byte {
		return append(binary.LittleEndian.AppendUint32([]byte{1, 0}, uint32(len(data))), data...)
	}
	read := func(world *Server, data []byte) error {
		t.Helper()
		return mapSectionByName["ScriptObject"].transfer(openPlainMapTestFile(t, data), nil, world.Server)
	}
	save := func(world *Server, script []byte) {
		t.Helper()
		path := filepath.Join(t.TempDir(), "ScriptObject.section")
		file, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
		if err != nil {
			t.Fatal(err)
		}
		if err := mapSectionByName["ScriptObject"].transfer(file, nil, world.Server); err != nil {
			_ = file.Close()
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if want := wire(script); !bytes.Equal(got, want) {
			t.Errorf("saved ScriptObject = %x, want %x", got, want)
		}
	}
	if err := read(active, wire(activeScript)); err != nil {
		t.Fatal(err)
	}
	if err := read(owner, wire(ownerScript)); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(datapath.Data(asm.NCobjName)); err != nil || !bytes.Equal(got, activeScript) {
		t.Errorf("active script file changed after loading another world, got %d bytes, error %v", len(got), err)
	}
	for world, expected := range map[*Server]string{active: "activeCallback", owner: "otherWorldCallback"} {
		if funcs := world.noxScript.Funcs(); len(funcs) != 3 || funcs[2].Name() != expected {
			t.Errorf("world's loaded callback = %v, want %s", funcs, expected)
		}
	}
	save(active, activeScript)
	save(owner, ownerScript)
	partial := wire(ownerScript)
	if err := read(owner, partial[:len(partial)-4]); !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("truncated owner script error = %v", err)
	}
	save(active, activeScript)
	save(owner, ownerScript[:len(ownerScript)-4])
	if err := read(owner, wire(nil)); err != nil {
		t.Fatal(err)
	}
	save(owner, nil)
	save(active, activeScript)
}

func TestScriptObjectIncompleteBody505A40(t *testing.T) {
	for _, tc := range []struct {
		name string
		size uint32
		data []byte
	}{
		{"truncated", 4, []byte{0x31, 0x72}},
		{"signed minimum", 0x80000000, nil},
		{"negative one", 0xffffffff, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wire := append(binary.LittleEndian.AppendUint32([]byte{1, 0}, tc.size), tc.data...)
			world := new(server.Server)
			world.Map.CompiledScript = []byte("old")
			err := transferWorldScriptObject_505A40(openPlainMapTestFile(t, wire), world)
			if (!errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF)) || !bytes.Equal(world.Map.CompiledScript, tc.data) {
				t.Fatalf("world script = % x, error = %v", world.Map.CompiledScript, err)
			}
			stage := server.MapgenStaging{ScriptSize: 3, ScriptPayload: []byte("old")}
			err = readPrefabScriptObject_505A40(openPlainMapTestFile(t, wire), &stage)
			if (!errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF)) || stage.ScriptPayload != nil || stage.ScriptSize != tc.size {
				t.Fatalf("staged size = %d, script = % x, error = %v", stage.ScriptSize, stage.ScriptPayload, err)
			}
		})
	}
}

func TestScriptObjectFileOpenErrors505A40(t *testing.T) {
	for _, tc := range []struct {
		name, file string
		wantErr    bool
		want       []byte
	}{
		{"missing", "missing.obj", false, []byte{1, 0, 0, 0, 0, 0}},
		{"invalid path", "bad\x00name", true, []byte{1, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "script.map")
			out, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
			if err != nil {
				t.Fatal(err)
			}
			err = writeMapScriptObjectFile_505A40(out, filepath.Join(dir, tc.file))
			if closeErr := out.Close(); closeErr != nil {
				t.Fatal(closeErr)
			}
			if (err != nil) != tc.wantErr || os.IsNotExist(err) {
				t.Fatalf("script open error = %v, want error %t", err, tc.wantErr)
			}
			if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, tc.want) {
				t.Fatalf("wrote % x, want % x, read error %v", got, tc.want, err)
			}
		})
	}
}

func TestScriptObjectUsesOriginalItemChecksum(t *testing.T) {
	previousData, previousFlags := datapath.Data(), noxflags.GetGame()
	nativePath := memmap.Slice(0x973F18, 0x97B740-0x973F18)[:1024]
	previousPath := bytes.Clone(nativePath)
	t.Cleanup(func() {
		datapath.SetData(previousData)
		noxflags.ResetGame()
		noxflags.SetGame(previousFlags)
		copy(nativePath, previousPath)
	})
	datapath.SetData(t.TempDir())
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameMapGeneration)
	payload := []byte{0, 1, 2, 3, 4, 5, 6}
	scriptPath := datapath.Data(asm.NCobjName)
	if err := os.WriteFile(scriptPath, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	detached, generated := new(server.Server), new(server.Server)
	detached.Map.CompiledScript = payload
	generated.MapgenWorkspace.Script = server.MapgenScriptWorkspace{ObjectPath: scriptPath, ReadyToSave: true}
	for _, tc := range []struct {
		name  string
		world *server.Server
	}{
		{"legacy", nil},
		{"detached", detached},
		{"generated", generated},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "script.map")
			out, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, crypt.MapKey)
			if err != nil {
				t.Fatal(err)
			}
			defer out.Close()
			offset, err := out.ReserveChecksumBlock_4268E0()
			if err != nil {
				t.Fatal(err)
			}
			if err := mapSectionByName["ScriptObject"].transfer(out, nil, tc.world); err != nil {
				t.Fatal(err)
			}
			if err := out.WriteChecksum_4268F0(offset); err != nil {
				t.Fatal(err)
			}
			if err := out.Close(); err != nil {
				t.Fatal(err)
			}
			in, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, crypt.MapKey)
			if err != nil {
				t.Fatal(err)
			}
			defer in.Close()
			// GAME.EXE 00505B1C submits each byte as a separate CRC item.
			const original = 0x07389f53
			if got, err := in.ReadAlignedU32(); err != nil || got != original {
				t.Errorf("ScriptObject checksum = %#08x, error %v, want %#08x", got, err, original)
			}
		})
	}
}
