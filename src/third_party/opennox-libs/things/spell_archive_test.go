package things

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestSpellArchiveCountAndStrings(t *testing.T) {
	const nextTag = 0x54484E47
	for _, count := range []int32{0, -1, -2147483648} {
		wire := binary.LittleEndian.AppendUint32(nil, uint32(count))
		wire = binary.LittleEndian.AppendUint32(wire, nextTag)
		skip := NewReader(bytes.NewReader(wire))
		if err := skip.SkipSpellsSect(); err != nil {
			t.Errorf("skip %d spells: %v", count, err)
			continue
		}
		if tag, err := skip.readU32(); err != nil || tag != nextTag {
			t.Fatalf("tag after skipping %d spells = %08x, %v", count, tag, err)
		}
		read := NewReader(bytes.NewReader(wire))
		if spells, err := read.ReadSpellsSect(); err != nil || len(spells) != 0 {
			t.Fatalf("load %d spells: %v, %v", count, spells, err)
		}
		if tag, err := read.readU32(); err != nil || tag != nextTag {
			t.Fatalf("tag after loading %d spells = %08x, %v", count, tag, err)
		}
	}

	const suffix = "\x00ignored"
	const id = "SPELL_ANCHOR" + suffix
	const description = "spell:Description" + suffix
	wire := binary.LittleEndian.AppendUint32(nil, 1)
	wire = append(wire, byte(len(id)))
	wire = append(wire, id...)
	wire = append(wire, 195)
	wire = binary.LittleEndian.AppendUint16(wire, 55317)
	wire = append(wire, 1, 0)
	wire = binary.LittleEndian.AppendUint32(wire, 31)
	wire = binary.LittleEndian.AppendUint32(wire, 0)
	wire = binary.LittleEndian.AppendUint32(wire, 0xA5520491)
	wire = append(wire, byte(len("spell:Title"+suffix)))
	wire = append(wire, "spell:Title"+suffix...)
	wire = binary.LittleEndian.AppendUint16(wire, uint16(len(description)))
	wire = append(wire, description...)
	for _, sound := range []string{"BerserkerChargeInvoke", "NULL", "BerserkerChargeOff"} {
		wire = append(wire, byte(len(sound+suffix)))
		wire = append(wire, sound+suffix...)
	}
	wire = binary.LittleEndian.AppendUint32(wire, nextTag)
	input := NewReader(bytes.NewReader(wire))
	spells, err := input.ReadSpellsSect()
	if err != nil || len(spells) != 1 {
		t.Fatalf("read spell definition: %v, %v", spells, err)
	}
	got := spells[0]
	if got.ID != "SPELL_ANCHOR" || got.Title != "spell:Title" || got.Desc != "spell:Description" ||
		got.CastSound != "BerserkerChargeInvoke" || got.OnSound != "" || got.OffSound != "BerserkerChargeOff" {
		t.Errorf("incorrect spell strings: %q %q %q %q %q %q", got.ID, got.Title, got.Desc,
			got.CastSound, got.OnSound, got.OffSound)
	}
	if got.ManaCost != 195 || got.Price != 55317 || got.Flags != 0xA5520491 ||
		got.Icon.BagIndex != 31 || got.IconEnabled.BagIndex != 0 {
		t.Fatalf("incorrect spell fields: %+v", got)
	}
	if tag, err := input.readU32(); err != nil || tag != nextTag {
		t.Fatalf("tag after spell definition = %08x, %v", tag, err)
	}

	// The skip routine consumes the phoneme byte even when the live loader rejects it.
	wire[4+1+len(id)+1+2+1] = 9
	input = NewReader(bytes.NewReader(wire))
	if err := input.SkipSpellsSect(); err != nil {
		t.Fatal(err)
	}
	if tag, err := input.readU32(); err != nil || tag != nextTag {
		t.Fatalf("tag after skipping a spell definition = %08x, %v", tag, err)
	}
	if _, err := NewReader(bytes.NewReader(wire)).ReadSpellsSect(); err == nil {
		t.Fatal("loaded an invalid phoneme")
	}
}
