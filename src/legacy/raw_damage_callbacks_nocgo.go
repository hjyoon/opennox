//go:build !cgo

package legacy

import "unsafe"

func rawDefaultDamageCallDamageNativeCallback4E0B30(_, _, _, _ unsafe.Pointer, _, _ int32) {
	panic("foreign damage callback requires cgo")
}

func rawDefaultDamageCallSoundNativeCallback4E0B30(_, _, _ unsafe.Pointer) {
	panic("foreign damage sound callback requires cgo")
}
