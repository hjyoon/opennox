//go:build !cgo

package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

var obeliskReplenishmentToken byte
var obeliskReplenishmentEffectID = unsafe.Pointer(&obeliskReplenishmentToken)

// The native-width Go update path uses Object.CallCollide.
var callRawMagicMissileCollision53BDA0 func(*server.Object) int32

func init() {
	server.RegisterNativeModifDamageEffect("ReplenishmentEffect", obeliskReplenishmentEffectID, server.ModEffectParseInt,
		func(*server.ModifierEff, unsafe.Pointer) {})
}
