package legacy

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenArchiveDimensionsAndNamesAgainstGameEXE(t *testing.T) {
	var wire [1 + 2*mapgenArchiveRecordBytes + 1]byte
	// The records remain readable when an archive buffer starts off alignment.
	first := wire[1 : 1+mapgenArchiveRecordBytes]
	second := wire[1+mapgenArchiveRecordBytes : 1+2*mapgenArchiveRecordBytes]
	copy(first, "Ash Hall")
	copy(second, "Entry-Room")
	binary.LittleEndian.PutUint32(first[0x40:], 0x3fc00000)
	binary.LittleEndian.PutUint32(first[0x44:], 0x80000000)
	binary.LittleEndian.PutUint32(first[0x48:], 17)
	binary.LittleEndian.PutUint32(second[0x40:], 1)
	binary.LittleEndian.PutUint32(second[0x44:], 0xc0200000)
	binary.LittleEndian.PutUint32(second[0x48:], 23)

	oldArchive := *mapArchive
	t.Cleanup(func() { *mapArchive = oldArchive })
	mapArchive.archiveRecords = (*mapgenArchiveRecord)(unsafe.Pointer(&wire[1]))
	mapArchive.archiveRecordCount = 2

	for _, tc := range []struct {
		index int32
		bits  [2]uint64
	}{
		{-1, [2]uint64{0xbff0000000000000, 0xbff0000000000000}},
		{0, [2]uint64{0x3ff8000000000000, 0x8000000000000000}},
		{1, [2]uint64{0x36a0000000000000, 0xc004000000000000}},
		{2, [2]uint64{0xbff0000000000000, 0xbff0000000000000}},
	} {
		got := [2]uint64{
			math.Float64bits(mapgenArchiveWidth_502E70(tc.index)),
			math.Float64bits(mapgenArchiveHeight_502EA0(tc.index)),
		}
		if got != tc.bits {
			t.Errorf("area %d dimensions = %016x, want %016x", tc.index, got, tc.bits)
		}
	}
	for _, tc := range []struct {
		name  string
		index int32
	}{
		{"Ash Hall", 0}, {"aSh HaLl", 0}, {"ENTRY-ROOM", 1}, {"", -1}, {"Missing", -1},
	} {
		name := append([]byte(tc.name), 0)
		if got := lookupMapgenArchiveRecord_5029A0(&name[0]); got != tc.index {
			t.Errorf("area name %q = %d, want %d", tc.name, got, tc.index)
		}
	}
	for i, want := range []uint32{17, 23} {
		record := mapgenArchiveRecordAt(uint32(i))
		if got := binary.LittleEndian.Uint32(record.fileOffset[:]); got != want {
			t.Errorf("area %d file offset = %d, want %d", i, got, want)
		}
	}
	for _, tc := range []struct {
		index int32
		want  *byte
	}{
		{-1, nil}, {0, &first[0]}, {1, &second[0]}, {2, &wire[len(wire)-1]}, {3, nil},
	} {
		if got := mapgenArchiveNameAddress_5029F0(tc.index); got != tc.want {
			t.Errorf("area %d name address = %p, want %p", tc.index, got, tc.want)
		}
	}
}

type mapgenArchiveTellFixture struct {
	*bytes.Reader
	secondPosition int64
}

func (r mapgenArchiveTellFixture) Seek(offset int64, whence int) (int64, error) {
	pos, err := r.Reader.Seek(offset, whence)
	// Only replace ftell after the second record's length. This also
	// exercises the 2 GiB boundary without a large file.
	if err == nil && offset == 0 && whence == io.SeekCurrent && pos == 24 {
		return r.secondPosition, nil
	}
	return pos, err
}

