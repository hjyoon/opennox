package opennox

import (
	"math"

	"github.com/opennox/opennox/v1/server"
)

// monsterHealthFraction_546EC4 retains GAME.EXE 00546EC4's unsigned
// WORD quotient in the ordinary gameplay 53-bit/round-toward-zero context.
// Read Max at PE32 +0x04 first. A zero Max selects 00583068's 1.0 before reading Cur.
// Both integers and the division residual are inside binary64's range.
func monsterHealthFraction_546EC4(health *server.HealthData) float64 {
	maximumHealth := health.Max
	if maximumHealth == 0 {
		return 1
	}
	currentHealth := health.Cur
	fraction := float64(currentHealth) / float64(maximumHealth)
	// Correct an upward nearest-even rounding locally. FMA obtains only
	// the exact residual sign; it does not contract an original operation
	// or change the thread's floating-point environment.
	if math.FMA(fraction, float64(maximumHealth), -float64(currentHealth)) > 0 {
		fraction = math.Nextafter(fraction, 0)
	}
	return fraction
}

func monsterHealthBelowResumeLevel_546EC4(monster *server.Object, update *server.MonsterUpdateData) bool {
	fraction := monsterHealthFraction_546EC4(monster.HealthData)
	// 00546EF5 reads the cached update's ResumeLevel at PE32 +0x540 after division.
	// FCOMP tests C0 alone: less/unordered passes, equal/greater fails.
	return !(fraction >= float64(update.ResumeLevel))
}
