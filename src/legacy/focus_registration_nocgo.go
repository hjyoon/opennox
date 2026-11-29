//go:build !cgo

package legacy

import "unsafe"

var startupPauseFocusIdentity [2]byte

func startupPauseCallback4134D0(kind uint32) unsafe.Pointer {
	if kind == 1 {
		return unsafe.Pointer(&startupPauseFocusIdentity[0])
	}
	return unsafe.Pointer(&startupPauseFocusIdentity[1])
}

func wrapForeignFocusCallback(unsafe.Pointer) func(int32) {
	panic("foreign focus callback requires cgo")
}

func focusRegistrationAbort() { panic("could not allocate focus callback") }
