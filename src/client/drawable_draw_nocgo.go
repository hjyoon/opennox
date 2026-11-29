//go:build !cgo

package client

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func callForeignDrawableDraw(unsafe.Pointer, *noxrender.Viewport, *Drawable) int {
	panic("unregistered native drawable draw callback")
}
