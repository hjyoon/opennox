package legacy

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func TestMapScriptCallbacksWriteToTheOwningWorldsFile(t *testing.T) {
	active := newMapRecordTestWorld(t, "RoomCue")
	owner := newMapRecordTestWorld(t, "DoorCue")
	for _, name := range []string{"trigger", "hole", "monster", "npc"} {
		t.Run(name, func(t *testing.T) {
			obj := owner.NewObjectByTypeID("MapRecord")
			if obj == nil {
				t.Fatal("allocate map object")
			}
			defer owner.Objs.FreeObject(obj)
			obj.ScriptPickup.Func = -1
			want := server.ScriptCallback{Func: 2, Flags: 0x10293847}
			unset := server.ScriptCallback{Func: -1}
			dir := t.TempDir()
			sentinel := cryptFileGlobal236(t, filepath.Join(dir, "other.bin"), cryptfile.WriteOnly, -1)
			setObjectMapRuntimeGlobals4F4530(t, sentinel, 0)
			GetServer = func() Server { return &objectMapLegacyServer4F4530{srv: active} }
			path := filepath.Join(dir, "object.bin")
			file, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			switch name {
			case "trigger":
				data := &server.TriggerUpdateData{
					ScriptActivate: want, ScriptDeactivate: unset, ScriptCollide: unset,
				}
				obj.UpdateData = unsafe.Pointer(data)
				if status := Nox_xxx_UnitTriggerXferNative4F4E50(file, obj); status != 1 {
					t.Fatalf("trigger transfer returned %d", status)
				}
			case "hole":
				data := &server.HoleCollideData{Script: want}
				obj.CollideData = unsafe.Pointer(data)
				if status := Nox_xxx_XFerHoleNative4F51D0(file, obj); status != 1 {
					t.Fatalf("hole transfer returned %d", status)
				}
			case "monster", "npc":
				var data server.MonsterUpdateData
				for _, callback := range creatureMapPreludeFixtureCallbacks(&data) {
					*callback = unset
				}
				data.ScriptEnemySighted = want
				if err := transferCreatureMapPrelude528E38(file, obj, &data, obj.MapScriptCallbackNames(), 63, name == "npc"); err != nil {
					t.Fatal(err)
				}
			}
			if err := file.Close(); err != nil {
				t.Fatal(err)
			}
			wire, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Count(wire, scriptHandlerNameRecordForTest("DoorCue", want.Flags)) != 1 ||
				bytes.Contains(wire, []byte("RoomCue")) || sentinel.File.Written() != 0 {
				t.Fatalf("callback bytes = %x; other file has %d bytes", wire, sentinel.File.Written())
			}
		})
	}
}

