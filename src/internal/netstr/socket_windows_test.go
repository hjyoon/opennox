package netstr

import (
	"net"
	"testing"
	"time"
)

func TestWindowsSocketReadiness(t *testing.T) {
	receiver, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer receiver.Close()
	sender, err := net.DialUDP("udp4", nil, receiver.LocalAddr().(*net.UDPAddr))
	if err != nil {
		t.Fatal(err)
	}
	defer sender.Close()

	if n, err := netCanRead(^uintptr(0)); n != 0 || err == nil {
		t.Fatalf("invalid Winsock handle: count=%d err=%v", n, err)
	}
	if n, err := canReadConn(false, Log, receiver); n != 0 || err != nil {
		t.Fatalf("empty receive queue: count=%d err=%v", n, err)
	}
	const payload = "readable"
	if _, err := sender.Write([]byte(payload)); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		n, err := canReadConn(false, Log, receiver)
		if n == len(payload) && err == nil {
			break
		}
		if err != nil || time.Now().After(deadline) {
			t.Fatalf("queued datagram: count=%d err=%v, want %d bytes", n, err, len(payload))
		}
		time.Sleep(time.Millisecond)
	}
	if err := receiver.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, len(payload))
	if n, _, err := receiver.ReadFromUDP(buf); n != len(payload) || string(buf) != payload || err != nil {
		t.Fatalf("receive datagram: count=%d payload=%q err=%v", n, buf, err)
	}
	if n, err := canReadConn(false, Log, receiver); n != 0 || err != nil {
		t.Fatalf("drained receive queue: count=%d err=%v", n, err)
	}
}
