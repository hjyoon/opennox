package opennox

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func openPlainMapTestFile(t *testing.T, contents []byte) *cryptfile.CryptFile {
	t.Helper()
	path := filepath.Join(t.TempDir(), "objects.map")
	if err := os.WriteFile(path, contents, 0600); err != nil {
		t.Fatal(err)
	}
	mapFile, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { mapFile.Close() })
	return mapFile
}

func TestServerMapObjectDataVersionUsesSignedWord(t *testing.T) {
	for _, version := range []uint16{0, 1, 2, 0x7fff, 0x8000, 0xffff} {
		var contents [4]byte
		binary.LittleEndian.PutUint16(contents[:2], version)
		mapFile := openPlainMapTestFile(t, contents[:])
		if err := transferServerMapObjectData_504CF0(mapFile, nil); (err != nil) != (int16(version) > 1) {
			t.Errorf("ObjectData version %#04x returned %v", version, err)
		}
	}
}

func TestServerMapObjectDataClosesFileWhenObjectPoolIsFull(t *testing.T) {
	base := server.New(nil, nil, strman.New())
	t.Cleanup(base.Close)
	base.FreeObjectTypes()
	t.Cleanup(base.FreeObjectTypes)
	if err := base.Types.ReadObjectType(&things.Thing{Name: "MapObjectTest"}); err != nil {
		t.Fatal(err)
	}
	if !base.Objs.Init(1) {
		t.Fatal("initialize object pool")
	}
	t.Cleanup(base.Objs.FreeObjects)
	objectType := base.Types.ByID("MapObjectTest")
	if base.Objs.NewObject(objectType) == nil {
		t.Fatal("allocate the only slot")
	}
	oldServer, oldCodes := noxServer, mapObjectTypeCodes_6896C0
	noxServer = &Server{Server: base}
	mapObjectTypeCodes_6896C0 = make([]uint16, base.Types.Count())
	setMapObjectTypeCode_42C310(objectType.Ind(), 7)
	t.Cleanup(func() { noxServer, mapObjectTypeCodes_6896C0 = oldServer, oldCodes })

	// Signed version 1, type code 7, aligned length 0 and the terminator.
	mapFile := openPlainMapTestFile(t, []byte{1, 0, 7, 0, 0, 0, 0, 0, 0, 0})
	err := transferServerMapObjectData_504CF0(mapFile, nil)
	if err == nil || !strings.Contains(err.Error(), "cannot allocate map object") {
		t.Fatalf("ObjectData read error = %v", err)
	}
	if mapFile.File != nil {
		t.Error("object allocation failure left the map file open")
	}
}

func TestServerMapObjectDataRegionUsesPE32Coordinates(t *testing.T) {
	wideRegion := ntype.MapRegionCorners{
		West:  ntype.Point32{Y: math.MinInt32},
		East:  ntype.Point32{X: math.MaxInt32},
		South: ntype.Point32{Y: math.MaxInt32},
	}
	if !mapRegionContainsPoint_4280E0(ntype.Point32{Y: math.MaxInt32}, &wideRegion) {
		t.Error("the original west-edge calculation wraps to -1")
	}
	min := ntype.Point32{X: math.MinInt32}
	singlePoint := ntype.MapRegionCorners{North: min, West: min, East: min, South: min}
	obj := new(server.Object)
	obj.WorldPosition.X = 0x1p31
	if !mapSaveRegionContainsObject_504D52(&singlePoint, obj) {
		t.Error("the original x87 conversion maps out-of-range input to MinInt32")
	}
}

func TestServerMapObjectDataRegionUsesNativePlacementOrigin(t *testing.T) {
	corners := ntype.MapRegionCorners{
		North: ntype.Point32{X: 250, Y: 11},
		West:  ntype.Point32{X: 6500, Y: 22},
		East:  ntype.Point32{X: -50, Y: 33},
		South: ntype.Point32{X: 350, Y: 400},
	}
	words := [8]int32{250, 11, 6500, 22, -50, 33, 350, 400}
	if unsafe.Sizeof(corners) != unsafe.Sizeof(words) || *(*[8]int32)(unsafe.Pointer(&corners)) != words {
		t.Fatal("ObjectData region no longer uses the original eight DWORDs in order")
	}
	bounds := legacy.MapRegionBoundsForCorners_428170(&corners)
	want := [4]int32{0, 11, 5887, 400}
	if unsafe.Sizeof(bounds) != unsafe.Sizeof(want) || *(*[4]int32)(unsafe.Pointer(&bounds)) != want ||
		unsafe.Pointer(&bounds.Min) != unsafe.Pointer(&bounds) {
		t.Fatalf("ObjectData bounds = %v, want %v with the origin at offset zero", bounds, want)
	}
}
