package opennox

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	"github.com/opennox/noxscript/ns/asm"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

var mapgenSectionTestXfer struct {
	register sync.Once
	token    byte
}

func TestPrefabMapSectionsStageObjectsAndScriptsInTheirWorld(t *testing.T) {
	xfer := unsafe.Pointer(&mapgenSectionTestXfer.token)
	mapgenSectionTestXfer.register.Do(func() {
		server.RegisterObjectXferGo("MapgenSectionTestXfer", xfer, func(_ *server.Object, context unsafe.Pointer) int32 {
			if context == nil {
				return 0
			}
			return 1
		})
	})
	oldServer, oldCodes, oldFlags, oldData := noxServer, mapObjectTypeCodes_6896C0, noxflags.GetGame(), datapath.Data()
	nativePath := memmap.Slice(0x973F18, 0x97B740-0x973F18)[:1024]
	oldPath := bytes.Clone(nativePath)
	datapath.SetData(t.TempDir())
	if err := os.WriteFile(datapath.Data(asm.NCobjName), []byte("active map script"), 0600); err != nil {
		t.Fatal(err)
	}
	noxflags.SetGame(noxflags.GameMapGeneration)
	t.Cleanup(func() {
		noxServer, mapObjectTypeCodes_6896C0 = oldServer, oldCodes
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		datapath.SetData(oldData)
		copy(nativePath, oldPath)
	})
	const objectName = "MapGenSectionObject"
	const otherObjectName = "DifferentObject"
	newWorld := func(extraType bool) *server.Server {
		t.Helper()
		world := server.New(nil, nil, strman.New())
		t.Cleanup(func() {
			legacy.FreeMapStagingInWorld_503F40(world)
			world.FreeObjectTypes()
			world.Close()
		})
		world.FreeObjectTypes()
		if extraType {
			if err := world.Types.ReadObjectType(&things.Thing{Name: otherObjectName}); err != nil {
				t.Fatal(err)
			}
			world.Types.ByID(otherObjectName).Xfer = xfer
		}
		if err := world.Types.ReadObjectType(&things.Thing{Name: objectName}); err != nil {
			t.Fatal(err)
		}
		world.Types.ByID(objectName).Xfer = xfer
		if !world.Objs.Init(1) {
			t.Fatal("initialize object pool")
		}
		return world
	}
	first, second := newWorld(false), newWorld(true)
	noxServer = &Server{Server: first}
	mapObjectTypeCodes_6896C0 = make([]uint16, second.Types.Count())
	setMapObjectTypeCode_42C310(1, 0x4321)
	var region ntype.MapRegionCorners
	typeCodes := func(name string) []byte {
		return append([]byte{1, 0, 1, 0, 7, 0, byte(len(name))}, name...)
	}
	read := func(file *cryptfile.CryptFile, world *server.Server, name string, size int) {
		t.Helper()
		if handled, err := dispatchMapSection_426EA0(file, &region, name, uint32(size), world, nil); err != nil || !handled {
			t.Fatalf("%s handled=%v, error=%v", name, handled, err)
		}
	}
	objectData := []byte{1, 0, 7, 0, 0, 0, 0, 0, 0, 0}
	toc := typeCodes(objectName)
	tests := []struct {
		world  *server.Server
		script string
		file   *cryptfile.CryptFile
	}{{world: first, script: "first"}, {world: second, script: "second"}}
	for i := range tests {
		test := &tests[i]
		scriptData := append(binary.LittleEndian.AppendUint32([]byte{1, 0}, uint32(len(test.script))), test.script...)
		payload := append(bytes.Clone(toc), objectData...)
		test.file = openPlainMapTestFile(t, append(payload, scriptData...))
		read(test.file, test.world, "ObjectTOC", len(toc))
	}
	// A third stream in the second world maps the same code to a different type.
	otherTOC := typeCodes(otherObjectName)
	read(openPlainMapTestFile(t, otherTOC), second, "ObjectTOC", len(otherTOC))
	for _, test := range tests {
		read(test.file, test.world, "ObjectData", len(objectData))
		read(test.file, test.world, "ScriptObject", 6+len(test.script))
		stage := &test.world.MapgenStaging
		if stage.Objects == nil || stage.Objects.Object.Server() != test.world || test.world.Objs.Alive != 1 {
			t.Fatal("decoded object was not allocated and staged by its world")
		}
		if got := int(stage.Objects.Object.TypeInd); got != test.world.Types.IndByID(objectName) {
			t.Errorf("staged object type %d is not %s in its world", got, objectName)
		}
		if stage.ScriptSize != uint32(len(test.script)) || string(stage.ScriptPayload) != test.script {
			t.Fatalf("script payload = %q (%d bytes), want %q", stage.ScriptPayload, stage.ScriptSize, test.script)
		}
	}
	if got := mapObjectTypeCode_42C2E0(1); got != 0x4321 {
		t.Errorf("legacy type code = %#x after scoped map reads", got)
	}
	if contents, err := os.ReadFile(datapath.Data(asm.NCobjName)); err != nil || string(contents) != "active map script" {
		t.Fatalf("active script file = %q, error = %v", contents, err)
	}
	if !bytes.Equal(nativePath, oldPath) {
		t.Fatal("prefab loading replaced the legacy script path")
	}

	shortName := append([]byte{1, 0, 1, 0, 7, 0, byte(len(objectName) + 4)}, objectName...)
	shortName = append(shortName, 0)
	file := openPlainMapTestFile(t, shortName)
	handled, err := dispatchMapSection_426EA0(file, &region, "ObjectTOC", uint32(len(shortName)), second, nil)
	if handled || !errors.Is(err, io.ErrUnexpectedEOF) || file.File != nil {
		t.Fatalf("truncated ObjectTOC: handled=%v, err=%v, file open=%v", handled, err, file.File != nil)
	}
}

