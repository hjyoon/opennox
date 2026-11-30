//go:build !cgo

package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
)

var screenParticleDrawToken byte
var screenParticleDrawIdentity = unsafe.Pointer(&screenParticleDrawToken)

func callForeignScreenParticle(_ unsafe.Pointer, _ *noxrender.Viewport, _ *Nox_screenParticle) {
	panic("unregistered screen particle draw callback")
}