func TestMapgenArchiveRejectsInvalidRecordPosition502B10(t *testing.T) {
	data := binary.LittleEndian.AppendUint32(nil, mapgenMagic502ED0)
	for _, name := range []byte{'A', 'B'} {
		data = binary.LittleEndian.AppendUint32(data, 12)
		data = append(data, 1, name, 0, 0)
		data = binary.LittleEndian.AppendUint64(data, 0)
	}
	data = binary.LittleEndian.AppendUint32(data, 0)
	for _, tc := range []struct {
		position int64
		accepted bool
	}{
		{-1, false}, {3, false}, {4, true}, {24, true}, {math.MaxInt32, true},
		{1 << 31, false}, {1 << 32, false},
	} {
		file := mapgenArchiveTellFixture{bytes.NewReader(data), tc.position}
		var entries []server.MapgenArchiveEntry
		ok := readMapgenArchiveEntries_502B10(file, func(e server.MapgenArchiveEntry) {
			entries = append(entries, e)
		})
		if ok != tc.accepted || len(entries) == 0 || entries[0].Name != "A" || entries[0].FileOffset != 4 {
			t.Fatalf("ftell %d returned %t, entries %+v", tc.position, ok, entries)
		}
		if tc.accepted {
			if len(entries) != 2 || entries[1].Name != "B" || entries[1].FileOffset != int32(tc.position-4) {
				t.Errorf("ftell %d: invalid second entry %+v", tc.position, entries)
			}
		} else if len(entries) != 1 {
			t.Errorf("ftell %d: published the invalid second entry", tc.position)
		}
	}
}

func TestMapgenArchiveRejectsUnterminatedPath502B10(t *testing.T) {
	oldStaging, oldArchive := *mapStaging, *mapArchive
	t.Cleanup(func() { *mapStaging, *mapArchive = oldStaging, oldArchive })
	var path, scratch mapgenPathBuffer
	var record mapgenArchiveRecord
	*mapStaging = mapStagingState{archivePath: &path, stagingPath: &scratch}
	*mapArchive = mapArchiveState{archiveRecords: &record, archiveRecordCount: 1}
	path[len(path)-1] = 'X'
	source := bytes.Repeat([]byte{'A'}, len(path)-1)
	source = append(source, 0)
	setMapgenArchivePath_502A50(&source[0])
	if path[len(path)-1] != 'X' || bytes.IndexByte(path[:], 0) != -1 {
		t.Fatal("the path copy changed the reserved byte")
	}
	if readMapgenArchiveIndex_502B10() != 0 || mapStaging.archiveHandle != nil || mapArchive.archiveRecordCount != 0 {
		t.Fatal("an unterminated 2048-byte path left an open or indexed archive")
	}
}

func TestMapgenArchivePathBuffersAgainstGameEXE(t *testing.T) {
	old := *mapStaging
	archive, releaseArchive := alloc.New(mapgenPathBuffer{})
	staging, releaseStaging := alloc.New(mapgenPathBuffer{})
	t.Cleanup(releaseArchive)
	t.Cleanup(releaseStaging)
	*mapStaging = mapStagingState{archivePath: archive, stagingPath: staging}
	archiveDefault := memmap.PtrUint8(0x5D4594, mapgenArchivePathDefaultOffset_75AE0C)
	stagingDefault := memmap.PtrUint8(0x5D4594, mapgenStagingPathDefaultOffset_75AE10)
	oldArchiveDefault, oldStagingDefault := *archiveDefault, *stagingDefault
	*archiveDefault, *stagingDefault = 'A', 'S'
	t.Cleanup(func() {
		*mapStaging = old
		*archiveDefault, *stagingDefault = oldArchiveDefault, oldStagingDefault
	})
	for _, path := range []struct {
		name     string
		set      func(*byte) int32
		buffer   *mapgenPathBuffer
		other    *mapgenPathBuffer
		fallback byte
	}{
		{"archive", setMapgenArchivePath_502A50, archive, staging, 'A'},
		{"staging", setMapgenStagingPath_502AB0, staging, archive, 'S'},
	} {
		const limit = mapgenPathBufferSize503140 - 1
		for _, tc := range []struct {
			name string
			text []byte
		}{
			{"default", nil}, {"empty", []byte{}}, {"short", []byte("AreaMap.lib")},
			{"terminate_at_limit", bytes.Repeat([]byte{'a'}, limit-1)},
			{"fill_limit", bytes.Repeat([]byte{'b'}, limit)},
			{"over_limit", bytes.Repeat([]byte{'c'}, limit+193)},
		} {
			t.Run(path.name+"/"+tc.name, func(t *testing.T) {
				for i := range path.buffer {
					path.buffer[i], path.other[i] = 0x79, 0x53
				}
				other := *path.other
				var want mapgenPathBuffer
				var source *byte
				var result int32
				if tc.text == nil {
					want = *path.buffer
					want[0] = path.fallback
				} else {
					terminated := append(bytes.Clone(tc.text), 0)
					source = &terminated[0]
					copy(want[:limit], tc.text)
					want[limit] = path.buffer[limit]
					result = 1
				}
				if got := path.set(source); got != result {
					t.Errorf("path setter returned %d, want %d", got, result)
				}
				if *path.buffer != want {
					t.Error("path buffer differs from the original setter")
				}
				if *path.other != other {
					t.Error("setter changed the other path buffer")
				}
			})
		}
	}
}

