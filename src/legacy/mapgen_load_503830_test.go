//go:build cgo

package legacy

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type mapgenLoadServer503830 struct {
	Server
	freed *int
}

func (s mapgenLoadServer503830) FreeMapStaging_503F40() { *s.freed++ }

type mapgenWireSection503830 struct {
	name    string
	payload []byte
}

func mapgenLoadWireSections503830(name string, sections ...mapgenWireSection503830) []byte {
	extra := binary.LittleEndian.AppendUint32(nil, mapgenMagic502ED0)
	for _, value := range []uint32{7, 9, 10, 20, 10, 40, 30, 20, 30, 40} {
		extra = binary.LittleEndian.AppendUint32(extra, value)
	}
	var encoded []byte
	for _, section := range sections {
		encoded = append(encoded, byte(len(section.name)+1))
		encoded = append(encoded, section.name...)
		encoded = append(encoded, 0)
		encoded = binary.LittleEndian.AppendUint32(encoded, uint32(len(section.payload)))
		encoded = append(encoded, section.payload...)
	}
	encoded = append(encoded, 0)
	for i := range encoded {
		encoded[i] ^= 126
	}
	extra = append(extra, encoded...)
	record := mapgenRecordWire502B10([]byte(name), 0x3f800000, 0x40000000, extra)
	record[4+1+len(name)+1] = 1 // no optional attachment block
	return mapgenStreamWire502B10(record)
}

func mapgenLoadWire503830(name, section string, payload []byte) []byte {
	if section == "" {
		return mapgenLoadWireSections503830(name)
	}
	return mapgenLoadWireSections503830(name, mapgenWireSection503830{section, payload})
}

func mapgenSetFirstSectionSize503830(wire []byte, recordName, sectionName string, size uint32) {
	// Stream magic, record length/name/flags/coordinates, then map magic,
	// wall size, bounds, and the XOR-encoded section name.
	off := 4 + 4 + 1 + len(recordName) + 2 + 8 + 4 + 8 + 32 + 1 + len(sectionName) + 1
	for i := 0; i < 4; i++ {
		wire[off+i] = byte(size>>(8*i)) ^ 126
	}
}

