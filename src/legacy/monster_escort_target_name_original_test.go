package legacy

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 00529125 and 0052B224 transfer the name's length and raw bytes,
// then add one terminator. Test the rest of the fixed-width field as well.
func TestOriginalMonsterEscortTargetName529125(t *testing.T) {
	fixture, err := os.ReadFile("testdata/monster_escort_target_name_529125_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name                string
		Read                bool
		Before, Wire, After []byte
	}
	if err := json.Unmarshal(fixture, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 32 {
		t.Fatalf("original escort name fixture contains %d cases, want 32", len(cases))
	}
	for _, row := range cases {
		t.Run(row.Name, func(t *testing.T) {
			update := &server.MonsterUpdateData{
				InitialAction:         0x23456789,
				StatusFlags:           0x12345678,
				DefinitionLoadOptions: 0xcdef89ab,
			}
			buf := update.EscortTargetName[:]
			copy(buf, row.Before)
			path := filepath.Join(t.TempDir(), "escort-name.bin")
			mode := cryptfile.WriteOnly
			if row.Read {
				mode = cryptfile.ReadOnly
				if err := os.WriteFile(path, row.Wire, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cf, err := cryptfile.OpenFile(path, mode, -1)
			if err != nil {
				t.Fatal(err)
			}
			xferErr := monsterXferEscortTargetName529125(cf, update)
			if closeErr := cf.Close(); closeErr != nil {
				t.Fatal(closeErr)
			}
			if xferErr != nil {
				t.Fatal(xferErr)
			}
			if !bytes.Equal(buf, row.After) {
				t.Errorf("escort name field = %x, want %x", buf, row.After)
			}
			if update.InitialAction != 0x23456789 || update.StatusFlags != 0x12345678 || update.DefinitionLoadOptions != 0xcdef89ab {
				t.Error("fields beside the escort target name changed")
			}
			if !row.Read {
				written, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(written, row.Wire) {
					t.Errorf("escort name record = %x, want %x", written, row.Wire)
				}
			}
		})
	}
}
