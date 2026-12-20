package legacy

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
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

func TestOriginalMonsterNamedSpellDecode529230(t *testing.T) {
	checkOriginalMonsterSpellFlagRecords(t, "monster_spell_flag_parser_529230_original.json", 6)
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
	checkMonsterMapSpellRecord(t, record.Read, record.Wire, func(cf *cryptfile.CryptFile) error {
		return monsterXferDefinitionSpells528DB0(cf, update, record.Version)
	})
	for id, value := range flags {
		if want := binary.LittleEndian.Uint32(record.After[4*id:]); value != want {
			t.Fatalf("spell flags at ID %d = %#x, want %#x", id, value, want)
		}
	}
	if update.RetreatSpellReadyFrame != 0xbebafeca || update.UseDefaultSpells != 0xefbeadde || update.SpellPower != 0x12345678 {
		t.Error("fields beside the table changed")
	}
}

type originalMonsterAutomaticSpellState struct {
	Power, Aim, Strength, Speed, LoadOptions uint32
	Glyph                                    [3]uint32
}

// The original transfers the spell timings and three automatic spell IDs at
// 0052951A for monsters and 0052B63D for NPCs.
func TestOriginalMonsterAutomaticSpellNames52951A(t *testing.T) {
	fixture, err := os.ReadFile("testdata/monster_automatic_spells_52951a_original.json")
	if err != nil {
		t.Fatal(err)
	}
	var records []struct {
		Name          string
		NPC, Read     bool
		Version       int
		Before, After originalMonsterAutomaticSpellState
		Wire          []byte
	}
	if err := json.Unmarshal(fixture, &records); err != nil {
		t.Fatal(err)
	}
	if len(records) != 21 {
		t.Fatalf("original fixture contains %d records, want 21", len(records))
	}
	for _, record := range records {
		t.Run(record.Name, func(t *testing.T) {
			before := record.Before
			update := &server.MonsterUpdateData{
				SpellPower:            before.Power,
				SpellAimAccuracy:      math.Float32frombits(before.Aim),
				NPCStrength:           before.Strength,
				NPCSpeedSetting:       math.Float32frombits(before.Speed),
				DefinitionLoadOptions: before.LoadOptions,
				BomberGlyphSpell1:     before.Glyph[0],
				BomberGlyphSpell2:     before.Glyph[1],
				BomberGlyphSpell3:     before.Glyph[2],
			}
			checkMonsterMapSpellRecord(t, record.Read, record.Wire, func(cf *cryptfile.CryptFile) error {
				return monsterXferDefinitionTimings528DB0(cf, update, record.Version, record.NPC)
			})
			got := originalMonsterAutomaticSpellState{
				Power:       update.SpellPower,
				Aim:         math.Float32bits(update.SpellAimAccuracy),
				Strength:    update.NPCStrength,
				Speed:       math.Float32bits(update.NPCSpeedSetting),
				LoadOptions: update.DefinitionLoadOptions,
				Glyph:       update.BomberGlyphSpells(),
			}
			if got != record.After {
				t.Errorf("automatic spell fields = %+v, want %+v", got, record.After)
			}
		})
	}
}

func checkMonsterMapSpellRecord(t *testing.T, read bool, wire []byte, transfer func(*cryptfile.CryptFile) error) {
	t.Helper()
	const marker = 0x10203040
	path := filepath.Join(t.TempDir(), "map-spell-record.bin")
	mode := cryptfile.WriteOnly
	if read {
		mode = cryptfile.ReadOnly
		if err := os.WriteFile(path, binary.LittleEndian.AppendUint32(wire, marker), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cf, err := cryptfile.OpenFile(path, mode, -1)
	if err != nil {
		t.Fatal(err)
	}
	if err := transfer(cf); err != nil {
		_ = cf.Close()
		t.Fatal(err)
	}
	if read {
		if next, err := monsterRWU32(cf, 0); err != nil || next != marker {
			t.Errorf("DWORD after record = %#x, %v", next, err)
		}
	}
	if err := cf.Close(); err != nil {
		t.Fatal(err)
	}
	if !read {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(data, wire) {
			t.Fatalf("written spell record differs from the original (%d bytes, want %d)", len(data), len(wire))
		}
	}
}