func TestMapgenArchiveSeekAgainstGameEXE(t *testing.T) {
	// GAME.EXE 00502E10 sends the record offset to fseek as a signed DWORD.
	// The file handle remains the return value when fseek fails.
	file, err := os.CreateTemp(t.TempDir(), "archive")
	if err != nil {
		t.Fatal(err)
	}
	stream := binfile.NewFile(file)
	oldArchive, oldHandle := *mapArchive, mapStaging.archiveHandle
	record, free := alloc.New(mapgenArchiveRecord{})
	handles.InitHigh()
	handle := newNativeFileHandle(stream)
	mapArchive.archiveRecords, mapArchive.archiveRecordCount = record, 1
	t.Cleanup(func() {
		*mapArchive, mapStaging.archiveHandle = oldArchive, oldHandle
		closeNativeFileHandle(handle)
		handles.Release()
		free()
	})

	const start = 37
	for _, tc := range []struct {
		name     string
		index    int32
		word     uint32
		position int64
		closed   bool
		seekErr  bool
	}{
		{name: "start", word: 0, position: 0},
		{name: "ordinary", word: 17, position: 17},
		{name: "max_signed", word: math.MaxInt32, position: math.MaxInt32},
		{name: "min_signed", word: 0x80000000, position: start, seekErr: true},
		{name: "negative_one", word: math.MaxUint32, position: start, seekErr: true},
		{name: "missing_index", index: -1, position: start},
		{name: "one_past", index: 1, position: start},
		{name: "closed", position: start, closed: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := stream.Seek(start, io.SeekStart); err != nil {
				t.Fatal(err)
			}
			mapStaging.archiveHandle = handle
			if tc.closed {
				mapStaging.archiveHandle = nil
			}
			binary.LittleEndian.PutUint32(record.fileOffset[:], tc.word)
			returned := seekMapgenArchiveRecord_502E10(tc.index)
			var wantHandle unsafe.Pointer
			if tc.index == 0 && !tc.closed {
				wantHandle = handle
			}
			if returned != wantHandle || (stream.Err != nil) != tc.seekErr {
				t.Errorf("seek returned %p (want %p), error = %v", returned, wantHandle, stream.Err)
			}
			if position, err := file.Seek(0, io.SeekCurrent); position != tc.position || err != nil {
				t.Errorf("file position = %d (want %d), error = %v", position, tc.position, err)
			}
		})
	}
}

func preserveMapgenWorkspaceSettings(t *testing.T) {
	t.Helper()
	startedAt := memmap.PtrUint64(0x5D4594, mapgenWorkspaceStartTicksOffset_74EB60)
	oldStartedAt, oldClock := *startedAt, PlatformTicks
	oldWords, oldAddressable := legacyWords, *legacyAddressableWords
	oldEditor, oldArchive := *floorEditorState, *mapArchive
	tileState := mapgenTileInitState()
	waypointKind := memmap.PtrUint8(mapgenWaypointStateBase, mapgenWaypointKindOffset_97CB9C)
	oldTiles, oldKind, oldWaypoint := *tileState, *waypointKind, *mapgenLastWaypoint_833960
	t.Cleanup(func() {
		*startedAt, PlatformTicks = oldStartedAt, oldClock
		legacyWords, *legacyAddressableWords = oldWords, oldAddressable
		*floorEditorState, *mapArchive = oldEditor, oldArchive
		*tileState, *waypointKind, *mapgenLastWaypoint_833960 = oldTiles, oldKind, oldWaypoint
	})
}

