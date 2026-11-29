//go:build !cgo

package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func legacyItemDurabilityDefend4E1560(unsafe.Pointer, *server.ModifierEff, *server.Object, *server.Object, *server.Object, *server.Object, *float32) {
	panic("foreign item durability callback requires 32-bit cgo")
}

func legacyItemDurabilityDefendSupported4E1560() bool { return false }
