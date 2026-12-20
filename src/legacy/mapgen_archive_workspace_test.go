package legacy

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

func TestMapgenArchiveDimensionsAndNamesAgainstGameEXE(t *testing.T) {
	var wire [1 + 2*mapgenArchiveRecordBytes]byte
	// The records remain readable when an archive buffer starts off alignment.
	first := wire[1 : 1+mapgenArchiveRecordBytes]
	second := wire[1+mapgenArchiveRecordBytes:]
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
	mapArchive.archiveRecords = unsafe.Pointer(&wire[1])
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

func TestMapgenWorkspaceResetKeepsFullClock(t *testing.T) {
	preserveMapgenWorkspaceSettings(t)
	startedAt := memmap.PtrUint64(0x5D4594, mapgenWorkspaceStartTicksOffset_74EB60)
	for _, millis := range []uint64{499, 1<<32 - 1, 1 << 32, 1<<32 + 37, 1<<48 + 19} {
		PlatformTicks = func() uint64 { return millis }
		resetMapgenWorkspaceSettings_4D39FA()
		if got := *startedAt; got != millis {
			t.Errorf("map generator start time = %#x, want %#x", got, millis)
		}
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
	mapArchive.archiveRecords = records
	mapStaging.archivePath, mapStaging.stagingPath = archivePath, stagingPath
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
