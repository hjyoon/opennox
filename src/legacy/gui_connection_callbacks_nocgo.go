//go:build !cgo

package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
)

var connectionAnimationTokens [3]byte

func init() {
	gui.RegisterAnimationProcC(GetNoxGameShowConnection4AA270(), func() int32 {
		return callConnectionAnimation(NoxGameShowConnection4AA270)
	})
	gui.RegisterAnimationProcC(GetConnectionOutStart4AA450(), func() int32 {
		return callConnectionAnimation(ConnectionOutStart4AA450)
	})
	gui.RegisterAnimationProcC(GetConnectionOutDone4AA490(), func() int32 {
		return callConnectionAnimation(ConnectionOutDone4AA490)
	})
}

func GetNoxGameShowConnection4AA270() unsafe.Pointer {
	return unsafe.Pointer(&connectionAnimationTokens[0])
}

func GetConnectionOutStart4AA450() unsafe.Pointer {
	return unsafe.Pointer(&connectionAnimationTokens[1])
}

func GetConnectionOutDone4AA490() unsafe.Pointer {
	return unsafe.Pointer(&connectionAnimationTokens[2])
}
