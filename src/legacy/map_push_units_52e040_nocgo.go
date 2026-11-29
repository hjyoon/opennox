//go:build !cgo

package legacy

import "github.com/opennox/opennox/v1/server"

// Stock Go callers supply no foreign callback. Native Go callbacks are passed
// through server.MapPushUnitsAroundRuntime52E040.
func mapPushForeignBefore52E040(_ uintptr, _ *server.Object, _ float32, _ uintptr) {
	panic("foreign radial force callback requires cgo")
}
