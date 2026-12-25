package legacy

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func TestMapOwnershipRecordsStayInTheirWorld(t *testing.T) {
	for _, clearSecond := range []bool{false, true} {
		name := "resolve both"
		if clearSecond {
			name = "clear second world"
		}
		t.Run(name, func(t *testing.T) {
			first := newMapRecordTestWorld(t, "DoorCue")
			second := newMapRecordTestWorld(t, "RoomCue")
			firstParent, firstA, firstB := mapOwnershipTestObjects(t, first)
			secondParent, secondA, secondB := mapOwnershipTestObjects(t, second)
			setObjectMapRuntimeGlobals4F4530(t, nil, 0)
			GetServer = func() Server { return &objectMapLegacyServer4F4530{srv: first} }
			for _, world := range []*server.Server{first, second} {
				if !world.Map.PendingOwnership.Initialize_516EE0() {
					t.Fatal("initialize pending ownership")
				}
			}

			readMapOwnershipTestRecord(t, firstParent, 64, 200)
			readMapOwnershipTestRecord(t, secondParent, 60, 300)
			if clearSecond {
				second.Map.PendingOwnership.Clear_516F30()
			}
			restoreMapObjectOwnership_516FC0(first)
			if firstA.Owner() != firstParent || firstB.Owner() != nil ||
				secondA.Owner() != nil || secondB.Owner() != nil {
				t.Fatal("resolving the first world consumed or linked records from the second world")
			}
			restoreMapObjectOwnership_516FC0(second)
			var want *server.Object
			if !clearSecond {
				want = secondParent
			}
			if secondA.Owner() != nil || secondB.Owner() != want {
				t.Fatal("the second world did not resolve its own pending ownership")
			}
		})
	}
}

func mapOwnershipTestObjects(t *testing.T, world *server.Server) (*server.Object, *server.Object, *server.Object) {
	t.Helper()
	parent := world.NewObjectByTypeID("MapRecord")
	childA := world.NewObjectByTypeID("VisibleChild")
	childB := world.NewObjectByTypeID("HiddenChild")
	if parent == nil || childA == nil || childB == nil {
		t.Fatal("allocate ownership fixtures")
	}
	parent.ScriptPickup.Func = -1
	parent.ScriptIDVal, childA.ScriptIDVal, childB.ScriptIDVal = 100, 200, 300
	parent.ObjNext, childA.ObjNext = childA, childB
	world.Objs.SetObjects(parent)
	return parent, childA, childB
}

func readMapOwnershipTestRecord(t *testing.T, parent *server.Object, baseVersion uint16, childID uint32) {
	t.Helper()
	wire := binary.LittleEndian.AppendUint16(nil, baseVersion)
	u32 := func(value uint32) { wire = binary.LittleEndian.AppendUint32(wire, value) }
	u32(0) // Extent.
	if baseVersion >= 61 {
		u32(uint32(parent.ScriptIDVal))
		u32(0) // X
		u32(0) // Y
		wire = append(wire, 0xff)
		u32(0)                       // Flags.
		wire = append(wire, 0, 0, 0) // Empty ID, team, and inventory.
	} else {
		u32(0) // Flags.
		u32(0) // X
		u32(0) // Y
		wire = append(wire, 0, 0, 0)
		u32(uint32(parent.ScriptIDVal))
	}
	wire = binary.LittleEndian.AppendUint16(wire, 1)
	u32(childID)
	u32(0) // Object status.
	if baseVersion >= 63 {
		wire = binary.LittleEndian.AppendUint16(wire, 1) // Callback version.
		u32(0)                                           // No callback name.
		u32(0)                                           // Callback flags.
	}
	if baseVersion >= 64 {
		u32(0) // Remaining frames.
	}
	path := filepath.Join(t.TempDir(), "ownership-record.bin")
	if err := os.WriteFile(path, wire, 0o600); err != nil {
		t.Fatal(err)
	}
	file, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if status := transferMapObjectRecordRuntime_4F4530(file, parent, 40); status != 1 {
		t.Fatalf("map transfer = %d", status)
	}
}
