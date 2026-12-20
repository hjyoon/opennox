package legacy

import (
	"math"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/libs/types"
)

func TestWorldTile411160BeforeCellBoundary(t *testing.T) {
	var cells [6][6]worldTileCell411160
	var rows [6]*worldTileCell411160
	for i := range rows {
		rows[i] = &cells[i][0]
	}
	cells[2][4].lower.TileIndex = 6
	cells[2][5].lower.TileIndex = 3
	cells[4][2].upper.TileIndex = 6
	cells[5][2].upper.TileIndex = 4
	cells[1][2].upper.TileIndex = 12

	oldHead := worldOwnerStorage.floorTileRows_85B7C0
	worldOwnerStorage.floorTileRows_85B7C0 = unsafe.Pointer(&rows)
	defer func() {
		worldOwnerStorage.floorTileRows_85B7C0 = oldHead
		runtime.KeepAlive(&rows)
	}()

	// 00411160 sees lava in both triangles immediately before the boundary.
	before := math.Nextafter32(218.5, 0)
	for _, tc := range []struct {
		point types.Pointf
		tile  int
	}{
		{types.Ptf(92, before), 6},
		{types.Ptf(before, 92), 6},
		{types.Ptf(92, 218.5), 6},
		{types.Ptf(218.5, 92), 6},
		{types.Ptf(math.Nextafter32(80.5, 0), 92), -1},
		{types.Ptf(80.5, 92), 12},
	} {
		if got := Nox_xxx_tileNFromPoint_411160(tc.point); got != tc.tile {
			t.Errorf("tile at %v = %d, want %d", tc.point, got, tc.tile)
		}
	}
}
