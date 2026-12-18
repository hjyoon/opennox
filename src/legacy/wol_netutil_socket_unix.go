//go:build darwin || linux

package legacy

import (
	"io"
	"net/netip"
	"syscall"

	"golang.org/x/sys/unix"
)

type systemWOLNetUtilSocket int

func openWOLNetUtilSocket() (wolNetUtilSocket, error) {
	syscall.ForkLock.RLock()
	fd, err := unix.Socket(unix.AF_INET, unix.SOCK_STREAM, unix.IPPROTO_TCP)
	if err == nil {
		unix.CloseOnExec(fd)
	}
	syscall.ForkLock.RUnlock()
	if err != nil {
		return nil, err
	}
	if err := unix.SetNonblock(fd, true); err != nil {
		_ = unix.Close(fd)
		return nil, err
	}
	return systemWOLNetUtilSocket(fd), nil
}

func (s systemWOLNetUtilSocket) connect(address netip.AddrPort) (bool, error) {
	err := unix.Connect(int(s), &unix.SockaddrInet4{Port: int(address.Port()), Addr: address.Addr().As4()})
	switch err {
	case nil, unix.EISCONN:
		return true, nil
	case unix.EINPROGRESS, unix.EALREADY, unix.EINTR:
		return false, nil
	default:
		return false, err
	}
}

func (s systemWOLNetUtilSocket) ready() bool {
	_, err := unix.Getpeername(int(s))
	return err == nil
}

func (s systemWOLNetUtilSocket) write(packet []byte) (int, error) {
	n, err := unix.SendmsgN(int(s), packet, nil, nil, unix.MSG_NOSIGNAL)
	switch err {
	case unix.EAGAIN, unix.EINTR:
		return 0, nil
	default:
		return n, err
	}
}

func (s systemWOLNetUtilSocket) read(buffer []byte) (int, error) {
	n, err := unix.Read(int(s), buffer)
	if err == unix.EAGAIN || err == unix.EINTR {
		return 0, nil
	}
	if n == 0 && err == nil {
		return 0, io.EOF
	}
	return n, err
}

func (s systemWOLNetUtilSocket) close() {
	_ = unix.Close(int(s))
}