func TestMapgenWorkspaceResetAgainstGameEXE(t *testing.T) {
	// Stop the original initializer at 004D3A95, before it uses the directory.
	data, err := os.ReadFile("testdata/mapgen_workspace_reset_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var original struct {
		Words [18]uint32
		Cases []struct {
			Ticks      uint64
			Before     [18]uint32
			Guards     [2]uint32
			EdgeActive uint32
		}
	}
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if len(original.Cases) != 24 {
		t.Fatalf("original capture has %d resets, want 24", len(original.Cases))
	}
	preserveMapgenWorkspaceSettings(t)
	startedAt := memmap.PtrUint64(0x5D4594, mapgenWorkspaceStartTicksOffset_74EB60)
	raw := memmap.Slice(mapgenTileStateBase, mapgenSelectedTileOffset_97CB60-4)[:80]
	lowerGuard, upperGuard := binary.LittleEndian.Uint32(raw[:4]), binary.LittleEndian.Uint32(raw[76:])
	t.Cleanup(func() {
		binary.LittleEndian.PutUint32(raw[:4], lowerGuard)
		binary.LittleEndian.PutUint32(raw[76:], upperGuard)
	})
	wantPacked := encodeMapgenTileWordsForTest(original.Words)
	for i, sample := range original.Cases {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			setMapgenTileWordsForTest(sample.Before)
			binary.LittleEndian.PutUint32(raw[:4], sample.Guards[0])
			binary.LittleEndian.PutUint32(raw[76:], sample.Guards[1])
			floorEditorState.edgeSelectionActive_8341F0 = sample.EdgeActive
			storeForeignPointer(unsafe.Pointer(mapgenLastWaypoint_833960), unsafe.Pointer(&raw[0]))
			*startedAt = ^sample.Ticks
			PlatformTicks = func() uint64 { return sample.Ticks }

			resetMapgenWorkspaceSettings_4D39FA()
			if got := liveMapgenTileWordsForTest(); got != original.Words {
				t.Errorf("live defaults = %x, want %x", got, original.Words)
			}
			if got := *mapgenTileInitState(); got != wantPacked {
				t.Errorf("packed defaults = %x, want %x", got, wantPacked)
			}
			if *startedAt != sample.Ticks || *mapgenLastWaypoint_833960 != nil || floorEditorState.edgeSelectionActive_8341F0 != sample.EdgeActive {
				t.Errorf("clock, last waypoint or edge selection differs: got %x, %p, %x, want %x, nil, %x",
					*startedAt, *mapgenLastWaypoint_833960, floorEditorState.edgeSelectionActive_8341F0, sample.Ticks, sample.EdgeActive)
			}
			if got := [2]uint32{binary.LittleEndian.Uint32(raw[:4]), binary.LittleEndian.Uint32(raw[76:])}; got != sample.Guards {
				t.Errorf("workspace tile guards = %x, want %x", got, sample.Guards)
			}
		})
	}
}

type mapgenWorkspaceTestServer struct {
	Server
	reset func()
}

func (s mapgenWorkspaceTestServer) ResetMapStaging_5028E0() { s.reset() }

