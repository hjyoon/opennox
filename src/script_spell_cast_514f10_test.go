package opennox

import (
	"math"
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/asm"
)

func TestClassicScriptLocationCastUsesOriginalHeading(t *testing.T) {
	origin := types.Ptf(1000, 1000)
	initialPosition := types.Ptf(1200, 1000)
	for _, tc := range []struct {
		name  string
		class object.Class
		want  types.Pointf
	}{
		{"mobile caster", 0, origin},
		{"immobile caster", object.ClassImmobile, initialPosition},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newClassicScriptMagicFixture(t)
			f.engine.Map.Init()
			t.Cleanup(f.engine.Map.Free)
			caster := f.objects["unowned"]
			oldCaster := scriptSpellCaster_753914
			scriptSpellCaster_753914 = caster
			t.Cleanup(func() { scriptSpellCaster_753914 = oldCaster })
			caster.ObjClass = tc.class
			caster.WorldPosition, caster.NextPosition, caster.PreviousPosition = initialPosition, initialPosition, initialPosition
			caster.NextFacingDirection = 37

			x, y, east := math.Float32bits(origin.X), math.Float32bits(origin.Y), math.Float32bits(1100)
			runClassicMapTargetBuiltin(t, f.engine, "CastProbe%map%33%-61", "SPELL_MARK_LOCATION", asm.BuiltinCastSpellLocationLocation, 0, 0, x, y, east, y)

			if caster.WorldPosition != tc.want || caster.NextPosition != tc.want || caster.PreviousPosition != tc.want {
				t.Fatalf("ImaginaryCaster positions = %v/%v/%v, want %v", caster.WorldPosition, caster.NextPosition, caster.PreviousPosition, tc.want)
			}
			if caster.FacingDirection != 0 || caster.NextFacingDirection != 37 {
				t.Fatalf("ImaginaryCaster directions = %d/%d, want 0/37", caster.FacingDirection, caster.NextFacingDirection)
			}
		})
	}
}

func TestClassicScriptCastDeadCasterGateDependsOnTargetKind(t *testing.T) {
	f := newClassicScriptMagicFixture(t)
	caster, target := f.objects["first"], f.objects["second"]
	caster.WorldPosition, target.WorldPosition = types.Ptf(1000, 1000), types.Ptf(1100, 1000)
	caster.ObjFlags |= object.FlagDead
	caster.FacingDirection = 37

	runClassicMapTargetBuiltin(t, f.engine, "CastProbe", "SPELL_MARK_LOCATION", asm.BuiltinCastSpellObjectObject, 0, 0, 21, 22)
	if caster.FacingDirection != 37 {
		t.Fatalf("object target changed dead caster heading to %d", caster.FacingDirection)
	}
	runClassicMapTargetBuiltin(t, f.engine, "CastProbe", "SPELL_MARK_LOCATION", asm.BuiltinCastSpellObjectLocation, 0, 0, 21, math.Float32bits(1100), math.Float32bits(1000))
	if caster.FacingDirection != 0 {
		t.Fatalf("location target left dead caster heading at %d, want 0", caster.FacingDirection)
	}
}
