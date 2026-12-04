//go:build cgo

package legacy

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"unsafe"

	"github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/legacy/cnxz"
)

func TestMapgenSaveGoRoundTrip(t *testing.T) {
	newMapgenWallTestState(t)
	t.Cleanup(func() { _ = cryptfile.Close() })
	oldSet, oldRestore, oldSections := ApplySavedWallDirections_5004D0, ApplyMagicWallDirections_5004F0, Nox_xxx_mapWriteSectionsMB_426E20
	t.Cleanup(func() {
		ApplySavedWallDirections_5004D0, ApplyMagicWallDirections_5004F0, Nox_xxx_mapWriteSectionsMB_426E20 = oldSet, oldRestore, oldSections
	})
	for _, off := range []uintptr{mapgenMinWallX, mapgenMinWallY, mapWallOffsetX, mapWallOffsetY} {
		p := memmap.PtrUint32(0x5D4594, off)
		old := *p
		t.Cleanup(func() { *p = old })
	}

	var calls []string
	ApplySavedWallDirections_5004D0 = func() { calls = append(calls, "walls") }
	ApplyMagicWallDirections_5004F0 = func() { calls = append(calls, "restore") }
	Nox_xxx_mapWriteSectionsMB_426E20 = func(region unsafe.Pointer) int {
		calls = append(calls, "sections")
		if region != nil || cryptfile.Global() == nil {
			t.Fatal("unexpected map section context")
		}
		if err := cryptfile.Global().WriteU32(0x12345678); err != nil {
			t.Fatal(err)
		}
		return 1
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "generated.map")
	if !Nox_xxx_mapSaveMap_51E010(path, 1) || cryptfile.Global() != nil {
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
	readWord(256)
	readWord(256)
	readWord(0x12345678)
	if end, err := cf.ReadU8(); err != nil || end != 0 {
		t.Fatalf("reading end of generated map: %d, error %v", end, err)
	}

	calls = nil
	Nox_xxx_mapWriteSectionsMB_426E20 = func(unsafe.Pointer) int {
		calls = append(calls, "sections")
		return 0
	}
	if Nox_xxx_mapSaveMap_51E010(filepath.Join(dir, "failed.map"), 1) || cryptfile.Global() != nil {
		t.Fatal("failed map section left a successful save or open file")
	}
	if want := []string{"walls", "sections"}; !reflect.DeepEqual(calls, want) {
		t.Fatalf("failed save calls %v, want %v", calls, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "failed.nxz")); !os.IsNotExist(err) {
		t.Fatalf("failed map generated an NXZ: %v", err)
	}
}
