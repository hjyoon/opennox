package legacy

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func newMapRecordTestWorld(t *testing.T, callback string) *server.Server {
	t.Helper()
	world := server.New(nil, nil, strman.New())
	t.Cleanup(world.Close)
	world.FreeObjectTypes()
	t.Cleanup(world.FreeObjectTypes)
	for _, name := range []string{"MapRecord", "VisibleChild", "HiddenChild"} {
		if err := world.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatal(err)
		}
	}
	if !world.Objs.Init(5) {
		t.Fatal("allocate map record fixtures")
	}
	code := bytes.Replace(scriptHandlerNameTestProgram(), []byte("DoorCue"), []byte(callback), 1)
	if err := world.NoxScriptVM.ReadScript(bytes.NewReader(code)); err != nil {
		t.Fatal(err)
	}
	return world
}

func TestMapObjectRecordAllocatesScriptIDInItsWorld(t *testing.T) {
	active := newMapRecordTestWorld(t, "RoomCue")
	owner := newMapRecordTestWorld(t, "DoorCue")
	for _, tc := range []struct {
		name    string
		version uint16
		size    int
	}{{"modern", 64, 17}, {"legacy", 60, 29}} {
		t.Run(tc.name, func(t *testing.T) {
			// Empty scalar fields, no ID, no inventory, and no owned records.
			wire := append(binary.LittleEndian.AppendUint16(nil, tc.version), make([]byte, tc.size)...)
			path := filepath.Join(t.TempDir(), "map-record.bin")
			if err := os.WriteFile(path, wire, 0o600); err != nil {
				t.Fatal(err)
			}
			cf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
			if err != nil {
				t.Fatal(err)
			}
			defer cf.Close()
			setObjectMapRuntimeGlobals4F4530(t, cf, 0)
			GetServer = func() Server { return &objectMapLegacyServer4F4530{srv: active} }
			obj := owner.NewObjectByTypeID("MapRecord")
			if obj == nil {
				t.Fatal("allocate map record")
			}
			defer owner.Objs.FreeObject(obj)
			owner.Objs.SetLastObjectScriptID(123)
			active.Objs.SetLastObjectScriptID(912)
			if result := transferMapObjectRecordRuntime_4F4530(cf, obj, 40); result != 1 {
				t.Fatalf("object transfer = %d", result)
			}
			if obj.ScriptIDVal != 123 || owner.Objs.LastObjectScriptID() != 124 || active.Objs.LastObjectScriptID() != 912 {
				t.Fatalf("script ID = %d, owning counter = %d, active counter = %d", obj.ScriptIDVal,
					owner.Objs.LastObjectScriptID(), active.Objs.LastObjectScriptID())
			}
		})
	}
}

func TestMapObjectRecordChecksItsWorldTypeDefaults(t *testing.T) {
	active := newMapRecordTestWorld(t, "RoomCue")
	active.Types.ByID("MapRecord").DefaultXStatusFlags = 2
	owner := newMapRecordTestWorld(t, "DoorCue")
	obj := owner.NewObjectByTypeID("MapRecord")
	if obj == nil {
		t.Fatal("allocate map record")
	}
	obj.ScriptPickup.Func = -1
	path := filepath.Join(t.TempDir(), "map-record.bin")
	cf := cryptFileGlobal236(t, path, cryptfile.WriteOnly, -1)
	setObjectMapRuntimeGlobals4F4530(t, cf, 0)
	GetServer = func() Server { return &objectMapLegacyServer4F4530{srv: active} }
	if result := transferMapObjectRecordRuntime_4F4530(cf, obj, 40); result != 1 {
		t.Fatalf("object transfer = %d", result)
	}
	if err := cf.Close(); err != nil {
		t.Fatal(err)
	}
	wire, err := os.ReadFile(path)
	if err != nil || len(wire) != 19 || wire[18] != 0 {
		t.Fatalf("record with the owning type's default flags = %x, error %v", wire, err)
	}
}

