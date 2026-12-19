package legacy

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/opennox/v1/internal/cryptfile"
)

// GAME.EXE 00528DFD and 0052AE17 transfer a signed WORD. The fixture records
// the value passed to the base object transfer and the two save bytes.
func TestOriginalCreatureMapVersion(t *testing.T) {
	fixture, err := os.ReadFile("testdata/creature_map_version_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Kind    string
		Encoded uint16
		Write   bool
		Version *int
	}
	if err := json.Unmarshal(fixture, &cases); err != nil || len(cases) < 38 {
		t.Fatalf("read original creature map versions: %d cases, %v", len(cases), err)
	}
	for _, tc := range cases {
		name := fmt.Sprintf("%s/%04x", tc.Kind, tc.Encoded)
		if tc.Write {
			name = tc.Kind + "/write"
		}
		t.Run(name, func(t *testing.T) {
			current := uint16(monsterXferVersion528DB0)
			if tc.Kind == "npc" {
				current = npcXferVersion52ADE0
			}
			path := filepath.Join(t.TempDir(), "version.bin")
			var encoded [2]byte
			binary.LittleEndian.PutUint16(encoded[:], tc.Encoded)
			mode := cryptfile.WriteOnly
			if !tc.Write {
				mode = cryptfile.ReadOnly
				if err := os.WriteFile(path, encoded[:], 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cf, err := cryptfile.OpenFile(path, mode, -1)
			if err != nil {
				t.Fatal(err)
			}
			version, transferErr := transferCreatureMapVersion(cf, current)
			if err := cf.Close(); err != nil {
				t.Fatal(err)
			}
			if tc.Version == nil {
				want := fmt.Sprintf("unsupported version %d", int16(tc.Encoded))
				if transferErr == nil || transferErr.Error() != want {
					t.Fatalf("accepted version: %d, %v, want %q", version, transferErr, want)
				}
				return
			}
			if transferErr != nil || version != *tc.Version {
				t.Fatalf("version = %d, %v, want %d", version, transferErr, *tc.Version)
			}
			if tc.Write {
				output, err := os.ReadFile(path)
				if err != nil || string(output) != string(encoded[:]) {
					t.Fatalf("written version = %x, %v, want %x", output, err, encoded)
				}
			}
		})
	}
}

func TestCreatureMapVersionReportsShortRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "version.bin")
	if err := os.WriteFile(path, []byte{monsterXferVersion528DB0}, 0o600); err != nil {
		t.Fatal(err)
	}
	cf, err := cryptfile.OpenFile(path, cryptfile.ReadOnly, -1)
	if err != nil {
		t.Fatal(err)
	}
	defer cf.Close()
	if _, err := transferCreatureMapVersion(cf, monsterXferVersion528DB0); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("short version read: %v", err)
	}
}
