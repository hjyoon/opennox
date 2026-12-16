package opennox

import (
	"math"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// monsterRegenerateHP_50A6CA applies the original three-minute recovery clock
// and the script-configured OpenNox regeneration rates.
func monsterRegenerateHP_50A6CA(unit *server.Object) {
	health := unit.HealthData
	if health == nil || unit.Flags().Has(object.FlagDead) {
		return
	}
	s := unit.Server()
	frame, tickRate := s.Frame(), s.TickRate()
	if frame-unit.DamageFrame <= tickRate || health.Max == 0 || health.Cur >= health.Max {
		return
	}

	// 0050A715 divides the original DWORD interval by the maximum HP.
	intervalFrames := 180 * tickRate
	framesPerPoint := intervalFrames / uint32(health.Max)
	ext := unit.GetExt()
	if ext != nil && ext.HealthRegenToMax > 0 {
		customFrames := s.DurToFrames(ext.HealthRegenToMax)
		intervalFrames = uint32(customFrames)
		framesPerPoint = uint32(customFrames / int(health.Max))
	}
	amount := 1
	if framesPerPoint == 0 {
		// OpenNox heals multiple points per frame when maximum HP exceeds the interval.
		framesPerPoint = 1
		amount = max(1, int(uint32(health.Max)/intervalFrames))
	}
	if ext != nil && ext.HealthRegenPerFrame >= 0 {
		whole, fraction := math.Modf(float64(ext.HealthRegenPerFrame))
		amount = int(whole)
		if fraction != 0 {
			carry, remainder := math.Modf(float64(ext.HealthFraction) + fraction)
			amount += int(carry)
			ext.HealthFraction = float32(remainder)
		}
		framesPerPoint = 1
	}
	if amount != 0 && frame%framesPerPoint == 0 {
		legacy.AdjustUnitHP_4EE460(unit, amount)
	}
}