func TestMapObjectRecordWritesItsWorldAndFile(t *testing.T) {
	active := newMapRecordTestWorld(t, "RoomCue")
	owner := newMapRecordTestWorld(t, "DoorCue")
	active.SetFrame(500)
	owner.SetFrame(101)
	active.Types.ByID("VisibleChild").Icon = -1
	active.Types.ByID("HiddenChild").Icon = 1
	owner.Types.ByID("VisibleChild").Icon = 1
	owner.Types.ByID("HiddenChild").Icon = -1
	base := owner.NewObjectByTypeID("MapRecord")
	visible := owner.NewObjectByTypeID("VisibleChild")
	hidden := owner.NewObjectByTypeID("HiddenChild")
	if base == nil || visible == nil || hidden == nil {
		t.Fatal("allocate map record")
	}
	base.OwnedFirst, visible.OwnedNext = visible, hidden
	base.ObjFlags |= object.FlagTransient
	base.ScriptIDVal = 1100
	visible.ScriptIDVal, hidden.ScriptIDVal = 1200, 1300
	base.StateFrame = 148
	base.ScriptPickup = server.ScriptCallback{Flags: 0x10293847, Func: 2}

	path := filepath.Join(t.TempDir(), "map-record.bin")
	cf, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer cf.Close()
	global := cryptFileGlobal236(t, filepath.Join(t.TempDir(), "other.bin"), cryptfile.WriteOnly, -1)
	setObjectMapRuntimeGlobals4F4530(t, global, active.Frame())
	GetServer = func() Server { return &objectMapLegacyServer4F4530{srv: active} }
	oldIcon := ObjectTypeHasIcon_4E3B80
	ObjectTypeHasIcon_4E3B80 = func(typeIndex int) bool { return active.Types.ByInd(typeIndex).Icon != -1 }
	t.Cleanup(func() { ObjectTypeHasIcon_4E3B80 = oldIcon })
	if result := transferMapObjectRecordRuntime_4F4530(cf, base, 40); result != 1 {
		t.Fatalf("object transfer = %d", result)
	}
	if err := cf.Close(); err != nil {
		t.Fatal(err)
	}

	wire, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var want []byte
	u16 := func(value uint16) { want = binary.LittleEndian.AppendUint16(want, value) }
	u32 := func(value uint32) { want = binary.LittleEndian.AppendUint32(want, value) }
	u16(64)
	u32(base.Extent)
	u32(1100)
	u32(0) // X
	u32(0) // Y
	want = append(want, 0xff)
	u32(uint32(base.ObjFlags) & objectMapFlagsMask4F4530)
	want = append(want, 0, 0, 0) // Empty ID, team, and inventory.
	u16(1)
	u32(1200)
	u32(base.XStatusFlags & objectMapStatusMask4F4530)
	u16(1)
	u32(uint32(len("DoorCue")))
	want = append(want, "DoorCue"...)
	u32(0x10293847)
	u32(47)
	if !bytes.Equal(wire, want) || global.File.Written() != 0 {
		t.Fatalf("map record bytes = %x, want %x; other file has %d bytes", wire, want, global.File.Written())
	}

	reader, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	loaded := owner.NewObjectByTypeID("MapRecord")
	if loaded == nil {
		t.Fatal("allocate loaded map record")
	}
	loaded.ScriptPickup.Func = -1
	if result := transferMapObjectRecordRuntime_4F4530(reader, loaded, 40); result != 1 {
		t.Fatalf("object transfer = %d", result)
	}
	if loaded.ScriptPickup != base.ScriptPickup || loaded.LifetimeStartFrame != 47 || global.File.Written() != 0 {
		t.Fatalf("loaded callback = %+v, remaining frames = %d, other file has %d bytes",
			loaded.ScriptPickup, loaded.LifetimeStartFrame, global.File.Written())
	}
}
