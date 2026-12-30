//go:build cgo

package legacy

import (
	"os"
	"os/exec"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestWOLWorldRegionsLoadFromNativePointers(t *testing.T) {
	const child = "OPENNOX_TEST_WOL_WORLD_REGIONS"
	if os.Getenv(child) != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestWOLWorldRegionsLoadFromNativePointers$", "-test.count=1")
		cmd.Env = append(os.Environ(), child+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated world region load: %v\n%s", err, out)
		}
		return
	}
	InitBlobData()
	const data, world = 0x587000, 0x5D4594
	const polygonBase = 552228
	const recordSize, polygonSize = 16, 140
	SetConnectionMode_43AF50(1)
	loadLobbyMapGeometry_49FDB0(-1)
	loadLobbyMapGeometry_49FDB0(4)
	if legacyWords.lobbyMapGeometryLoaded_713250 != 0 {
		t.Fatal("invalid regions prevented loading a later valid region")
	}
	for _, tc := range []struct {
		name                          string
		mode, region                  int
		recordBase, count, vertexBase int
	}{
		{"local", 0, 0, 165744, 17, 165104},
		{"internet region 0", 1, 0, 166032, 5, 165360},
		{"internet region 1", 1, 1, 166112, 4, 165456},
		{"internet region 2", 1, 2, 166192, 5, 165552},
		{"internet region 3", 1, 3, 166272, 3, 165648},
	} {
		t.Run(tc.name, func(t *testing.T) {
			SetConnectionMode_43AF50(tc.mode)
			loadLobbyMapGeometry_49FDB0(int32(tc.region))
			t.Cleanup(func() { sub_49FF20() })
			for i := range tc.count {
				record := uintptr(tc.recordBase + i*recordSize)
				polygon := uintptr(polygonBase + (i+1)*polygonSize)
				name := GoStringP(*memmap.PtrPtr(data, record+12))
				got := GoStringP(memmap.PtrOff(world, polygon+4))
				count := memmap.Uint16(world, polygon+128)
				if name == "" || got != name || count != uint16(memmap.Int8(data, record)) {
					t.Fatalf("polygon %d = %q with %d vertices, want %q with %d", i, got, count, name, memmap.Int8(data, record))
				}
				polygonIndex := uint32(i + 1)
				indices := (mapPolygonTable{}).vertexIndices(mapPolygonByIndex(polygonIndex), polygonIndex)
				if len(indices) != int(count) {
					t.Fatalf("polygon %d has %d vertex indices, want %d", i, len(indices), count)
				}
				for j, index := range indices {
					vertex := mapPolygonVertexByIndex(index)
					offset := uintptr(tc.vertexBase + 8*int(memmap.Int8(data, record+1+uintptr(j))))
					if vertex.X != memmap.Float32(data, offset) || vertex.Y != memmap.Float32(data, offset+4) {
						t.Fatalf("polygon %d vertex %d took coordinates from the wrong table", i, j)
					}
				}
			}
			loadLobbyMapGeometry_49FDB0(int32(tc.region))
			if duplicate := memmap.Uint32(world, uintptr(polygonBase+(tc.count+1)*polygonSize+84)); duplicate != 0 {
				t.Fatal("already loaded world regions were appended again")
			}
		})
	}
}
