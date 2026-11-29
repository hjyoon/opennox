//go:build windows

package netstr

import (
	"syscall"
	"unsafe"
)

const fionRead = 0x4004667f // Winsock FIONREAD, _IOR('f', 127, u_long).

func netCanRead(fd uintptr) (uint32, error) {
	var n, written uint32
	err := syscall.WSAIoctl(syscall.Handle(fd), fionRead, nil, 0,
		(*byte)(unsafe.Pointer(&n)), uint32(unsafe.Sizeof(n)), &written, nil, 0)
	return n, err
}
