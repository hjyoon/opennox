package legacy

import (
	"io"
	"net/netip"

	"golang.org/x/sys/windows"
)

type systemWOLNetUtilSocket windows.Handle

func openWOLNetUtilSocket() (wolNetUtilSocket, error) {
	// WOLAPI creates the socket with Winsock socket(), which enables the
	// overlapped attribute even for calls that use a nil OVERLAPPED.
	const flags = windows.WSA_FLAG_OVERLAPPED | windows.WSA_FLAG_NO_HANDLE_INHERIT
	fd, err := windows.WSASocket(windows.AF_INET, windows.SOCK_STREAM, windows.IPPROTO_TCP, nil, 0, flags)
	if err != nil {
		return nil, err
	}
	const fionbio = 0x8004667e // Winsock FIONBIO, _IOW('f', 126, u_long).
	nonblocking := [4]byte{1}
	var written uint32
	if err := windows.WSAIoctl(fd, fionbio, &nonblocking[0], uint32(len(nonblocking)), nil, 0, &written, nil, 0); err != nil {
		_ = windows.Closesocket(fd)
		return nil, err
	}
	return systemWOLNetUtilSocket(fd), nil
}

func (s systemWOLNetUtilSocket) connect(address netip.AddrPort) (bool, error) {
	err := windows.Connect(windows.Handle(s), &windows.SockaddrInet4{Port: int(address.Port()), Addr: address.Addr().As4()})
	switch err {
	case nil, windows.WSAEISCONN:
		return true, nil
	case windows.WSAEWOULDBLOCK, windows.WSAEINPROGRESS, windows.WSAEALREADY:
		return false, nil
	default:
		return false, err
	}
}

func (s systemWOLNetUtilSocket) ready() bool {
	_, err := windows.Getpeername(windows.Handle(s))
	return err == nil
}

func (s systemWOLNetUtilSocket) write(packet []byte) (int, error) {
	// Winsock providers can queue the remainder of a short send. Send
	// bounded chunks so backpressure remains visible to the NetUtil pump.
	const maxChunk = 4 * 1024
	packet = packet[:min(len(packet), maxChunk)]
	buf := windows.WSABuf{Len: uint32(len(packet)), Buf: &packet[0]}
	var sent uint32
	err := windows.WSASend(windows.Handle(s), &buf, 1, &sent, 0, nil, nil)
	if err == windows.WSAEWOULDBLOCK {
		return int(sent), nil
	}
	return int(sent), err
}

func (s systemWOLNetUtilSocket) read(buffer []byte) (int, error) {
	buf := windows.WSABuf{Len: uint32(len(buffer)), Buf: &buffer[0]}
	var received, flags uint32
	err := windows.WSARecv(windows.Handle(s), &buf, 1, &received, &flags, nil, nil)
	if err == windows.WSAEWOULDBLOCK {
		return 0, nil
	}
	if received == 0 && err == nil {
		return 0, io.EOF
	}
	return int(received), err
}

func (s systemWOLNetUtilSocket) close() {
	_ = windows.Closesocket(windows.Handle(s))
}
