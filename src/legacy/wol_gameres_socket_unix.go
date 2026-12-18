//go:build darwin || linux

package legacy

import (
	"net/netip"
	"syscall"

	"golang.org/x/sys/unix"
)

type systemGameresSocket int

func openWOLGameresSocket() (wolGameresSocket, error) {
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
	return systemGameresSocket(fd), nil
}

func (s systemGameresSocket) connect(address netip.AddrPort) (bool, error) {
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

func (s systemGameresSocket) ready() bool {
	_, err := unix.Getpeername(int(s))
	return err == nil
}

func (s systemGameresSocket) write(packet []byte) (int, error) {
	n, err := unix.SendmsgN(int(s), packet, nil, nil, unix.MSG_NOSIGNAL)
	switch err {
	case unix.EAGAIN, unix.EINTR:
		return 0, nil
	default:
		return n, err
	}
}

func (s systemGameresSocket) close() {
	_ = unix.Close(int(s))
}
