package legacy

import (
	"bytes"
	"image"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/wall"
	"github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/cnxz"
	"github.com/opennox/opennox/v1/server"
)

type mapgenWallTestServer struct {
	Server
	srv *server.Server
}

func (s *mapgenWallTestServer) S() *server.Server {
	return s.srv
}

func newMapgenTestWallGrid(t *testing.T) *server.Server {
	t.Helper()
	srv := server.New(nil, nil, strman.New())
	t.Cleanup(srv.Close)
	if srv.Walls.InitHigh() == 0 {
		t.Fatal("cannot initialize server wall grid")
	}
	t.Cleanup(srv.Walls.Free)
	oldGetServer := GetServer
	GetServer = func() Server {
		return &mapgenWallTestServer{srv: srv}
	}
	t.Cleanup(func() { GetServer = oldGetServer })
	return srv
}

func newMapSaveTestState(t *testing.T) *server.Server {
	t.Helper()
	InitBlobData()
	srv := newMapgenTestWallGrid(t)
	previousFile := cryptfile.Global()
	cryptfile.SetGlobal(nil)
	oldSet, oldRestore, oldSections := ApplySavedWallDirections_5004D0, ApplyMagicWallDirections_5004F0, WriteMapSections_426E20
	t.Cleanup(func() {
		_ = cryptfile.Close()
		cryptfile.SetGlobal(previousFile)
		ApplySavedWallDirections_5004D0, ApplyMagicWallDirections_5004F0, WriteMapSections_426E20 = oldSet, oldRestore, oldSections
	})
	for _, off := range []uintptr{savedMapMinimumWallXOffset_833968, savedMapMinimumWallYOffset_83396C, mapWallOriginXOffset_689020, mapWallOriginYOffset_689024} {
		p := memmap.PtrUint32(0x5D4594, off)
		old := *p
		t.Cleanup(func() { *p = old })
	}
	return srv
}

func TestMapgenSaveGoRoundTrip(t *testing.T) {
	srv := newMapSaveTestState(t)
	for _, tile := range []struct {
		position image.Point
		flags    wall.Flags
	}{
		{image.Pt(8, 14), 0},
		{image.Pt(14, 4), 0},
		{image.Pt(2, 2), wall.FlagBroken},
		{image.Pt(0, 0), wall.FlagDoor},
	} {
		wallTile := srv.Walls.CreateAtGrid(tile.position)
		if wallTile == nil {
			t.Fatalf("could not place wall at %v", tile.position)
		}
		wallTile.WallFlags = tile.flags
	}
	var calls []string
	ApplySavedWallDirections_5004D0 = func(*server.Server) { calls = append(calls, "walls") }
	ApplyMagicWallDirections_5004F0 = func(*server.Server) { calls = append(calls, "restore") }
	WriteMapSections_426E20 = func(file *cryptfile.CryptFile, region *ntype.MapRegionCorners, world *server.Server) int {
		if world != srv {
			t.Fatal("the Go save did not pass its active world")
		}
		calls = append(calls, "sections")
		if region != nil || file == nil {
			t.Fatal("unexpected map section context")
		}
		if err := file.WriteU32(0x12345678); err != nil {
			t.Fatal(err)
		}
		return 1
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "generated.map")
	if !SaveMapFile_51E010(path, 1) || cryptfile.Global() != nil {
		t.Fatal("generated map did not save and close")
	}
	if want := []string{"walls", "sections", "restore"}; !reflect.DeepEqual(calls, want) {
		t.Fatalf("save calls %v, want %v", calls, want)
	}

	roundTrip := filepath.Join(dir, "unpacked.map")
	if err := cnxz.DecompressFile(filepath.Join(dir, "generated.nxz"), roundTrip); err != nil {
		t.Fatal(err)
	}
	readFile := func(name string) []byte {
		t.Helper()
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	if !bytes.Equal(readFile(path), readFile(roundTrip)) {
		t.Fatal("compressed map changed the encrypted file")
	}
	uncompressedPath := filepath.Join(dir, "uncompressed.map")
	if !SaveMapFile_51E010(uncompressedPath, 0) || !bytes.Equal(readFile(path), readFile(uncompressedPath)) {
		t.Fatal("uncompressed save changed the encrypted map")
	}
	if _, err := os.Stat(filepath.Join(dir, "uncompressed.nxz")); !os.IsNotExist(err) {
		t.Fatalf("uncompressed save produced an NXZ: %v", err)
	}

	cf, err := cryptfile.OpenFile(roundTrip, cryptfile.ReadOnly, crypt.MapKey)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cf.Close() })
	readWord := func(want uint32) {
		t.Helper()
		got, err := cf.ReadU32()
		if err != nil || got != want {
			t.Fatalf("reading map word: got %#x, want %#x, error %v", got, want, err)
		}
	}
	readWord(0xFADEFACE)
	var checksum [4]byte
	if err := cf.ReadMaybeAlign(checksum[:]); err != nil || checksum == [4]byte{} {
		t.Fatalf("reading checksum: %x, error %v", checksum, err)
	}
	readWord(8)
	readWord(4)
	readWord(0x12345678)
	if end, err := cf.ReadU8(); err != nil || end != 0 {
		t.Fatalf("reading end of generated map: %d, error %v", end, err)
	}

	calls = nil
	WriteMapSections_426E20 = func(_ *cryptfile.CryptFile, _ *ntype.MapRegionCorners, world *server.Server) int {
		if world != nil {
			t.Fatal("the legacy save did not use the active slot")
		}
		calls = append(calls, "sections")
		return 0
	}
	if Nox_xxx_mapSaveMap_51E010(filepath.Join(dir, "failed.map"), 1) || cryptfile.Global() != nil {
		t.Fatal("failed map section left a successful save or open file")
	}
	if want := []string{"walls", "sections", "restore"}; !reflect.DeepEqual(calls, want) {
		t.Fatalf("failed save calls %v, want %v", calls, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "failed.nxz")); !os.IsNotExist(err) {
		t.Fatalf("failed map generated an NXZ: %v", err)
	}
}

