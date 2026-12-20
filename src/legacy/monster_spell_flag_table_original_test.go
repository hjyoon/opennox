package legacy

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type originalMonsterSpellFlagRecord struct {
	Name                string
	Version             int
	Read                bool
	Before, Wire, After []byte
}

// GAME.EXE 0052916C and 0052B270 switch from 137 DWORDs to named records at
// version 34. The fixture exercises both callers and both transfer modes.
func TestOriginalMonsterSpellFlagTable52916C(t *testing.T) {
	checkOriginalMonsterSpellFlagRecords(t, "monster_spell_flag_table_52916c_original.json", 36)
}

func checkOriginalMonsterSpellFlagRecords(t *testing.T, fixtureName string, count int) {
	t.Helper()
	fixture, err := os.ReadFile(filepath.Join("testdata", fixtureName))
	if err != nil {
		t.Fatal(err)
	}
	var records []originalMonsterSpellFlagRecord
	if err := json.Unmarshal(fixture, &records); err != nil {
		t.Fatal(err)
	}
	if len(records) != count {
		t.Fatalf("original fixture contains %d records, want %d", len(records), count)
	}
	for _, record := range records {
		t.Run(record.Name, func(t *testing.T) { checkOriginalMonsterSpellFlagRecord(t, record) })
	}
}

func checkOriginalMonsterSpellFlagRecord(t *testing.T, record originalMonsterSpellFlagRecord) {
	t.Helper()
	const marker = 0x10203040
	update := &server.MonsterUpdateData{
		RetreatSpellReadyFrame: 0xbebafeca,
		UseDefaultSpells:       0xefbeadde,
		SpellPower:             0x12345678,
	}
	flags := update.SpellFlags[:]
	if len(record.Before) != 4*len(flags) || len(record.After) != 4*len(flags) {
		t.Fatal("incomplete original table")
	}
	for id := range flags {
		flags[id] = binary.LittleEndian.Uint32(record.Before[4*id:])
	}
	path := filepath.Join(t.TempDir(), "spell-flags.bin")
	mode := cryptfile.WriteOnly
	if record.Read {
		mode = cryptfile.ReadOnly
		if err := os.WriteFile(path, binary.LittleEndian.AppendUint32(record.Wire, marker), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cf, err := cryptfile.OpenFile(path, mode, -1)
	if err != nil {
		t.Fatal(err)
	}
	if err := monsterXferDefinitionSpells528DB0(cf, update, record.Version); err != nil {
		_ = cf.Close()
		t.Fatal(err)
	}
	if record.Read {
		if next, err := monsterRWU32(cf, 0); err != nil || next != marker {
			t.Errorf("DWORD after table = %#x, %v", next, err)
		}
	}
	if err := cf.Close(); err != nil {
		t.Fatal(err)
	}
	for id, value := range flags {
		if want := binary.LittleEndian.Uint32(record.After[4*id:]); value != want {
			t.Fatalf("spell flags at ID %d = %#x, want %#x", id, value, want)
		}
	}
	if update.RetreatSpellReadyFrame != 0xbebafeca || update.UseDefaultSpells != 0xefbeadde || update.SpellPower != 0x12345678 {
		t.Error("fields beside the table changed")
	}
	if !record.Read {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(data, record.Wire) {
			t.Fatalf("written table differs from the original (%d bytes, want %d)", len(data), len(record.Wire))
		}
	}
}
