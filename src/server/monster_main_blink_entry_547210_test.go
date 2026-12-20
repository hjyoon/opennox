package server

import (
	"testing"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/opennox/v1/common/unit/ai"
)

func TestMonsterMainBlink547210EntryCallsImmediateServiceBeforeExistingFlee(t *testing.T) {
	for _, existingFlee := range []bool{false, true} {
		t.Run(map[bool]string{false: "fight", true: "already-fleeing"}[existingFlee], func(t *testing.T) {
			s, unit, update, _ := newMonsterMainFleeTest547210(t)
			update.StatusFlags = object.MonStatusCanCastSpells
			update.SpellFlags[spell.SPELL_BLINK] = 0x80000000 // any nonzero spell slot qualifies
			update.RetreatSpellReadyFrame = s.Frame()
			update.RetreatSpellCooldownMin, update.RetreatSpellCooldownMax = 7, 7
			if existingFlee {
				update.AIStack[0].Action = uint32(ai.ACTION_FLEE)
			}
			beforeStack := update.AIStack
			calls, randomCalls := 0, 0
			handled := s.MonsterMainNativeRuntime547210(unit, MonsterMainRuntime547210{
				CastSpell: func(id int32, caster *Object, arg *SpellAcceptArg) {
					calls++
					if id != 4 || caster != unit || arg.Obj != unit || arg.Pos != unit.WorldPosition {
						t.Fatal("MainAI did not pass the live native unit and position to Blink")
					}
				},
				RandomInt: func(min, max int) int {
					randomCalls++
					if calls != 1 || min != 7 || max != 7 {
						t.Fatal("Blink cooldown randomization did not follow the immediate cast")
					}
					return 7
				},
			})
			if !handled || calls != 1 || randomCalls != 1 || update.RetreatSpellReadyFrame != 107 ||
				update.AIStack != beforeStack || update.AIStackIndex != 0 {
				t.Fatalf("MainAI Blink = handled %t, cast %d, RNG %d, deadline %d, stack index %d",
					handled, calls, randomCalls, update.RetreatSpellReadyFrame, update.AIStackIndex)
			}
		})
	}
}
