package legacy

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/player"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

func TestMapgenThemeReadWhileAnotherThemeIsAllocating(t *testing.T) {
	InitBlobData()
	handles.Init()
	t.Cleanup(handles.Release)
	legacyLine := mapgenThemeLine_833A74()
	savedLine := *legacyLine
	scratch := unsafe.Slice(mapgenTokenScratch(), 256)
	savedScratch := append([]byte(nil), scratch...)
	t.Cleanup(func() {
		*legacyLine = savedLine
		copy(scratch, savedScratch)
	})
	firstReader := mapgenThemeReader{
		file: openMapgenThemeTestTokens(t, []string{"PREFAB", "AREAMAP", "FirstArea", "END"}),
	}
	secondReader := mapgenThemeReader{
		file: openMapgenThemeTestTokens(t, []string{"AMBIENT_LIGHT", "12", "34", "56"}),
	}

	var first, second mapgenThemeRecord
	t.Cleanup(func() { mapgenFreeTheme(&first) })
	t.Cleanup(func() { mapgenFreeTheme(&second) })
	allocate := game4SupportAllocationService
	defer func() { game4SupportAllocationService = allocate }()
	game4SupportAllocationService = func(count, size uintptr) unsafe.Pointer {
		game4SupportAllocationService = allocate
		if !secondReader.readSections(&second) {
			t.Error("could not read second theme")
		}
		return game4SupportAllocate(count, size)
	}
	if !firstReader.readSections(&first) {
		t.Fatal("could not read first theme")
	}
	if prefab := mapgenResolveThemePrefab(first.prefabHead); prefab == nil {
		t.Error("first theme lost its prefab")
	} else if got := alloc.GoString(&prefab.name[0]); got != "FirstArea" {
		t.Errorf("first theme's prefab name = %q, want FirstArea", got)
	}
	if second.ambientColor != [3]uint32{12, 34, 56} {
		t.Errorf("second theme color = %v", second.ambientColor)
	}
	if firstReader.line != 4 || secondReader.line != 4 {
		t.Errorf("lines consumed = %d and %d, want 4 each", firstReader.line, secondReader.line)
	}
	if *legacyLine != savedLine || !bytes.Equal(scratch, savedScratch) {
		t.Error("reading themes changed the legacy line or token slots")
	}
}

func TestMapgenThemeUsesTheGeneratingWorld(t *testing.T) {
	InitBlobData()
	handles.Init()
	t.Cleanup(handles.Release)
	newWorld := func(names ...string) *server.Server {
		world := server.New(nil, nil, strman.New())
		world.FreeObjectTypes()
		t.Cleanup(func() {
			world.FreeObjectTypes()
			world.Close()
		})
		for _, name := range names {
			if err := world.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
				t.Fatal(err)
			}
		}
		return world
	}
	first := newWorld("Furniture", "OtherFurniture")
	second := newWorld("OtherFurniture", "Furniture")
	firstPlayer := first.Players.ListSlots()[0]
	firstPlayer.Active = 1
	firstPlayer.Info().SetPlayerClass(player.Warrior)
	for i, slot := range second.Players.ListSlots()[:2] {
		slot.PlayerInd = byte(i)
		slot.Active = 1
		slot.Info().SetPlayerClass(player.Wizard)
	}
	oldServer := GetServer
	GetServer = func() Server { return waypointSectionReadTestServer506260{world: second} }
	t.Cleanup(func() { GetServer = oldServer })

	t.Chdir(t.TempDir())
	if err := os.Mkdir("mapgen", 0o700); err != nil {
		t.Fatal(err)
	}
	const contents = `ALGORITHM_DATA
IF NUMPLAYERS == 1
midHallLength 17
ELSE
midHallLength 19
ENDIF
END
IF WARRIOR
AMBIENT_LIGHT 12 34 56
ELSE
AMBIENT_LIGHT 65 43 21
ENDIF
PREFAB
AREAMAP FirstArea
FOREACH Furniture CONTAINS 100 END
END
DECOR ROOM RoomBase END
DECOR HALL HallBase END
`
	writeMapgenThemeFile(t, filepath.Join("mapgen", "reader-world-test.thm"), contents)

	name := []byte("reader-world-test\x00")
	for _, tc := range []struct {
		world  *server.Server
		length int32
		color  [3]uint32
	}{
		{first, 17, [3]uint32{12, 34, 56}},
		{second, 19, [3]uint32{65, 43, 21}},
	} {
		var theme mapgenThemeRecord
		t.Cleanup(func() { mapgenFreeTheme(&theme) })
		if mapgenReadTheme(&theme, &name[0], tc.world) == 0 {
			t.Fatal("could not load the world theme")
		}
		if theme.midHallLength != tc.length || theme.ambientColor != tc.color {
			t.Errorf("condition values = %d and %v, want %d and %v",
				theme.midHallLength, theme.ambientColor, tc.length, tc.color)
		}
		prefab := mapgenResolveThemePrefab(theme.prefabHead)
		if prefab == nil {
			t.Fatal("world theme lost its prefab")
		}
		entry := mapGenForeachLookup(uintptr(prefab.foreach))
		if want := uint32(tc.world.Types.IndByID("Furniture")); entry == nil || entry.objectType != want {
			t.Errorf("FOREACH entry = %+v, want object type %d", entry, want)
		}
	}
}

