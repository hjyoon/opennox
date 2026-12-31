//go:build windows

package netstr

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const fionRead = 0x4004667f // Winsock FIONREAD, _IOR('f', 127, u_long).

// GAME.EXE 00554517 and 005548E6 retry the bind on this Winsock error.
const socketAddressInUse = windows.WSAEADDRINUSE

func netCanRead(fd uintptr) (uint32, error) {
	var n, written uint32
	err := syscall.WSAIoctl(syscall.Handle(fd), fionRead, nil, 0,
		(*byte)(unsafe.Pointer(&n)), uint32(unsafe.Sizeof(n)), &written, nil, 0)
	return n, err
}
