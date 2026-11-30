//go:build !cgo

package opennox

import (
	"fmt"
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

func callForeignDuration(phase string, callback unsafe.Pointer, _ *server.DurSpell) int32 {
	panic(fmt.Sprintf("unregistered spell duration %s callback %p", phase, callback))
}

func callForeignDurationDestroy(callback unsafe.Pointer, record *server.DurSpell) {
	callForeignDuration("destroy", callback, record)
}
