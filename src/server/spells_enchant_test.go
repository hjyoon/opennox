package server

import (
	"testing"

	"github.com/opennox/libs/spell"
)

func TestEnchantmentSpellIDsMatchOriginal424920(t *testing.T) {
	// Captured from the 32 entries read by GAME.EXE 00424920.
	original := [...]spell.ID{
		0x27, 0x36, 0x03, 0x0c, 0x48, 0x4a, 0x00, 0x00,
		0x46, 0x24, 0x83, 0x1a, 0x00, 0x82, 0x01, 0x2a,
		0x0f, 0x3e, 0x40, 0x3f, 0x3d, 0x25, 0x47, 0x28,
		0x7f, 0x20, 0x33, 0x43, 0x09, 0x37, 0x00, 0x00,
	}
	for i := range 256 {
		var want spell.ID
		if i < len(original) {
			want = original[i]
		}
		if got := EnchantID(i).Spell(); got != want {
			t.Errorf("enchantment %d maps to spell %d, want %d", i, got, want)
		}
	}
}