func mapgenLoadWrite503830(t *testing.T, wire []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "AreaMap.dat")
	if err := os.WriteFile(path, wire, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func mapgenLoadSetup503830(t *testing.T) *int {
	t.Helper()
	initMapgenReaderHandles502B10(t)
	oldGetServer := GetServer
	oldSection := ReadMapSection_426EA0
	oldLoadObject := mapgenLoadPlaceObject503830
	oldCrypt := cryptfile.Global()
	freed := new(int)
	GetServer = func() Server { return mapgenLoadServer503830{freed: freed} }
	t.Cleanup(func() {
		GetServer = oldGetServer
		ReadMapSection_426EA0 = oldSection
		mapgenLoadPlaceObject503830 = oldLoadObject
		cryptfile.SetGlobal(oldCrypt)
	})
	return freed
}

func TestMapgenLoad503830KnownSection(t *testing.T) {
	freed := mapgenLoadSetup503830(t)
	var seenName string
	var seenContext uintptr
	ReadMapSection_426EA0 = func(context *ntype.MapRegionCorners, name string) (bool, error) {
		seenContext = uintptr(unsafe.Pointer(context))
		seenName = name
		buf := make([]byte, 2)
		if n, err := cryptfile.Global().ReadWrite(buf); err != nil || n != len(buf) || buf[0] != 0x42 || buf[1] != 0x99 {
			t.Fatalf("section payload = %x (%d, %v)", buf, n, err)
		}
		return true, nil
	}
	got := mapgenLoadViaC503830(mapgenLoadWrite503830(t, mapgenLoadWire503830("Target", "Known", []byte{0x42, 0x99})))
	if got.indexed != 1 || !got.loaded || !got.fileClosed || *freed != 1 || seenName != "Known" {
		t.Fatalf("known section = %+v, frees=%d, name=%q", got, *freed, seenName)
	}
	if got.selected != math.MaxUint32 || got.loadedIndex != 0 || got.walls != [2]uint32{7, 9} ||
		got.bounds != [8]uint32{10, 20, 10, 20, 30, 40, 10, 40} {
		t.Fatalf("map state = %+v", got)
	}
	if unsafe.Sizeof(uintptr(0)) > 4 && (got.recordsAddress <= math.MaxUint32 || seenContext <= math.MaxUint32) {
		t.Fatalf("C pointers narrowed: records=%#x context=%#x", got.recordsAddress, seenContext)
	}
}

func TestMapgenLoad503830ReadsFloorSectionsIntoTheirWorlds(t *testing.T) {
	rawFrees := mapgenLoadSetup503830(t)
	oldArchive, oldStaging, oldWorldReader := mapArchive, mapStaging, ReadPrefabMapSectionInWorld_426EA0
	oldOrigin, oldFlags := *mapWallGridOrigin_426A70(), noxflags.GetGame()
	var index [mapgenArchiveRecordCapacity]mapgenArchiveRecord
	mapArchive = &mapArchiveState{archiveRecords: &index[0]}
	mapStaging = &mapStagingState{archivePath: new(mapgenPathBuffer), stagingPath: new(mapgenPathBuffer)}
	noxflags.SetGame(noxflags.GameMapGeneration)
	t.Cleanup(func() {
		closeMapgenArchive_502DF0()
		mapArchive, mapStaging, ReadPrefabMapSectionInWorld_426EA0 = oldArchive, oldStaging, oldWorldReader
		*mapWallGridOrigin_426A70() = oldOrigin
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})
	ReadPrefabMapSectionInWorld_426EA0 = func(world *server.Server, region *ntype.MapRegionCorners, name string) (bool, error) {
		if name != "FloorMap" {
			return false, fmt.Errorf("unexpected area section %q", name)
		}
		return true, ReadWriteMapFloorInWorld_422230(cryptfile.Global(), region, world)
	}
	record := func(name string, wallColumn uint32, tile byte) []byte {
		payload := binary.LittleEndian.AppendUint16(nil, floorMapSparseVersion)
		for _, word := range []uint32{0, 0, 1, 1} {
			payload = binary.LittleEndian.AppendUint32(payload, word)
		}
		payload = append(payload, 4, 4, tile, 0, 0, 255, 0, 0)
		payload = binary.LittleEndian.AppendUint16(payload, floorMapEndPosition)
		wire := mapgenLoadWire503830(name, "FloorMap", payload)
		wallOffset := 4 + 4 + 1 + len(name) + 2 + 8 + 4
		binary.LittleEndian.PutUint32(wire[wallOffset:], wallColumn)
		return wire[4 : len(wire)-4]
	}
	path := mapgenLoadWrite503830(t, mapgenStreamWire502B10(record("First", 3, 7), record("Second", 18, 23)))
	copy(mapStaging.archivePath[:], path)
	if readMapgenArchiveIndex_502B10() != 1 || mapArchive.archiveRecordCount != 2 {
		t.Fatal("could not index both test areas")
	}
	areas := []struct {
		world  *server.Server
		column uint32
		tile   int32
	}{{new(server.Server), 3, 7}, {new(server.Server), 18, 23}}
	for i, area := range areas {
		world := area.world
		t.Cleanup(func() {
			FreeMapStagingInWorld_503F40(world)
			world.Floor.Free()
		})
		if selectMapgenArchiveRecordInWorld_502D70(int32(i), world) != 0 || !mapgenStagedArchiveReadyInWorld(world) {
			t.Fatalf("area %d did not load", i)
		}
	}
	for i, area := range areas {
		stage := &area.world.MapgenStaging
		if stage.Tiles == nil || stage.Tiles.Layer.Fields.TileIndex != area.tile || stage.TileCount != 1 ||
			stagedMapSourceWallOriginInWorld(area.world).column != area.column {
			t.Errorf("area %d did not retain its tile and wall origin", i)
		}
	}
	if *rawFrees != 0 || mapStaging.tileHead != nil || mapStaging.archiveHandle != nil {
		t.Fatal("world area loading touched the raw staging list or left the archive open")
	}
}

func TestMapgenOrderCorners503830PreservesOriginalTieOrder(t *testing.T) {
	tests := []struct {
		name string
		in   ntype.MapRegionCorners
		want ntype.MapRegionCorners
	}{
		{
			name: "fixture",
			in: ntype.MapRegionCorners{
				North: ntype.Point32{X: 10, Y: 20},
				West:  ntype.Point32{X: 10, Y: 40},
				East:  ntype.Point32{X: 30, Y: 20},
				South: ntype.Point32{X: 30, Y: 40},
			},
			want: ntype.MapRegionCorners{
				North: ntype.Point32{X: 10, Y: 20},
				West:  ntype.Point32{X: 10, Y: 40},
				East:  ntype.Point32{X: 30, Y: 20},
				South: ntype.Point32{X: 30, Y: 40},
			},
		},
		{
			name: "strict ties keep each original seed",
			in: ntype.MapRegionCorners{
				North: ntype.Point32{X: 8, Y: 3},
				West:  ntype.Point32{X: 2, Y: 9},
				East:  ntype.Point32{X: 11, Y: 3},
				South: ntype.Point32{X: 2, Y: 9},
			},
			want: ntype.MapRegionCorners{
				North: ntype.Point32{X: 8, Y: 3},
				West:  ntype.Point32{X: 2, Y: 9},
				East:  ntype.Point32{X: 11, Y: 3},
				South: ntype.Point32{X: 2, Y: 9},
			},
		},
		{
			name: "signed extrema",
			in: ntype.MapRegionCorners{
				North: ntype.Point32{X: 4, Y: 7},
				West:  ntype.Point32{X: -20, Y: 3},
				East:  ntype.Point32{X: 31, Y: -9},
				South: ntype.Point32{X: 12, Y: 44},
			},
			want: ntype.MapRegionCorners{
				North: ntype.Point32{X: 31, Y: -9},
				West:  ntype.Point32{X: -20, Y: 3},
				East:  ntype.Point32{X: 31, Y: -9},
				South: ntype.Point32{X: 12, Y: 44},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.in
			orderMapRegionCorners_4D3C80(&got)
			if got != tc.want {
				t.Fatalf("ordered corners = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestMapgenBounds503830ClampsOriginalAxes(t *testing.T) {
	for _, tc := range []struct {
		name    string
		corners ntype.MapRegionCorners
		want    ntype.MapRegionBounds
	}{
		{
			name: "fixture",
			corners: ntype.MapRegionCorners{
				North: ntype.Point32{X: 10, Y: 20},
				West:  ntype.Point32{X: 10, Y: 40},
				East:  ntype.Point32{X: 30, Y: 20},
				South: ntype.Point32{X: 30, Y: 40},
			},
			want: ntype.MapRegionBounds{Min: ntype.Point32{X: 10, Y: 20}, Max: ntype.Point32{X: 30, Y: 40}},
		},
		{
			name: "negative minimum and oversized maximum",
			corners: ntype.MapRegionCorners{
				North: ntype.Point32{X: 5, Y: -2},
				West:  ntype.Point32{X: -7, Y: 8},
				East:  ntype.Point32{X: 6000, Y: 4},
				South: ntype.Point32{X: 9, Y: 7000},
			},
			want: ntype.MapRegionBounds{Min: ntype.Point32{X: 0, Y: 0}, Max: ntype.Point32{X: 5887, Y: 5887}},
		},
		{
			name: "reversed extrema",
			corners: ntype.MapRegionCorners{
				North: ntype.Point32{X: 0, Y: 30},
				West:  ntype.Point32{X: 40, Y: 0},
				East:  ntype.Point32{X: 10, Y: 0},
				South: ntype.Point32{X: 0, Y: 20},
			},
			want: ntype.MapRegionBounds{Min: ntype.Point32{X: 10, Y: 20}, Max: ntype.Point32{X: 40, Y: 30}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := MapRegionBoundsForCorners_428170(&tc.corners); got != tc.want {
				t.Fatalf("bounds = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestMapgenLoad503830UnknownObjectUsesNativeBounds(t *testing.T) {
	freed := mapgenLoadSetup503830(t)
	ReadMapSection_426EA0 = func(_ *ntype.MapRegionCorners, _ string) (bool, error) { return false, nil }
	var seenName string
	var seenBounds ntype.MapRegionBounds
	var seenPtr uintptr
	mapgenLoadPlaceObject503830 = func(name string, bounds *ntype.MapRegionBounds) bool {
		seenName = name
		seenPtr = uintptr(unsafe.Pointer(bounds))
		seenBounds = *bounds
		return true
	}
	got := mapgenLoadViaC503830(mapgenLoadWrite503830(t, mapgenLoadWire503830("Target", "Monster", nil)))
	wantBounds := ntype.MapRegionBounds{Min: ntype.Point32{X: 10, Y: 20}, Max: ntype.Point32{X: 30, Y: 40}}
	if !got.loaded || !got.fileClosed || *freed != 1 || seenName != "Monster" || seenBounds != wantBounds {
		t.Fatalf("unknown object = %+v, frees=%d name=%q bounds=%v", got, *freed, seenName, seenBounds)
	}
	if unsafe.Sizeof(uintptr(0)) > 4 && seenPtr <= math.MaxUint32 {
		t.Fatalf("C bounds pointer narrowed: %#x", seenPtr)
	}
}

func TestMapgenLoad503830UnknownObjectXferThenPlace(t *testing.T) {
	freed := mapgenLoadSetup503830(t)
	ReadMapSection_426EA0 = func(_ *ntype.MapRegionCorners, _ string) (bool, error) { return false, nil }
	mapgenTestXferReset503830()
	obj := &server.Object{Xfer: mapgenTestXferFunc503830()}
	var events []string
	var xferBounds ntype.MapRegionBounds
	var placeBounds ntype.Point32
	var entryBounds uintptr
	deps := mapgenLoadObjectDeps503830{
		newObject: func(name string) *server.Object {
			events = append(events, "new:"+name)
			return obj
		},
		xfer: func(got *server.Object, bounds *ntype.MapRegionBounds) error {
			events = append(events, "xfer")
			if got != obj {
				return errors.New("wrong object passed to xfer")
			}
			xferBounds = *bounds
			return obj.CallXfer(unsafe.Pointer(bounds))
		},
		freeObject: func(_ *server.Object) { events = append(events, "free") },
		placeObject: func(got *server.Object, bounds *ntype.Point32) int32 {
			events = append(events, "place")
			if got == obj {
				placeBounds = *bounds
			}
			return 0 // GAME.EXE ignores placement rejection here.
		},
	}
	mapgenLoadPlaceObject503830 = func(name string, bounds *ntype.MapRegionBounds) bool {
		entryBounds = uintptr(unsafe.Pointer(bounds))
		if unsafe.Sizeof(uintptr(0)) > 4 && (uintptr(unsafe.Pointer(obj)) <= math.MaxUint32 || entryBounds <= math.MaxUint32) {
			t.Errorf("object or bounds pointer narrowed: object=%p bounds=%p", obj, bounds)
		}
		return mapgenLoadObjectWithDeps503830(name, bounds, deps)
	}
	got := mapgenLoadViaC503830(mapgenLoadWrite503830(t, mapgenLoadWire503830("Target", "TestObject", []byte{0x11, 0x22, 0x33})))
	seenObj, seenBounds, payloadRead := mapgenTestXferSnapshot503830()
	wantBounds := ntype.MapRegionBounds{Min: ntype.Point32{X: 10, Y: 20}, Max: ntype.Point32{X: 30, Y: 40}}
	if !got.loaded || !got.fileClosed || *freed != 1 || strings.Join(events, ",") != "new:TestObject,xfer,place" ||
		xferBounds != wantBounds || placeBounds != wantBounds.Min ||
		seenObj != uintptr(unsafe.Pointer(obj)) || seenBounds != entryBounds || payloadRead != [3]byte{0x11, 0x22, 0x33} {
		t.Fatalf("object xfer/placement = %+v, frees=%d, events=%v, xfer bounds=%v, place bounds=%+v, C object=%#x C bounds=%#x payload=%x",
			got, *freed, events, xferBounds, placeBounds, seenObj, seenBounds, payloadRead)
	}
}

func TestMapgenLoad503830MixedSectionsKeepCryptPosition(t *testing.T) {
	freed := mapgenLoadSetup503830(t)
	mapgenTestXferReset503830()
	obj := &server.Object{Xfer: mapgenTestXferFunc503830()}
	var events []string
	var context *ntype.MapRegionCorners
	ReadMapSection_426EA0 = func(gotContext *ntype.MapRegionCorners, name string) (bool, error) {
		events = append(events, "dispatch:"+name)
		if context == nil {
			context = gotContext
		} else if context != gotContext {
			return false, fmt.Errorf("section context changed: %p to %p", context, gotContext)
		}
		var want []byte
		switch name {
		case "First":
			want = []byte{0x42, 0x99}
		case "Last":
			want = []byte{0xa5}
		default:
			return false, nil
		}
		buf := make([]byte, len(want))
		if n, err := cryptfile.Global().ReadWrite(buf); err != nil || n != len(buf) || !bytes.Equal(buf, want) {
			return false, fmt.Errorf("section %q payload %x (%d, %v), want %x", name, buf, n, err, want)
		}
		return true, nil
	}
	mapgenLoadPlaceObject503830 = func(name string, bounds *ntype.MapRegionBounds) bool {
		return mapgenLoadObjectWithDeps503830(name, bounds, mapgenLoadObjectDeps503830{
			newObject: func(name string) *server.Object {
				events = append(events, "new:"+name)
				return obj
			},
			xfer: func(obj *server.Object, bounds *ntype.MapRegionBounds) error {
				events = append(events, "xfer")
				return obj.CallXfer(unsafe.Pointer(bounds))
			},
			freeObject: func(*server.Object) { events = append(events, "free") },
			placeObject: func(_ *server.Object, bounds *ntype.Point32) int32 {
				events = append(events, "place")
				if *bounds != (ntype.Point32{X: 10, Y: 20}) {
					t.Errorf("placement bounds = %+v", *bounds)
				}
				return 1
			},
		})
	}
	wire := mapgenLoadWireSections503830("Target",
		mapgenWireSection503830{"First", []byte{0x42, 0x99}},
		mapgenWireSection503830{"TestObject", []byte{0x11, 0x22, 0x33}},
		mapgenWireSection503830{"Last", []byte{0xa5}},
	)
	got := mapgenLoadViaC503830(mapgenLoadWrite503830(t, wire))
	_, _, payloadRead := mapgenTestXferSnapshot503830()
	wantEvents := "dispatch:First,dispatch:TestObject,new:TestObject,xfer,place,dispatch:Last"
	if !got.loaded || !got.fileClosed || *freed != 1 || context == nil ||
		strings.Join(events, ",") != wantEvents || payloadRead != [3]byte{0x11, 0x22, 0x33} {
		t.Fatalf("mixed sections = %+v, frees=%d context=%p events=%v C payload=%x",
			got, *freed, context, events, payloadRead)
	}
}

func TestMapgenLoad503830ObjectLifecycleFailures(t *testing.T) {
	for _, tc := range []struct {
		name       string
		create     bool
		hasXfer    bool
		xferError  bool
		wantEvents string
	}{
		{name: "unknown type", wantEvents: "new"},
		{name: "missing xfer", create: true, wantEvents: "new,free"},
		{name: "failed xfer", create: true, hasXfer: true, xferError: true, wantEvents: "new,xfer,free"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var events []string
			var marker byte
			obj := &server.Object{}
			if tc.hasXfer {
				obj.Xfer = unsafe.Pointer(&marker)
			}
			bounds := ntype.MapRegionBounds{Min: ntype.Point32{X: 10, Y: 20}, Max: ntype.Point32{X: 30, Y: 40}}
			deps := mapgenLoadObjectDeps503830{
				newObject: func(_ string) *server.Object {
					events = append(events, "new")
					if tc.create {
						return obj
					}
					return nil
				},
				xfer: func(_ *server.Object, _ *ntype.MapRegionBounds) error {
					events = append(events, "xfer")
					if tc.xferError {
						return errors.New("xfer failed")
					}
					return nil
				},
				freeObject: func(_ *server.Object) { events = append(events, "free") },
				placeObject: func(_ *server.Object, _ *ntype.Point32) int32 {
					events = append(events, "place")
					return 1
				},
			}
			if mapgenLoadObjectWithDeps503830("TestObject", &bounds, deps) {
				t.Fatal("failed object lifecycle reported success")
			}
			if got := strings.Join(events, ","); got != tc.wantEvents {
				t.Fatalf("lifecycle events = %q, want %q", got, tc.wantEvents)
			}
		})
	}
}

func TestMapgenLoad503830OptionalAttachment(t *testing.T) {
	freed := mapgenLoadSetup503830(t)
	ReadMapSection_426EA0 = func(_ *ntype.MapRegionCorners, _ string) (bool, error) {
		t.Fatal("zero-section record invoked a section handler")
		return false, nil
	}
	wire := mapgenLoadWire503830("Target", "", nil)
	attachment := []byte{0, 1, 2, 3, 0xff}
	block := binary.LittleEndian.AppendUint32(nil, uint32(len(attachment)))
	block = append(block, attachment...)
	magicAt := 4 + 4 + 1 + len("Target") + 2 + 8
	wire = append(wire[:magicAt], append(block, wire[magicAt:]...)...)
	binary.LittleEndian.PutUint32(wire[4:], binary.LittleEndian.Uint32(wire[4:])+uint32(len(block)))
	wire[4+4+1+len("Target")+1] = 2
	got := mapgenLoadViaC503830(mapgenLoadWrite503830(t, wire))
	if got.indexed != 1 || !got.loaded || !got.fileClosed || *freed != 1 || got.walls != [2]uint32{7, 9} {
		t.Fatalf("optional attachment = %+v, frees=%d", got, *freed)
	}
}

func TestMapgenLoad503830UnknownObjectFailure(t *testing.T) {
	freed := mapgenLoadSetup503830(t)
	ReadMapSection_426EA0 = func(_ *ntype.MapRegionCorners, _ string) (bool, error) { return false, nil }
	mapgenLoadPlaceObject503830 = func(_ string, _ *ntype.MapRegionBounds) bool { return false }
	got := mapgenLoadViaC503830(mapgenLoadWrite503830(t, mapgenLoadWire503830("Target", "Missing", nil)))
	if got.loaded || !got.fileClosed || *freed != 1 {
		t.Fatalf("missing object = %+v, frees=%d", got, *freed)
	}
}

func TestMapgenLoad503830RejectsMalformedRecords(t *testing.T) {
	for _, tc := range []struct {
		name string
		wire func() []byte
	}{
		{"bad magic", func() []byte {
			wire := mapgenLoadWire503830("Target", "", nil)
			wire[4+4+1+len("Target")+2+8] = 0
			return wire
		}},
		{"record smaller than fixed prefix", func() []byte {
			wire := mapgenLoadWire503830("Target", "", nil)
			binary.LittleEndian.PutUint32(wire[4:], uint32(mapgenLoadMinimumRecord503830-1))
			return wire
		}},
		{"record extends past file", func() []byte {
			wire := mapgenLoadWire503830("Target", "", nil)
			binary.LittleEndian.PutUint32(wire[4:], uint32(len(wire)))
			return wire
		}},
		{"oversized attachment", func() []byte {
			wire := mapgenLoadWire503830("Target", "", nil)
			version := 4 + 4 + 1 + len("Target") + 1
			wire[version] = 2
			attachment := version + 1 + 8
			binary.LittleEndian.PutUint32(wire[attachment:], math.MaxUint32)
			return wire
		}},
		{"truncated section", func() []byte {
			wire := mapgenLoadWire503830("Target", "Known", []byte{1})
			return append(wire[:len(wire)-5], wire[len(wire)-4:]...)
		}},
		{"section length outside record", func() []byte {
			wire := mapgenLoadWire503830("Target", "Known", nil)
			mapgenSetFirstSectionSize503830(wire, "Target", "Known", math.MaxUint32)
			return wire
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			freed := mapgenLoadSetup503830(t)
			ReadMapSection_426EA0 = func(_ *ntype.MapRegionCorners, _ string) (bool, error) { return true, nil }
			got := mapgenLoadViaC503830(mapgenLoadWrite503830(t, tc.wire()))
			if got.loaded || !got.fileClosed || *freed != 1 {
				t.Fatalf("malformed record = %+v, frees=%d", got, *freed)
			}
		})
	}
}

func TestMapgenLoad503830SectionFailureClosesFile(t *testing.T) {
	freed := mapgenLoadSetup503830(t)
	ReadMapSection_426EA0 = func(_ *ntype.MapRegionCorners, _ string) (bool, error) {
		return false, errors.New("broken section")
	}
	got := mapgenLoadViaC503830(mapgenLoadWrite503830(t, mapgenLoadWire503830("Target", "Broken", nil)))
	if got.loaded || !got.fileClosed || *freed != 1 {
		t.Fatalf("failed section = %+v, frees=%d", got, *freed)
	}
}

func TestMapgenLoad503830RejectsSectionHandlerOverread(t *testing.T) {
	freed := mapgenLoadSetup503830(t)
	ReadMapSection_426EA0 = func(_ *ntype.MapRegionCorners, name string) (bool, error) {
		if name != "Known" {
			t.Fatalf("unexpected section %q", name)
		}
		var payload [1]byte
		if n, err := cryptfile.Global().ReadWrite(payload[:]); err != nil || n != 1 || payload[0] != 0x42 {
			t.Fatalf("section payload = %x (%d, %v)", payload, n, err)
		}
		return true, nil
	}
	wire := mapgenLoadWire503830("Target", "Known", []byte{0x42})
	mapgenSetFirstSectionSize503830(wire, "Target", "Known", 0)
	got := mapgenLoadViaC503830(mapgenLoadWrite503830(t, wire))
	if got.loaded || !got.fileClosed || *freed != 1 {
		t.Fatalf("section overread = %+v, frees=%d", got, *freed)
	}
}