func TestMapPolygonResolvesNamesInItsWorld(t *testing.T) {
	active := newMapRecordTestWorld(t, "RoomCue")
	owner := newMapRecordTestWorld(t, "DoorCue")
	wire := append(scriptHandlerNameRecordForTest("DoorCue", 17), scriptHandlerNameRecordForTest("RoomCue", 21)...)
	path := filepath.Join(t.TempDir(), "polygon-callbacks.bin")
	if err := os.WriteFile(path, wire, 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	setObjectMapRuntimeGlobals4F4530(t, nil, 0)
	GetServer = func() Server { return &objectMapLegacyServer4F4530{srv: active} }
	polygon := &mapPolygonRecord{}
	if err := mapPolygonHandlers(file, polygon, nil, owner); err != nil {
		t.Fatal(err)
	}
	want := [2]server.ScriptCallback{{Func: 2, Flags: 17}, {Func: -1, Flags: 21}}
	if polygon.Handlers != want {
		t.Fatalf("polygon callbacks = %+v, want %+v", polygon.Handlers, want)
	}
}

var mapGeneratorWorldFixture struct {
	register sync.Once
	token    byte
}

func TestMonsterGeneratorTransferUsesOwningWorld(t *testing.T) {
	templateXfer := unsafe.Pointer(&mapGeneratorWorldFixture.token)
	mapGeneratorWorldFixture.register.Do(func() {
		server.RegisterObjectXferGo("MapGeneratorWorldFixture", templateXfer, func(obj *server.Object, _ unsafe.Pointer) int32 {
			marker, err := cryptfile.Global().ReadU8()
			if err != nil {
				return 0
			}
			obj.StateFrame = uint32(marker)
			return 1
		})
	})
	active := newMapRecordTestWorld(t, "RoomCue")
	owner := newMapRecordTestWorld(t, "DoorCue")
	for _, world := range []*server.Server{active, owner} {
		world.Types.ByID("VisibleChild").Xfer = templateXfer
	}
	obj := owner.NewObjectByTypeID("MapRecord")
	if obj == nil {
		t.Fatal("allocate monster generator")
	}
	data := &server.MonsterGenUpdateData{}
	obj.UpdateData = unsafe.Pointer(data)
	obj.ScriptPickup.Func = -1

	wire := binary.LittleEndian.AppendUint16(nil, 63)
	wire = binary.LittleEndian.AppendUint16(wire, 64)
	wire = append(wire, make([]byte, 17)...) // Compact base record.
	wire = append(wire, 3, 11, 12, 13, 2, 5)
	wire = binary.LittleEndian.AppendUint32(wire, 0x61626364)
	wire = append(wire, scriptHandlerNameRecordForTest("DoorCue", 0x11223344)...)
	for i := range 3 {
		wire = append(wire, scriptHandlerNameRecordForTest("", uint32(i+20))...)
	}
	wire = append(wire, 2, 0, 1, byte(len("VisibleChild")))
	wire = append(wire, "VisibleChild"...)
	wire = binary.LittleEndian.AppendUint16(wire, 0x1122)
	wire = binary.LittleEndian.AppendUint32(wire, 0) // Aligned length.
	wire = append(wire, 0xe1, 3, 21, 22, 23)
	wire = binary.LittleEndian.AppendUint32(wire, 0x81828384)
	wire = append(wire, 0xca)
	dir := t.TempDir()
	path := filepath.Join(dir, "generator.bin")
	if err := os.WriteFile(path, wire, 0o600); err != nil {
		t.Fatal(err)
	}
	cf := cryptFileGlobal236(t, path, cryptfile.ReadOnly, -1)
	otherPath := filepath.Join(dir, "other.bin")
	if err := os.WriteFile(otherPath, []byte{0x91}, 0o600); err != nil {
		t.Fatal(err)
	}
	other := cryptFileGlobal236(t, otherPath, cryptfile.ReadOnly, -1)
	setObjectMapRuntimeGlobals4F4530(t, other, 0)
	GetServer = func() Server { return &objectMapLegacyServer4F4530{srv: active} }
	if status := Nox_xxx_XFerMonsterGenNative4F7130(cf, obj); status != 1 {
		t.Fatalf("monster generator returned %d", status)
	}
	template := data.SpawnTemplates[4]
	if template == nil || template.Server() != owner || template.StateFrame != 0xe1 {
		t.Fatalf("template %v came from a different world or record", template)
	}
	if data.ScriptDamage != (server.ScriptCallback{Func: 2, Flags: 0x11223344}) {
		t.Fatalf("damage callback = %+v", data.ScriptDamage)
	}
	if data.QuestSpawnRate != [3]uint8{21, 22, 23} || data.SpawnTriggerFlags != 0x81828384 {
		t.Fatalf("generator suffix = %v, %#x", data.QuestSpawnRate, data.SpawnTriggerFlags)
	}
	if got, err := cf.ReadU8(); got != 0xca || err != nil {
		t.Fatalf("next byte = %#x, %v", got, err)
	}
	if got, err := other.ReadU8(); got != 0x91 || err != nil || cryptfile.Global() != other {
		t.Fatalf("active file changed: next byte = %#x, %v", got, err)
	}
}
