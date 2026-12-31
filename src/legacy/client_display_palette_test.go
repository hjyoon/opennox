package legacy

import (
	"encoding/binary"
	"testing"
)

func TestDisplayPaletteSort48C580(t *testing.T) {
	// The low byte is the palette index. GAME.EXE compares the whole
	// little-endian word as unsigned, including that tie breaker.
	input := [...]uint32{0xffffffff, 0x80000000, 0xff, 0x100, 0x7fffffff, 0, 0x100, 0x101}
	want := [...]uint32{0, 0xff, 0x100, 0x100, 0x101, 0x7fffffff, 0x80000000, 0xffffffff}
	var colors [len(input)][4]byte
	for i, word := range input {
		binary.LittleEndian.PutUint32(colors[i][:], word)
	}
	before := colors
	sortDisplayPaletteColors_48C580(nil)
	sortDisplayPaletteColors_48C580(colors[3:3])
	sortDisplayPaletteColors_48C580(colors[3:4])
	if colors != before {
		t.Fatal("empty or single-color sort changed the palette")
	}
	sortDisplayPaletteColors_48C580(colors[:])
	for i, color := range colors {
		if got := binary.LittleEndian.Uint32(color[:]); got != want[i] {
			t.Fatalf("entry %d = %#08x, want %#08x", i, got, want[i])
		}
	}
}
