package opennox

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/maps"
	"github.com/opennox/noxcrypt"

	"github.com/opennox/opennox/v1/legacy/cnxz"
)

func TestRemoteMapFilename(t *testing.T) {
	for input, want := range map[string]string{
		"Arena":                      "arena.map",
		`maps\Arena.V2\Arena.V2.MAP`: "arena.v2.map",
		"maps/Arena.V2/Arena.V2.map": "arena.v2.map",
		"":                           "",
		"...map":                     "",
	} {
		if got := remoteMapFilename(input); got != want {
			t.Errorf("remoteMapFilename(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestRestoreMapFromNXZ(t *testing.T) {
	const wantCRC = 0x27de9016
	for _, tc := range []struct {
		name       string
		existing   bool
		archiveCRC uint32
		truncated  bool
		wantErr    bool
	}{
		{name: "compressed cache only", archiveCRC: wantCRC},
		{name: "replace stale map", existing: true, archiveCRC: wantCRC},
		{name: "preserve map on CRC mismatch", existing: true, archiveCRC: wantCRC + 2, wantErr: true},
		{name: "preserve map on truncated archive", existing: true, truncated: true, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			mapPath := filepath.Join(dir, "arena.map")
			nxzPath := filepath.Join(dir, "arena.nxz")
			var old []byte
			if tc.existing {
				old = writeMapCRCFixture(t, mapPath, wantCRC+1)
			}
			var want []byte
			if tc.truncated {
				if err := os.WriteFile(nxzPath, []byte{16, 0, 0, 0, 0}, 0o600); err != nil {
					t.Fatal(err)
				}
			} else {
				source := filepath.Join(t.TempDir(), "arena.map")
				want = writeMapCRCFixture(t, source, tc.archiveCRC)
				if err := cnxz.CompressFile(source, nxzPath); err != nil {
					t.Fatal(err)
				}
			}
			if err := restoreMapFromNXZ(mapPath, wantCRC); (err != nil) != tc.wantErr {
				t.Fatalf("restoreMapFromNXZ error = %v, want error %v", err, tc.wantErr)
			}
			if tc.wantErr {
				want = old
			} else if err := checkMapFileCRC(mapPath, wantCRC); err != nil {
				t.Fatalf("restored cache failed CRC validation: %v", err)
			}
			got, err := os.ReadFile(mapPath)
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("map file = %x, want %x, error = %v", got, want, err)
			}
			if entries, err := os.ReadDir(dir); err != nil || len(entries) != 2 {
				t.Fatalf("cache directory = %v, error = %v", entries, err)
			}
		})
	}
}

func writeMapCRCFixture(t *testing.T, path string, crc uint32) []byte {
	t.Helper()
	cipher, err := crypt.NewCipher(crypt.MapKey)
	if err != nil {
		t.Fatal(err)
	}
	var data [16]byte
	binary.LittleEndian.PutUint32(data[:4], maps.Magic)
	binary.LittleEndian.PutUint32(data[8:12], crc)
	for i := 0; i < len(data); i += crypt.Block {
		block := data[i : i+crypt.Block]
		cipher.Encrypt(block, block)
	}
	if err := os.WriteFile(path, data[:], 0o600); err != nil {
		t.Fatal(err)
	}
	return data[:]
}
