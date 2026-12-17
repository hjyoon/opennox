package server

import (
	"encoding/binary"
	"io"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestSpellArchiveSoundLookup_424740(t *testing.T) {
	previousData := datapath.Data()
	if !datapath.Found() {
		previousData = ""
	}
	dir := t.TempDir()
	datapath.SetData(dir)
	t.Cleanup(func() { datapath.SetData(previousData) })

	definition := things.Spell{
		ID: spell.SPELL_ANCHOR.String(), CastSound: "LoCK\x00suffix", OnSound: "LocK", OffSound: "wooDENdoORLOCKED",
	}
	wire := binary.LittleEndian.AppendUint32(nil, 1)
	wire = append(wire, byte(len(definition.ID)))
	wire = append(wire, definition.ID...)
	// Mana, price, gesture count, two icons, flags, and two empty translation keys.
	wire = append(wire, make([]byte, 1+2+1+2*4+4+1+2)...)
	for _, cue := range []string{definition.CastSound, definition.OnSound, definition.OffSound} {
		wire = append(wire, byte(len(cue)))
		wire = append(wire, cue...)
	}
	data, _ := alloc.CloneSlice(wire)
	file := binfile.NewMemFile(unsafe.Pointer(&data[0]), len(data))
	defer file.Free()

	check := func(t *testing.T, wantOn sound.ID) {
		t.Helper()
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			t.Fatal(err)
		}
		s := &Server{sm: strman.New()}
		s.Spells.init(s)
		if err := s.Spells.Read(file, nil, false); err != nil {
			t.Fatal(err)
		}
		defer alloc.Free(s.Spells.PhonemeTree())
		loaded := s.Spells.DefByInd(spell.SPELL_ANCHOR)
		if loaded == nil || loaded.CastSound != sound.SoundLock || loaded.OnSound != wantOn || loaded.OffSound != sound.SoundWoodenDoorLocked {
			t.Fatalf("spell cues = %+v, want lock/%v/wooden door locked", loaded, wantOn)
		}
		if offset, ok := file.CheckedOffset(); !ok || offset != len(wire) {
			t.Fatalf("SPEL offset = %d, valid %t, want %d", offset, ok, len(wire))
		}
	}
	t.Run("SPEL", func(t *testing.T) { check(t, 0) })
	definition.CastSound = "LoCK"
	if err := things.WriteSpellsYAML(filepath.Join(dir, "spells.yml"), []things.Spell{definition}); err != nil {
		t.Fatal(err)
	}
	t.Run("YAML", func(t *testing.T) { check(t, sound.SoundLock) })
}
