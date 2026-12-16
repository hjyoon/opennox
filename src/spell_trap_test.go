package opennox

import (
	"math"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"
	"github.com/stretchr/testify/require"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestBomberCountBelowOriginalCastLimit538070(t *testing.T) {
	// The signed-DWORD count and binary32 limit were compared by GAME.EXE
	// 00538063–0053807C with the startup x87 control word.
	for _, tc := range []struct {
		limit float32
		want  [4]bool
	}{
		{0, [4]bool{}},
		{2, [4]bool{true, true, false, false}},
		{2.25, [4]bool{true, true, true, false}},
		{math.Float32frombits(0x403fffff), [4]bool{true, true, true, false}},
		{3, [4]bool{true, true, true, false}},
		{float32(math.NaN()), [4]bool{}},
	} {
		for count, allowed := range tc.want {
			if got := bomberCountBelowLimit_538070(int32(count), tc.limit); got != allowed {
				t.Errorf("Bomber count=%d cap=%g: allowed=%t want=%t", count, tc.limit, got, allowed)
			}
		}
	}
}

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

func TestGlyphDetonation537CDCRereadsSlotAndLowCount(t *testing.T) {
	glyph := &server.Object{}
	owner := &server.Object{ObjClass: object.ClassPlayer}
	data := &server.GlyphInitData{Spells: [5]uint32{7, 17, 23}, SpellsCnt: 0xabcd0003}
	var flagChecks, prechecks, powerChecks, casts []spell.ID
	castStoredGlyphSpells_537CDC(glyph, owner, data, false, glyphSpellCallbacks{
		hasFlags: func(id spell.ID, flags things.SpellFlags) bool {
			require.Equal(t, things.SpellFlagUnk1, flags)
			flagChecks = append(flagChecks, id)
			if id == 7 {
				data.Spells[0] = 8
			}
			return id == 17
		},
		precheck: func(unit *server.Object, id spell.ID) int32 {
			require.Same(t, owner, unit)
			prechecks = append(prechecks, id)
			data.Spells[0] = 9
			return 0
		},
		power: func(id spell.ID, unit *server.Object) int32 {
			require.Same(t, owner, unit)
			powerChecks = append(powerChecks, id)
			data.Spells[0] = 10
			return 4
		},
		cast: func(id spell.ID, source, caster, origin *server.Object, args *server.SpellAcceptArg, level int) bool {
			require.Same(t, owner, source)
			require.Same(t, owner, caster)
			require.Same(t, glyph, origin)
			require.Same(t, &data.SpellArg, args)
			require.Equal(t, 4, level)
			casts = append(casts, id)
			data.SpellsCnt = 0xabcd0002
			return true
		},
	})
	require.Equal(t, []spell.ID{7, 17}, flagChecks)
	require.Equal(t, []spell.ID{8}, prechecks)
	require.Equal(t, []spell.ID{9}, powerChecks)
	require.Equal(t, []spell.ID{10}, casts)
}

func TestGlyphDetonation537CDCRereadsNonPlayerSpellWithExplicitTarget(t *testing.T) {
	data := &server.GlyphInitData{Spells: [5]uint32{7}, SpellsCnt: 1}
	var casts []spell.ID
	castStoredGlyphSpells_537CDC(&server.Object{}, &server.Object{ObjClass: object.ClassMonster}, data, true, glyphSpellCallbacks{
		hasFlags: func(spell.ID, things.SpellFlags) bool { return true },
		precheck: func(_ *server.Object, id spell.ID) int32 {
			require.Equal(t, spell.ID(7), id)
			data.Spells[0] = 8
			return 0
		},
		power: func(spell.ID, *server.Object) int32 {
			t.Fatal("the non-player branch uses the fixed spell level")
			return 0
		},
		cast: func(id spell.ID, _, _, _ *server.Object, _ *server.SpellAcceptArg, level int) bool {
			require.Equal(t, 2, level)
			casts = append(casts, id)
			return true
		},
	})
	require.Equal(t, []spell.ID{8}, casts)
}