func TestGeneratedMapWritesTheFinalizedWorldScript(t *testing.T) {
	oldFlags, oldData := noxflags.GetGame(), datapath.Data()
	root := t.TempDir()
	datapath.SetData(root)
	noxflags.SetGame(noxflags.GameMapGeneration)
	t.Cleanup(func() {
		datapath.SetData(oldData)
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})
	ordinary := prefabScriptStreamR318([]string{"OrdinaryMap"}, nil, 4, nil)
	if err := os.WriteFile(datapath.Data(asm.NCobjName), ordinary, 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"First%2%13%-29", "Second%0%-91%37", ""} {
		var scriptPath string
		var want []byte
		if name != "" {
			want = prefabScriptStreamR318([]string{name}, nil, 4, nil)
			scriptPath = filepath.Join(t.TempDir(), asm.NCobjName)
			if err := os.WriteFile(scriptPath, want, 0600); err != nil {
				t.Fatal(err)
			}
		}
		world := new(server.Server)
		world.MapgenWorkspace.Script = server.MapgenScriptWorkspace{ObjectPath: scriptPath, ReadyToSave: true}
		path := filepath.Join(t.TempDir(), "ScriptObject.section")
		file, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
		if err != nil {
			t.Fatal(err)
		}
		writeErr := mapSectionByName["ScriptObject"].transfer(file, nil, world)
		if closeErr := file.Close(); writeErr != nil || closeErr != nil {
			t.Fatalf("write section for %q: %v, close: %v", name, writeErr, closeErr)
		}
		wire := append(binary.LittleEndian.AppendUint32([]byte{1, 0}, uint32(len(want))), want...)
		if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, wire) {
			t.Fatalf("saved script for %q has %d bytes, want %d, read error %v", name, len(got), len(wire), err)
		}
	}
	if got, err := os.ReadFile(datapath.Data(asm.NCobjName)); err != nil || !bytes.Equal(got, ordinary) {
		t.Fatalf("saving a generated map changed the ordinary script, read error %v", err)
	}
}