func TestMapgenWorkspaceInitializesAndClosesArchive(t *testing.T) {
	preserveMapgenWorkspaceSettings(t)
	directory := t.TempDir()
	previousScript, mergedScript := filepath.Join(directory, "oldObj.obj"), filepath.Join(directory, "blend.obj")
	for _, path := range []string{previousScript, mergedScript} {
		if err := os.WriteFile(path, []byte("test script"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	archive := binary.LittleEndian.AppendUint32(nil, 0xCAFEDEAD)
	archive = binary.LittleEndian.AppendUint32(archive, 15)
	archive = append(archive, 4, 'A', 'r', 'e', 'a', 0, 0)
	archive = binary.LittleEndian.AppendUint32(archive, 0x7F801234)
	archive = binary.LittleEndian.AppendUint32(archive, 0xFF800057)
	archive = binary.LittleEndian.AppendUint32(archive, 0)
	if err := os.WriteFile(filepath.Join(directory, "AreaMap.lib"), archive, 0600); err != nil {
		t.Fatal(err)
	}

	oldStaging, oldFile, oldServer := *mapStaging, cryptfile.Global(), GetServer
	files.Lock()
	oldHandles := files.byHandle
	files.byHandle = nil
	files.Unlock()
	handles.InitHigh()
	t.Cleanup(func() {
		closeMapgenArchive_502DF0()
		*mapStaging, GetServer = oldStaging, oldServer
		cryptfile.SetGlobal(oldFile)
		files.Lock()
		files.byHandle = oldHandles
		files.Unlock()
		handles.Release()
	})
	cryptfile.SetGlobal(nil)
	*mapStaging = mapStagingState{}
	records, freeRecords := alloc.Malloc(0x26000)
	archivePath, freeArchivePath := alloc.Malloc(2048)
	stagingPath, freeStagingPath := alloc.Malloc(2048)
	t.Cleanup(freeRecords)
	t.Cleanup(freeArchivePath)
	t.Cleanup(freeStagingPath)
	mapArchive.archiveRecords = (*mapgenArchiveRecord)(records)
	mapStaging.archivePath = (*mapgenPathBuffer)(archivePath)
	mapStaging.stagingPath = (*mapgenPathBuffer)(stagingPath)
	PlatformTicks = func() uint64 { return 1<<32 + 7 }

	cleanupPaths := []struct {
		offset uintptr
		size   uintptr
	}{
		{mapgenWorkspaceDirectoryOffset_97E3C0, mapgenPathBufferSize503140},
		{mapgenPreviousScriptPathOffset_97CBC0, mapgenPathBufferSize503140},
		{mapgenMergedScriptPathOffset_97D3C0, mapgenPathBufferSize503140},
		{mapgenPlacedScriptCountOffset_97CB40, 4},
	}
	for _, item := range cleanupPaths {
		slot := memmap.Slice(0x973F18, item.offset)[:item.size]
		saved := append([]byte(nil), slot...)
		t.Cleanup(func() { copy(slot, saved) })
	}
	scriptFlag := memmap.PtrUint32(0x5D4594, mapgenScriptMergeStartedOffset_75ADF0)
	oldFlag := *scriptFlag
	t.Cleanup(func() { *scriptFlag = oldFlag })

	resetCalls := 0
	GetServer = func() Server {
		return mapgenWorkspaceTestServer{reset: func() {
			resetCalls++
			for _, path := range []string{previousScript, mergedScript} {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Errorf("temporary file %q at staging reset: %v", filepath.Base(path), err)
				}
			}
		}}
	}
	for range 2 {
		if result := initializeMapgenAreaArchive_4D39F0(directory); result != 1 || mapArchive.archiveRecordCount != 1 {
			t.Fatalf("initialize result = %d, archive count = %d", result, mapArchive.archiveRecordCount)
		}
		record := mapgenArchiveRecordAt(0)
		x := binary.LittleEndian.Uint32(record.widthBits[:])
		y := binary.LittleEndian.Uint32(record.heightBits[:])
		if x != 0x7FC01234 || y != 0xFFC00057 {
			t.Errorf("indexed coordinate words = (%#x, %#x), want the original quiet NaNs", x, y)
		}
	}
	files.RLock()
	openHandles := len(files.byHandle)
	files.RUnlock()
	if openHandles != 0 || mapStaging.archiveHandle != nil || cryptfile.Global() != nil {
		t.Errorf("completed archive loads retained %d registered handles", openHandles)
	}
	if resetCalls != 2 {
		t.Errorf("map staging reset called %d times, want 2", resetCalls)
	}
}
