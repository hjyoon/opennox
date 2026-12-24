//go:build !server

package opennox

import (
	"encoding/binary"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func floorWorldSubtilePayload(version uint16, tile byte, subtiles ...server.FloorTileFields) []byte {
	data := floorWorldPayload(version, tile)
	if version == 3 {
		data = append(data[:len(data)-1], byte(len(subtiles)))
		for _, subtile := range subtiles {
			for _, word := range [...]int32{subtile.TileIndex, subtile.TileVariant, subtile.EdgeIndex, subtile.EdgeVariant} {
				data = binary.LittleEndian.AppendUint32(data, uint32(word))
			}
		}
		return data
	}
	data = append(data[:len(data)-3], byte(len(subtiles)))
	for _, subtile := range subtiles {
		data = append(data, byte(subtile.TileIndex))
		data = binary.LittleEndian.AppendUint16(data, uint16(subtile.TileVariant))
		data = append(data, byte(subtile.EdgeIndex), byte(subtile.EdgeVariant))
	}
	return binary.LittleEndian.AppendUint16(data, 0xffff)
}

func TestFloorMapRecyclesSubtilesInTheirWorld_422160(t *testing.T) {
	if !runIsolatedClientMapObjectTest(t, "NOX_TEST_FLOOR_SUBTILE_WORLD_CHILD") {
		return
	}
	guest, host := newClientMapObjectTestClient(t, "Floors"), newClientMapObjectTestClient(t, "Floors")
	for _, client := range []*Client{guest, host} {
		client.srv.Floor.Init()
		t.Cleanup(func() { legacy.FreeWorldFloorTiles_410FC0(client.srv.Server) })
	}
	guestEdges := []server.FloorTileFields{
		{TileIndex: 9, TileVariant: -3, EdgeIndex: 2, EdgeVariant: 4},
		{TileIndex: 12, TileVariant: 8, EdgeIndex: 4, EdgeVariant: 3},
	}
	hostEdges := []server.FloorTileFields{
		{TileIndex: 6, TileVariant: 4, EdgeIndex: 1, EdgeVariant: 1},
		{TileIndex: 11, TileVariant: -5, EdgeIndex: 3, EdgeVariant: 2},
	}
	dense := writeWallMapTestFile(t, wallMapTestSection{"FloorMap", floorWorldSubtilePayload(3, 7, guestEdges...)})
	sparse := writeWallMapTestFile(t, wallMapTestSection{"FloorMap", floorWorldSubtilePayload(4, 23, hostEdges...)})
	check := func(c *Client, expected []server.FloorTileFields) (first, second *server.FloorSubtile) {
		t.Helper()
		first = c.srv.Floor.Columns()[2][2].LowerEdges
		if first == nil || first.Next == nil || first.Next.Next != nil ||
			first.FloorTileFields != expected[0] || first.Next.FloorTileFields != expected[1] {
			t.Fatalf("FloorMap did not load its two subtiles in file order")
		}
		return first, first.Next
	}

	noxClient, noxServer = host, host.srv
	loadWallMapForTest(t, guest, dense, false)
	guestFirst, guestSecond := check(guest, guestEdges)
	legacy.ResetMapFloorTilesInWorld_4D14DD(guest.srv.Server)

	noxClient, noxServer = guest, guest.srv
	loadWallMapForTest(t, host, sparse, true)
	hostFirst, hostSecond := check(host, hostEdges)
	if hostFirst == guestFirst || hostFirst == guestSecond || hostSecond == guestFirst || hostSecond == guestSecond {
		t.Error("loading the host's FloorMap reused nodes released by the guest")
	}

	noxClient, noxServer = host, host.srv
	loadWallMapForTest(t, guest, dense, false)
	first, second := check(guest, guestEdges)
	if first != guestSecond || second != guestFirst {
		t.Error("the guest's reset should return both nodes to the guest in reverse list order")
	}
	check(host, hostEdges)
	assertMapSectionSave(t, guest.srv.Server, []wallMapTestSection{{"FloorMap", floorWorldSubtilePayload(4, 7, guestEdges...)}})

	batchSize := server.FloorSubtileBatchSize * unsafe.Sizeof(server.FloorSubtile{})
	if size, owned := alloc.AllocationSize(unsafe.Pointer(guestFirst)); !owned || size != batchSize {
		t.Fatal("the guest's first node should be backed by its native ten-node batch")
	}
	legacy.FreeWorldFloorTiles_410FC0(guest.srv.Server)
	if _, owned := alloc.AllocationSize(unsafe.Pointer(guestFirst)); owned {
		t.Fatal("freeing the guest's floor retained its native subtile batch")
	}
	if size, owned := alloc.AllocationSize(unsafe.Pointer(hostFirst)); !owned || size != batchSize {
		t.Fatal("freeing the guest's floor touched the host's native subtile batch")
	}
	check(host, hostEdges)
}
