package legacy

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE performs these lookups before transferring each ScriptID, even
// while reading. Inspect the real cache after removing the fixture objects
// from active lookup so a skip in either mode cannot pass unnoticed.
func TestOriginalMonsterTargetTransfer52A1F0(t *testing.T) {
	var cases []struct {
		Name                             string
		Read, Zero                       bool
		Heard, Previous                  uint32
		Path, Queried                    []uint32
		Wire                             string
		HeardID, PreviousID, PreferredID int32
		PathIDs                          []int32
	}
	data, err := os.ReadFile("testdata/monster_target_transfer_52a1f0_original.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 12 {
		t.Fatalf("fixture contains %d cases, want 12", len(cases))
	}
	owner, update := newMonsterActionDataTestObject(t)
	world := owner.Server()
	for _, row := range cases {
		t.Run(row.Name, func(t *testing.T) {
			world.ObjectNetCodeCacheClear4ECFE0()
			world.Objs.List = nil
			targets := make(map[uint32]*server.Object)
			for _, code := range []uint32{0, 11, 12, 13, 14} {
				if code == 0 && !row.Zero {
					continue
				}
				obj := &server.Object{NetCode: code, ScriptIDVal: 301 + int32(code), ObjNext: world.Objs.List}
				world.Objs.List = obj
				targets[code] = obj
			}
			*update = server.MonsterUpdateData{
				HeardSourceNetCode:   row.Heard,
				PreviousEnemyNetCode: row.Previous,
				PreferredEnemy:       targets[13],
				PathTraversalCount:   uint8(len(row.Path)),
			}
			copy(update.PathTraversalNetCodes[:], row.Path)
			wire, err := hex.DecodeString(row.Wire)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "targets.bin")
			mode := cryptfile.WriteOnly
			if row.Read {
				mode = cryptfile.ReadOnly
				if err := os.WriteFile(path, append(wire, 0x5a), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cf, err := cryptfile.OpenFile(path, mode, -1)
			if err != nil {
				t.Fatal(err)
			}
			defer cf.Close()
			var refs server.MonsterActionRefs
			if err := monsterXferActionDataV4Tail529CE0(cf, owner, &refs, 0); err != nil {
				t.Fatal(err)
			}
			if row.Read {
				if got, err := cf.ReadU8(); err != nil || got != 0x5a {
					t.Fatalf("next field = %x, %v, want 5a", got, err)
				}
				if refs.HeardSourceScriptID != row.HeardID || refs.PreviousEnemyScriptID != row.PreviousID ||
					refs.Preferred != row.PreferredID || int(update.PathTraversalCount) != len(row.PathIDs) ||
					!slices.Equal(refs.TraversalScriptIDs[:update.PathTraversalCount], row.PathIDs) {
					t.Errorf("stored script IDs = %+v, want heard %d, previous %d, preferred %d, path %v", refs,
						row.HeardID, row.PreviousID, row.PreferredID, row.PathIDs)
				}
			} else {
				if err := cf.Close(); err != nil {
					t.Fatal(err)
				}
				actual, err := os.ReadFile(path)
				if err != nil || !bytes.Equal(actual, wire) {
					t.Errorf("wire = %x, %v, want %x", actual, err, wire)
				}
			}
			world.Objs.List = nil
			for code, target := range targets {
				want := target
				if !slices.Contains(row.Queried, code) {
					want = nil
				}
				if got := world.ObjectFromNetCode4ECCB0(code); got != want {
					t.Errorf("cached target for network code %d = %p, want %p", code, got, want)
				}
			}
		})
	}
}
