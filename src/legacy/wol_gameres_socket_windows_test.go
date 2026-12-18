package legacy

import (
	"net"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestWOLStatsWindowsSendYieldsOnBackpressure(t *testing.T) {
	t.Cleanup(CancelWOLGameresUpload)
	relay, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer relay.Close()
	if err := relay.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}

	packet := make([]byte, 2<<20)
	if !startWOLGameresUpload_40DEA0(relay.Addr().String(), packet) {
		t.Fatal("could not start the Gameres request")
	}
	socket, ok := wolGameresUpload.socket.(systemWOLNetUtilSocket)
	if !ok {
		t.Fatal("Gameres did not open a Winsock socket")
	}
	if err := windows.SetsockoptInt(windows.Handle(socket), windows.SOL_SOCKET, windows.SO_SNDBUF, 4096); err != nil {
		t.Fatal(err)
	}
	peer, err := relay.AcceptTCP()
	if err != nil {
		t.Fatal(err)
	}
	defer peer.Close()
	if err := peer.SetReadBuffer(1024); err != nil {
		t.Fatal(err)
	}
	if err := peer.SetLinger(0); err != nil {
		t.Fatal(err)
	}

	// Close the unread peer if the update blocks, so the test can report
	// the failure without leaving a pending Winsock call.
	expired := make(chan struct{})
	timer := time.AfterFunc(2*time.Second, func() {
		_ = peer.Close()
		close(expired)
	})
	PumpWOLNetUtil_40DF90()
	if !timer.Stop() {
		<-expired
		t.Fatal("a Gameres write blocked the NetUtil pump")
	}
	if req := wolGameresUpload; req == nil || len(req.packet) >= len(packet) {
		t.Fatal("expected the NetUtil pump to send a prefix and keep the unwritten bytes")
	}
}
