//go:build !cgo

package legacy

import "unsafe"

func callForeignAudio(callback, object unsafe.Pointer) int32 {
	panic("foreign audio callback requires cgo")
}

func callForeignAudioVoid(callback, object unsafe.Pointer) {
	panic("foreign audio callback requires cgo")
}
