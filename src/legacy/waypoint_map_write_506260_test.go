package legacy

import (
	"encoding/binary"
	"encoding/hex"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

func TestWaypointNext579870(t *testing.T) {
	second := &server.Waypoint{Index: 22}
	first := &server.Waypoint{Index: 11, WpNext: second}
	if got := waypointNext579870(first); got != second {
		t.Fatalf("next = %p, want %p", got, second)
	}
	if got := waypointNext579870(nil); got != nil {
		t.Fatalf("nil next = %p, want nil", got)
	}
}

func readWaypointFixture506260(t *testing.T, data []byte, region *ntype.MapRegionCorners, allocate func(uint32, types.Pointf) *server.Waypoint) error {
	t.Helper()
	path := filepath.Join(t.TempDir(), "waypoints-read.bin")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	cf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer cf.Close()
	return readMapWaypoints_506427(cf, region, allocate)
}

func TestMapReadWaypoints506260Version4(t *testing.T) {
	data, err := hex.DecodeString(
		"0400" +
			"01000000" +
			"443322110000c03f000010c005737461727403000000011600000007",
	)
	if err != nil {
		t.Fatal(err)
	}
	var allocated []*server.Waypoint
	origin := mapWallGridOrigin_426A70()
	before := *origin
	t.Cleanup(func() { *origin = before })
	SetMapWallOrigin_426A80(0, 1)
	region := &ntype.MapRegionCorners{
		North: ntype.Point32{Y: 14}, South: ntype.Point32{Y: 14},
		West: ntype.Point32{X: 21}, East: ntype.Point32{X: 21},
	}
	err = readWaypointFixture506260(t, data, region, func(index uint32, pos types.Pointf) *server.Waypoint {
		wp := &server.Waypoint{Index: index, WorldPosition: pos}
		allocated = append(allocated, wp)
		return wp
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(allocated) != 1 {
		t.Fatalf("allocated %d waypoints, want 1", len(allocated))
	}
	wp := allocated[0]
	if wp.Index != 0x11223344 || wp.WorldPosition != types.Ptf(11.5, -22.25) || wp.Name() != "start" ||
		wp.Flags != 3 || wp.LinkCount != 1 || wp.PendingLinkIndices[0] != 22 || wp.Links[0].LinkFlags != 7 {
		t.Fatalf("decoded waypoint = %+v name=%q savedLinkIndex=%d link=%+v", wp, wp.Name(), wp.PendingLinkIndices[0], wp.Links[0])
	}
}

func TestMapReadWaypoints506260LegacyVersion1(t *testing.T) {
	data := make([]byte, 2+4+4+4+4+4+4+4)
	binary.LittleEndian.PutUint16(data[0:2], 1)
	binary.LittleEndian.PutUint32(data[2:6], 1)
	binary.LittleEndian.PutUint32(data[6:10], 7)
	binary.LittleEndian.PutUint32(data[10:14], 123)
	binary.LittleEndian.PutUint32(data[14:18], 456)
	binary.LittleEndian.PutUint32(data[18:22], 1)
	binary.LittleEndian.PutUint32(data[22:26], 1)
	binary.LittleEndian.PutUint32(data[26:30], 99)
	var wp *server.Waypoint
	err := readWaypointFixture506260(t, data, nil, func(index uint32, pos types.Pointf) *server.Waypoint {
		wp = &server.Waypoint{Index: index, WorldPosition: pos}
		return wp
	})
	if err != nil {
		t.Fatal(err)
	}
	if wp == nil || wp.Index != 7 || wp.WorldPosition != types.Ptf(123, 456) || wp.Name() != "" ||
		wp.Flags != 1 || wp.LinkCount != 1 || wp.PendingLinkIndices[0] != 99 || wp.Links[0].LinkFlags != 2 {
		t.Fatalf("decoded legacy waypoint = %+v", wp)
	}
}

func TestMapReadWaypoints506260LegacyCoordinatesAndName(t *testing.T) {
	data, err := hex.DecodeString(
		"03000100000007000000110000f0ffffffff" +
			"0967617465007461696c0100000000000000",
	)
	if err != nil {
		t.Fatal(err)
	}
	var point server.Waypoint
	err = readWaypointFixture506260(t, data, nil, func(index uint32, pos types.Pointf) *server.Waypoint {
		point.Index = index
		point.WorldPosition = pos
		return &point
	})
	if err != nil {
		t.Fatal(err)
	}
	const wantX, wantY uint32 = 0x4f700000, 0x4f7fffff
	if x, y := math.Float32bits(point.WorldPosition.X), math.Float32bits(point.WorldPosition.Y); x != wantX || y != wantY {
		t.Errorf("legacy position bits = %#x, %#x, want %#x, %#x", x, y, wantX, wantY)
	}
	if point.Name() != "gate" || point.NameBuf[5] != 0 {
		t.Errorf("copied bytes beyond the on-wire name terminator: %x", point.NameBuf[:10])
	}
}

func TestAdjustMapWaypointPosition50651DStoresEachAxisOnce(t *testing.T) {
	oldColumn := memmap.Uint32(0x5D4594, mapWallOriginXOffset_689020)
	oldRow := memmap.Uint32(0x5D4594, mapWallOriginYOffset_689024)
	t.Cleanup(func() { SetMapWallOrigin_426A80(oldColumn, oldRow) })
	SetMapWallOrigin_426A80(1, 0)

	position := types.Ptf(8388609, -0.001)
	adjustMapWaypointPosition_50651D(&ntype.MapRegionCorners{}, &position)
	const wantX, wantY uint32 = 0x4affffbe, 0xc1300418
	if x, y := math.Float32bits(position.X), math.Float32bits(position.Y); x != wantX || y != wantY {
		t.Fatalf("translated position bits = %#x, %#x, want %#x, %#x", x, y, wantX, wantY)
	}
}

func TestMapReadWaypoints506260RejectsOversizedConnections(t *testing.T) {
	data := make([]byte, 2+4+4+4+4+1+4+1)
	binary.LittleEndian.PutUint16(data[0:2], 4)
	binary.LittleEndian.PutUint32(data[2:6], 1)
	binary.LittleEndian.PutUint32(data[6:10], 7)
	binary.LittleEndian.PutUint32(data[10:14], math.Float32bits(1))
	binary.LittleEndian.PutUint32(data[14:18], math.Float32bits(2))
	// Byte 18 is the empty name, bytes 19..22 are flags, and byte 23 is count.
	data[23] = 33
	err := readWaypointFixture506260(t, data, nil, func(index uint32, pos types.Pointf) *server.Waypoint {
		return &server.Waypoint{Index: index, WorldPosition: pos}
	})
	if err == nil {
		t.Fatal("oversized waypoint connection list was accepted")
	}
}

func TestMapWriteWaypoints506260(t *testing.T) {
	second := &server.Waypoint{Index: 22, WorldPosition: types.Ptf(3.25, 4.5)}
	first := &server.Waypoint{
		Index:         11,
		WorldPosition: types.Ptf(1.5, -2.25),
		LinkCount:     1,
		Flags:         3,
		WpNext:        second,
	}
	first.SetName("start")
	first.Links[0] = server.WaypointSub{Waypoint: second, LinkFlags: 7}

	path := filepath.Join(t.TempDir(), "waypoints.bin")
	cf, err := cryptfile.OpenFile(path, cryptfile.WriteOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeMapWaypoints_5062A5(cf, first, func(*server.Waypoint) bool { return true }); err != nil {
		t.Fatal(err)
	}
	if err := cf.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want, err := hex.DecodeString(
		"0400" +
			"02000000" +
			"0b0000000000c03f000010c005737461727401000000011600000007" +
			"160000000000504000009040000000000000",
	)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("serialized waypoints = %x, want %x", got, want)
	}
}
