package opennox

import (
	"testing"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestGlyphChainUpdateDispatch(t *testing.T) {
	detonate := legacy.DetonateGlyphOnUpdate_538280
	t.Cleanup(func() { legacy.DetonateGlyphOnUpdate_538280 = detonate })
	var calls int
	glyph := &server.Object{Update: legacy.GlyphDetonateUpdatePointer_538280()}
	legacy.DetonateGlyphOnUpdate_538280 = func(obj *server.Object) {
		if obj != glyph {
			t.Fatalf("chain detonation received object %p, want %p", obj, glyph)
		}
		calls++
	}

	glyph.CallUpdate()
	if calls != 1 {
		t.Fatalf("chain detonation ran %d times, want 1", calls)
	}
}
