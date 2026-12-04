package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func modifierDefendCoefficient(effect *server.ModifierEff) float32 {
	if effect == nil {
		return 0
	}
	return effect.Defend.FloatArg
}

func applyModifierDefendScalar(callback unsafe.Pointer, effect *server.ModifierEff, value *float32) bool {
	switch callback {
	case modifierDefendScalarIDs[0]:
		*value = server.ModifierArmorMultiplier4E0370(*value, modifierDefendCoefficient(effect))
	case modifierDefendScalarIDs[1]:
		*value = server.ModifierDurabilityMultiplier4E0380(*value, modifierDefendCoefficient(effect))
	case modifierDefendScalarIDs[2], modifierDefendScalarIDs[3], modifierDefendScalarIDs[4]:
		// Reserved defend effects leave the scalar alone.
	default:
		return false
	}
	return true
}

func isModifierDefendScalar(callback unsafe.Pointer) bool {
	for _, known := range modifierDefendScalarIDs {
		if callback == known {
			return true
		}
	}
	return false
}
