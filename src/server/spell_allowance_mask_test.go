package server

import (
	"encoding/binary"
	"testing"

	"github.com/opennox/libs/spell"
)

func TestSpellAllowanceMaskEdits453FA0(t *testing.T) {
	for index := range 160 {
		id := spell.ID(index)
		bit := uint32(1) << (index % 32)
		var mask SpellAllowanceMask
		if got := mask.SetAllowed(id, true); got != bit || !mask.Allows(id) {
			t.Fatalf("enabling spell %d returned %#x and allowed %t, want %#x and true", id, got, mask.Allows(id), bit)
		}
		wire := mask.LittleEndianBytes()
		for word, value := range mask.Words {
			var want uint32
			if word == index/32 {
				want = bit
			}
			if value != want {
				t.Fatalf("enabling spell %d wrote %#x to word %d, want %#x", id, value, word, want)
			}
			if got := binary.LittleEndian.Uint32(wire[4*word:]); got != want {
				t.Fatalf("wire word %d = %#x, want %#x", word, got, want)
			}
		}
		if got := mask.SetAllowed(id, false); got != ^bit || mask.Words != [5]uint32{} {
			t.Fatalf("disabling spell %d returned %#x and words %x, want %#x and zero words", id, got, mask.Words, ^bit)
		}
	}
	for _, id := range []spell.ID{-1, 160} {
		want := SpellAllowanceMask{Words: [5]uint32{1, 2, 3, 4, 5}}
		mask := want
		if got := mask.SetAllowed(id, true); got != 0 || mask.Allows(id) || mask != want {
			t.Fatalf("spell %d outside the five-word mask changed or exposed data", id)
		}
	}
}

func TestApplySpellAllowanceMask4540E0(t *testing.T) {
	masks := []SpellAllowanceMask{
		{},
		{Words: [5]uint32{0xffffffff, 0xffffffff, 0xffffffff, 0xffffffff, 0xffffffff}},
		{Words: [5]uint32{0x80000001, 0xaaaaaaaa, 0x01234567, 0xfedcba98, 0x80000101}},
	}
	for _, mask := range masks {
		var spells serverSpells
		spells.byID = make(map[spell.ID]*SpellDef)
		for index := range 160 {
			id := spell.ID(index)
			spells.byID[id] = &SpellDef{ID: id, Enabled: true}
		}
		spells.ApplyAllowanceMask(&mask)
		for index := range 160 {
			want := true
			if 1 <= index && index < SpellsMax {
				want = mask.Words[index/32]&(uint32(1)<<(index%32)) != 0
			}
			if got := spells.byID[spell.ID(index)].Enabled; got != want {
				t.Fatalf("spell %d enabled = %t for mask %x, want %t", index, got, mask.Words, want)
			}
		}
	}
}
