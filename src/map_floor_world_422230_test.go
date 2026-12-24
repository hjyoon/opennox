//go:build !server

package opennox

import (
	"encoding/binary"
	"testing"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy"
)

func floorWorldPayload(version uint16, tile byte) []byte {
	payload := binary.LittleEndian.AppendUint16(nil, version)
	for _, field := range [...]uint32{2, 2, 1, 1} {
		payload = binary.LittleEndian.AppendUint32(payload, field)
	}
	if version == 3 {
		payload = append(payload, 2) // Lower layer, dense cell.
		for _, field := range [...]uint32{uint32(tile), 5, 255, 0} {
			payload = binary.LittleEndian.AppendUint32(payload, field)
		}
		return append(payload, 0)
	}
	payload = binary.LittleEndian.AppendUint16(payload, 0x0282) // Column 2, lower layer of row 2.
	payload = append(payload, tile, 5, 0, 255, 0, 0)
	return binary.LittleEndian.AppendUint16(payload, 0xffff)
}

func TestFloorMapUsesLoadingWorld_422230(t *testing.T) {
	if !runIsolatedClientMapObjectTest(t, "NOX_TEST_FLOOR_MAP_WORLD_CHILD") {
		return
	}
	guest, host := newClientMapObjectTestClient(t, "Floors"), newClientMapObjectTestClient(t, "Floors")
	for _, client := range []*Client{guest, host} {
		client.srv.Floor.Init()
		t.Cleanup(func() { legacy.FreeWorldFloorTiles_410FC0(client.srv.Server) })
	}
	dense := writeWallMapTestFile(t, wallMapTestSection{"FloorMap", floorWorldPayload(3, 7)})
	sparse := writeWallMapTestFile(t, wallMapTestSection{"FloorMap", floorWorldPayload(4, 23)})
	noxClient, noxServer = host, host.srv
	loadWallMapForTest(t, guest, dense, false)
	point := types.Ptf(113, 121) // Lower layer of column 2, row 2.
	if got := legacy.FloorTileAtPointInWorld_411160(guest.srv.Server, point); got != 7 {
		t.Fatalf("dense floor lookup = %d, want 7", got)
	}
	noxClient, noxServer = guest, guest.srv
	loadWallMapForTest(t, host, sparse, true)
	if got := legacy.Nox_xxx_tileNFromPoint_411160(point); got != 7 {
		t.Errorf("loading the host map changed the guest's floor to %d, want 7", got)
	}
	noxClient, noxServer = host, host.srv
	if got := legacy.Nox_xxx_tileNFromPoint_411160(point); got != 23 {
		t.Errorf("sparse floor lookup = %d, want 23", got)
	}
	assertMapSectionSave(t, guest.srv.Server, []wallMapTestSection{{"FloorMap", floorWorldPayload(4, 7)}})
	noxClient, noxServer = guest, guest.srv
	assertMapSectionSave(t, host.srv.Server, []wallMapTestSection{{"FloorMap", floorWorldPayload(4, 23)}})

	noxClient, noxServer = host, host.srv
	empty := writeWallMapTestFile(t, wallMapTestSection{"FloorMap", []byte{4, 0}})
	loadWallMapForTest(t, guest, empty, false)
	assertMapSectionSave(t, guest.srv.Server, []wallMapTestSection{{"FloorMap", []byte{4, 0}}})
	legacy.ResetMapFloorTilesInWorld_4D14DD(guest.srv.Server)
	if got := legacy.FloorTileAtPointInWorld_411160(guest.srv.Server, point); got != 255 {
		t.Errorf("reset left guest tile %d, want 255", got)
	}
	if got := legacy.Nox_xxx_tileNFromPoint_411160(point); got != 23 {
		t.Errorf("empty load or reset changed host tile to %d, want 23", got)
	}
}
