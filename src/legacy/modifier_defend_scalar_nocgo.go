//go:build !cgo

package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

var modifierDefendScalarIdentity [5]byte
var modifierDefendScalarIDs = [5]unsafe.Pointer{
	unsafe.Pointer(&modifierDefendScalarIdentity[0]),
	unsafe.Pointer(&modifierDefendScalarIdentity[1]),
	unsafe.Pointer(&modifierDefendScalarIdentity[2]),
	unsafe.Pointer(&modifierDefendScalarIdentity[3]),
	unsafe.Pointer(&modifierDefendScalarIdentity[4]),
}

func init() {
	names := [...]string{"ArmorMultiplierEffect", "DurabilityMultiplierEffect", "ResilienceEffect", "BreakingEffect", "PunctureProneEffect"}
	for i, name := range names {
		server.RegisterModifDefendEffect(name, modifierDefendScalarIDs[i], server.ModEffectParseFloat)
	}
}

func worldPlayerForeignDefend415C00(unsafe.Pointer, *server.ModifierEff, *server.Object, *float32) {
	panic("foreign armor modifier requires cgo")
}
