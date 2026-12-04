//go:build !cgo

package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
)

var screenParticleDrawToken_489700 byte
var screenParticleDrawIdentity_489700 = unsafe.Pointer(&screenParticleDrawToken_489700)

func callForeignScreenParticle(_ unsafe.Pointer, _ *noxrender.Viewport, _ *ScreenParticle) {
	panic("unregistered screen particle draw callback")
}
