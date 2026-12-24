//go:build !server

package opennox

import (
	"encoding/binary"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestFloorEdgeDefinitionFollowsFloorWorld_411850(t *testing.T) {
	if !runIsolatedClientMapObjectTest(t, "NOX_TEST_FLOOR_EDGE_DEFINITION_WORLD_CHILD") {
		return
	}
	legacy.InitBlobData()
	previous := noxServer
	t.Cleanup(func() { noxServer = previous })
	load := func(name string, extentX byte) *Server {
		t.Helper()
		world := &Server{Server: server.NewHigh(nil, nil, nil)}
		t.Cleanup(world.Close)
		world.Floor.Init()
		t.Cleanup(world.Floor.Free)
		cell := &world.Floor.Columns()[2][2]
		cell.LayerFlags = 2
		cell.Lower.TileIndex = 2
		cell.LowerEdges = &server.FloorSubtile{FloorTileFields: server.FloorTileFields{TileIndex: 9, EdgeVariant: 3}}

		noxServer = world
		wire := binary.LittleEndian.AppendUint32(nil, 0x45444745) // EDGE
		wire = binary.LittleEndian.AppendUint32(wire, 1)
		wire = append(wire, byte(len(name)))
		wire = append(wire, name...)
		wire = binary.LittleEndian.AppendUint32(wire, 8)
		wire = binary.LittleEndian.AppendUint32(wire, 0)
		wire = append(wire, 0, 0, 4, 0, 3, extentX)
		wire = binary.LittleEndian.AppendUint32(wire, 0x454E4420) // END
		data, _ := alloc.CloneSlice(wire)
		file := binfile.NewMemFile(unsafe.Pointer(&data[0]), len(data))
		defer file.Free()
		if err := loadGameDataSections_4154F8(file, make([]byte, 256*1024)); err != nil {
			t.Fatal(err)
		}
		return world
	}
	point := types.Ptf(113, 121)
	check := func(world *Server, want int) {
		t.Helper()
		if got := legacy.FloorTileAtPointInWorld_411160(world.Server, point); got != want {
			t.Errorf("tile from edge 0 variant 3 = %d, want %d", got, want)
		}
	}
	first := load("WoodEdge", 3)
	check(first, 9)
	second := load("WaterEdge", 5)
	check(second, 2)
	check(first, 9)
}
