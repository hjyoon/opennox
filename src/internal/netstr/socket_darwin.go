//go:build darwin

package netstr

import (
	"syscall"
	"unsafe"
)

const (
	fionRead           = 0x4004667f // Darwin FIONREAD, _IOR('f', 127, int).
	socketAddressInUse = syscall.EADDRINUSE
)

func netCanRead(fd uintptr) (uint32, error) {
	var n uint32
	_, _, err := syscall.Syscall(syscall.SYS_IOCTL, fd, fionRead, uintptr(unsafe.Pointer(&n)))
	if err != 0 {
		return n, err
	}
	return n, nil
}
