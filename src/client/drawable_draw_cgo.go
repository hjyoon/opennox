//go:build cgo

package client

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/common/ccall"
)

func callForeignDrawableDraw(draw unsafe.Pointer, vp *noxrender.Viewport, dr *Drawable) int {
	return ccall.CallIntPtr2(draw, vp.C(), dr.C())
}
