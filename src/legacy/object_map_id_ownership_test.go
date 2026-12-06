package legacy

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestMapObjectIDOwnershipThroughLoadAndQualification(t *testing.T) {
	srv := server.New(nil, nil, strman.New())
	t.Cleanup(srv.Close)
	srv.FreeObjectTypes()
	t.Cleanup(srv.FreeObjectTypes)
	if err := srv.Types.ReadObjectType(&things.Thing{Name: "MapIDFixture"}); err != nil {
		t.Fatal(err)
	}
	if !srv.Objs.Init(1) {
		t.Fatal("allocate object slot")
	}

	oldGetServer, oldGameFlags := GetServer, noxflags.GetGame()
	oldObjectHead, oldWaypointHead := mapStaging.objectHead, mapStaging.waypointHead
	GetServer = func() Server { return &objectMapLegacyServer4F4530{srv: srv} }
	noxflags.ResetGame()
	mapStaging.waypointHead = nil
	t.Cleanup(func() {
		GetServer = oldGetServer
		noxflags.ResetGame()
		noxflags.SetGame(oldGameFlags)
		mapStaging.objectHead, mapStaging.waypointHead = oldObjectHead, oldWaypointHead
	})

	obj := srv.NewObjectByTypeID("MapIDFixture")
	if obj == nil {
		t.Fatal("create fixture")
	}
	readID := func(obj *server.Object, version int32, id string) unsafe.Pointer {
		t.Helper()
		path := filepath.Join(t.TempDir(), "object.bin")
		if err := os.WriteFile(path, mapObjectIDRecordFixture(version, id), 0o600); err != nil {
			t.Fatal(err)
		}
		cf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
		if err != nil {
			t.Fatal(err)
		}
		defer cf.Close()
		if got := transferMapObjectRecordRuntime_4F4530(cf, obj, version); got != 1 || obj.ID() != id {
			t.Fatalf("read version %d result=%d ID=%q, want %q", version, got, obj.ID(), id)
		}
		return obj.IDPtr
	}
	assertReleased := func(pointer unsafe.Pointer, stage string) {
		t.Helper()
		if alloc.TryFreePtr(pointer) {
			t.Errorf("%s left a map object ID allocated", stage)
		}
	}
	qualify := func(placement int32, expected string) {
		t.Helper()
		mapStaging.objectHead = &mapStagedObject{object: obj}
		obj.ObjFlags |= object.Flags(scriptCallbackMarkedFlag542BF0)
		scriptCallbackQualifyNative542BF0(placement, 0, 0)
		if id := obj.ID(); id != expected {
			t.Fatalf("qualified ID = %q, want %q", id, expected)
		}
	}

	first := readID(obj, 10, "old-object")
	second := readID(obj, 61, "modern-object")
	assertReleased(first, "modern record replacement")
	if readID(obj, 10, "") != second {
		t.Fatal("empty ID record replaced the existing buffer")
	}
	qualify(23, "%23")
	assertReleased(second, "script qualification")
	qualified := obj.IDPtr

	borrowed, _ := alloc.CString("borrowed")
	borrowedPointer := unsafe.Pointer(borrowed)
	obj.IDPtr = borrowedPointer
	qualify(-5, "borrowed%-5")
	assertReleased(qualified, "qualification after a borrowed ID was bound")
	if !alloc.TryFreePtr(borrowedPointer) {
		t.Error("qualification released the borrowed ID")
	}

	finalID := obj.IDPtr
	netCode := obj.NetCode
	srv.Objs.FreeObject(obj)
	assertReleased(finalID, "object deletion")
	mapStaging.objectHead = nil
	reused := srv.NewObjectByTypeID("MapIDFixture")
	if reused != obj || reused.NetCode != netCode || reused.IDPtr != nil {
		t.Fatal("reused slot did not retain its net code and reset its ID")
	}
	shutdownID := readID(reused, 61, "shutdown")
	srv.Objs.FreeObjects()
	assertReleased(shutdownID, "pool teardown")
}

func mapObjectIDRecordFixture(version int32, id string) []byte {
	var data []byte
	if version == 61 {
		data = binary.LittleEndian.AppendUint16(data, 61)
		data = binary.LittleEndian.AppendUint32(data, 1) // Extent.
		data = binary.LittleEndian.AppendUint32(data, 1) // Script ID.
		data = append(data, make([]byte, 8)...)
		data = append(data, 1) // Extended record present.
		data = binary.LittleEndian.AppendUint32(data, uint32(object.FlagEnabled))
	} else {
		data = binary.LittleEndian.AppendUint32(data, 1) // Extent.
		data = binary.LittleEndian.AppendUint32(data, uint32(object.FlagEnabled))
		data = append(data, make([]byte, 8)...)
	}
	data = append(data, byte(len(id)))
	data = append(data, id...)
	if version == 61 {
		data = append(data, make([]byte, 8)...) // Team, inventory count, owned count and status.
	}
	return data
}