func TestMapSaveReportsWriteFailure(t *testing.T) {
	srv := newMapSaveTestState(t)
	wallTile := srv.Walls.CreateAtGrid(image.Pt(12, 8))
	if wallTile == nil {
		t.Fatal("could not place magic wall")
	}
	wallTile.Direction = 7
	ApplySavedWallDirections_5004D0 = func(*server.Server) { wallTile.Direction = 2 }
	ApplyMagicWallDirections_5004F0 = func(*server.Server) { wallTile.Direction = 7 }
	WriteMapSections_426E20 = func(file *cryptfile.CryptFile, _ *ntype.MapRegionCorners, _ *server.Server) int {
		if err := file.File.File.File.Close(); err != nil {
			t.Fatal(err)
		}
		return 1
	}
	if Nox_xxx_mapSaveMap_51E010(filepath.Join(t.TempDir(), "bad.map"), 0) {
		t.Fatal("an uncompressed save succeeded after its destination became unwritable")
	}
	if cryptfile.Global() != nil || wallTile.Direction != 7 {
		t.Fatal("failed save left an open stream or changed the live wall direction")
	}
}

func TestGoMapSavePreservesTheCallerStream(t *testing.T) {
	for _, tc := range []struct {
		name       string
		path       string
		writeOK    bool
		saveOK     bool
		wantWrites int
	}{
		{"complete", "complete.map", true, true, 1},
		{"open error", "missing/failed.map", true, false, 0},
		{"section error", "partial.map", false, false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			newMapSaveTestState(t)
			dir := t.TempDir()
			source := filepath.Join(dir, "incoming.bin")
			if err := os.WriteFile(source, []byte{0x17, 0x58}, 0o600); err != nil {
				t.Fatal(err)
			}
			incoming, err := cryptfile.OpenFile(source, cryptfile.ReadOnly, -1)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = incoming.Close() })
			cryptfile.SetGlobal(incoming)
			if value, err := incoming.ReadU8(); err != nil || value != 0x17 {
				t.Fatalf("first source byte = %#02x, %v", value, err)
			}
			writes := 0
			ApplySavedWallDirections_5004D0 = func(*server.Server) {}
			ApplyMagicWallDirections_5004F0 = func(*server.Server) {}
			WriteMapSections_426E20 = func(file *cryptfile.CryptFile, _ *ntype.MapRegionCorners, _ *server.Server) int {
				writes++
				if !tc.writeOK {
					return 0
				}
				return bool2int(file.WriteU8(0x69) == nil)
			}
			if got := SaveMapFile_51E010(filepath.Join(dir, tc.path), 0); got != tc.saveOK || writes != tc.wantWrites {
				t.Errorf("save result = %v after %d section writes, want %v after %d", got, writes, tc.saveOK, tc.wantWrites)
			}
			if cryptfile.Global() != incoming || incoming.File == nil {
				t.Fatal("save displaced or closed the caller's file")
			}
			if value, err := incoming.ReadU8(); err != nil || value != 0x58 {
				t.Errorf("second source byte = %#02x, %v", value, err)
			}
		})
	}
}

func TestLegacyMapSaveReplacesTheActiveStreamOnOpenError(t *testing.T) {
	newMapSaveTestState(t)
	dir := t.TempDir()
	previous, err := cryptfile.OpenFile(filepath.Join(dir, "previous.map"), cryptfile.WriteOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = previous.Close() })
	cryptfile.SetGlobal(previous)
	if Nox_xxx_mapSaveMap_51E010(filepath.Join(dir, "missing", "new.map"), 0) {
		t.Fatal("legacy save opened a nonexistent destination directory")
	}
	if previous.File != nil || cryptfile.Global() != nil {
		t.Fatal("legacy save did not close the active stream before attempting to open its destination")
	}
}
