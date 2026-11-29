//go:build !cgo

package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func init() {
	server.RegisterModifDefendEffect("InversionEffect", modifierPredicatesCallback4E03D0(0), server.ModEffectParseInt)
	server.RegisterModifDefendEffect("GripEffect", modifierPredicatesCallback4E03D0(1), server.ModEffectParseInt)
}

// ModifierDefendActualCallbacks4E03D0 reports availability of the C diagnostic transport.
func ModifierDefendActualCallbacks4E03D0() ([2]unsafe.Pointer, bool) {
	return [2]unsafe.Pointer{}, false
}

// ModifierDefendActualDefaultC4E03D0 reports availability of a real C diagnostic call.
func ModifierDefendActualDefaultC4E03D0(int, *server.Object, *server.Object, *server.Object, *server.ModifierEff, *int32) (int32, bool) {
	return 0, false
}
