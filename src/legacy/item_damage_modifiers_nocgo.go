//go:build !cgo

package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

var itemPreDamageMarkers [5]byte

var itemPreDamageIDs = [...]unsafe.Pointer{
	unsafe.Pointer(&itemPreDamageMarkers[0]),
	unsafe.Pointer(&itemPreDamageMarkers[1]),
	unsafe.Pointer(&itemPreDamageMarkers[2]),
	unsafe.Pointer(&itemPreDamageMarkers[3]),
	unsafe.Pointer(&itemPreDamageMarkers[4]),
}

func supportsLegacyDamageCallbacks() bool { return false }

func callForeignLateDefend4E1320(unsafe.Pointer, *server.ModifierEff, *server.Object, *server.Object, *server.Object, *server.Object, *[2]int32) {
	panic("foreign equipment defense effect requires cgo")
}
