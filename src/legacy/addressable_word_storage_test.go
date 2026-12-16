package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestAddressableWordsNativeLayout(t *testing.T) {
	if count := unsafe.Sizeof(legacyAddressableWordState{}) / 4; count != 48 {
		t.Fatalf("addressable words = %d", count)
	}
	if collisionPushScaleNative550F80() != 40 || collisionSpringNative5488B0() != 100 {
		t.Fatal("initial float coefficient bits changed")
	}
}

func TestSpellTypeCachesSharePE32Words(t *testing.T) {
	tests := []struct {
		name    string
		address uintptr
		cache   func() *uint32
	}{
		{"Glyph", 0x833B34, GlyphSpellTypeCache_833B34},
		{"Meteor", 0x833B90, MeteorTypeCache_833B90},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			word := memmap.PtrUint32(0x5D4594, test.address-0x5D4594)
			before := *word
			t.Cleanup(func() { *word = before })
			if got := test.cache(); got != word {
				t.Fatalf("cache = %p, PE32 word %08X = %p", got, test.address, word)
			}
			*test.cache() = math.MaxUint32
			if *word != math.MaxUint32 {
				t.Fatalf("cast cache write stored %08X in the PE32 word", *word)
			}
		})
	}
}
