package legacy

import (
	"math"
	"testing"
	"unsafe"
)

func TestAddressableWordsNativeLayout(t *testing.T) {
	if count := unsafe.Sizeof(legacyAddressableWordState{}) / 4; count != 50 {
		t.Fatalf("addressable words = %d", count)
	}
	if collisionPushScaleNative550F80() != 40 || collisionSpringNative5488B0() != 100 {
		t.Fatal("initial float coefficient bits changed")
	}
	cache := GlyphSpellTypeCache_833B34()
	before := *cache
	defer func() { *cache = before }()
	*cache = math.MaxUint32
	if legacyAddressableWords.glyphSpellTypeIndex_833B34 != math.MaxUint32 || GlyphSpellTypeCache_833B34() != cache {
		t.Fatal("glyph readers must share one unsigned DWORD")
	}
}