func TestMapgenWorldThemeDoesNotRetainFileHandles(t *testing.T) {
	InitBlobData()
	handles.Init()
	t.Cleanup(handles.Release)
	t.Chdir(t.TempDir())
	if err := os.Mkdir("mapgen", 0o700); err != nil {
		t.Fatal(err)
	}
	files.Lock()
	previous := files.byHandle
	files.byHandle = nil
	files.Unlock()
	t.Cleanup(func() {
		files.Lock()
		defer files.Unlock()
		for _, file := range files.byHandle {
			_ = file.Close()
		}
		files.byHandle = previous
	})

	var world server.Server
	for _, test := range []struct {
		name, content string
		want          legacyInt32
	}{
		{"complete", "DECOR ROOM RoomBase END\nDECOR HALL HallBase END\n", 1},
		{"partial-ambient", "AMBIENT_LIGHT 7 9\n", 0},
		{"missing-hall", "DECOR ROOM RoomBase END\n", 0},
		{"missing-file", "", 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			if test.content != "" {
				writeMapgenThemeFile(t, filepath.Join("mapgen", test.name+".thm"), test.content)
			}
			name := append([]byte(test.name), 0)
			var theme mapgenThemeRecord
			t.Cleanup(func() { mapgenFreeTheme(&theme) })
			files.RLock()
			before := len(files.byHandle)
			files.RUnlock()
			if got := mapgenReadTheme(&theme, &name[0], &world); got != test.want {
				t.Errorf("load theme = %d, want %d", got, test.want)
			}
			files.RLock()
			after := len(files.byHandle)
			files.RUnlock()
			if after != before {
				t.Errorf("native file handles went from %d to %d", before, after)
			}
		})
	}
}

func TestMapgenThemeClosesOwnedStreamAfterParsing(t *testing.T) {
	for _, tc := range []struct {
		name, contents string
		parsed         bool
		color          [3]uint32
	}{
		{"complete", "AMBIENT_LIGHT 12 34 56\n", true, [3]uint32{12, 34, 56}},
		{"partial", "AMBIENT_LIGHT 12 34\n", false, [3]uint32{12, 34, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), tc.name+".thm")
			writeMapgenThemeFile(t, path, tc.contents)
			file, err := binfile.BinfileOpen(path, binfile.ReadOnly)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = file.Close() })
			var theme mapgenThemeRecord
			reader := mapgenThemeReader{}
			if ok := reader.readFile(file, &theme); ok != tc.parsed || theme.ambientColor != tc.color {
				t.Errorf("parsed %t with color %v, want %t and %v", ok, theme.ambientColor, tc.parsed, tc.color)
			}
			if _, err := file.File.File.Stat(); !errors.Is(err, os.ErrClosed) {
				t.Errorf("theme parser returned with a live file descriptor: %v", err)
			}
		})
	}
}

func writeMapgenThemeFile(t *testing.T, path, contents string) {
	t.Helper()
	file, err := binfile.BinfileOpen(path, binfile.WriteOnly)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.SetKey(1); err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if n, err := file.Write([]byte(contents)); err != nil || n != len(contents) {
		_ = file.Close()
		t.Fatalf("write theme = %d bytes, %v", n, err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
