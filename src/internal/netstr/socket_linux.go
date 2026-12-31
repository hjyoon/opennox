//go:build linux

package netstr

import (
	"syscall"
	"unsafe"
)

const socketAddressInUse = syscall.EADDRINUSE

func netCanRead(fd uintptr) (uint32, error) {
	var n uint32
	_, _, err := syscall.Syscall(syscall.SYS_IOCTL, fd, syscall.TIOCINQ, uintptr(unsafe.Pointer(&n)))
	if err != 0 {
		return n, err
	}
	return n, nil
}
