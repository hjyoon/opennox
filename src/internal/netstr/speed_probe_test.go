package netstr

import (
	"encoding/binary"
	"net"
	"slices"
	"testing"
	"time"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/server/netlib"
)

func TestSpeedProbeHandling553210(t *testing.T) {
	var speeds []int32
	g := NewStreams(nil)
	conn := g.newStreamAt(1, 1, &Options{OnReceive: func(_ netlib.StreamID, data []byte) int {
		if len(data) == 5 && netmsg.Op(data[0]) == netmsg.MSG_SPEED {
			speeds = append(speeds, int32(binary.LittleEndian.Uint32(data[1:])))
		}
		return 0
	}})
	*conn.data2hdr() = [2]byte{1, 37}
	conn.xorKey = 77
	var out [16]byte
	probe := []byte{1, 37, 5, 0x78, 0x56, 0x34, 0x12}
	ack := []byte{1, 0, 7, 0x78, 0x56, 0x34, 0x12}
	for n := 3; n < len(probe); n++ {
		if got := conn.processLegacyStreamDatagram_553210(probe[:n], out[:], udpDatagram{}); got != 0 {
			t.Fatalf("short probe of %d bytes got a reply", n)
		}
	}
	g.networkClock = time.Second
	conn.processLegacyStreamDatagram_553210(ack, out[:], udpDatagram{})
	if len(speeds) != 0 {
		t.Errorf("unsolicited speed response produced %v", speeds)
	}
	n := conn.processLegacyStreamDatagram_553210(probe, out[:], udpDatagram{})
	if !slices.Equal(out[:n], ack) {
		t.Errorf("speed reply = %x, want %x", out[:n], ack)
	}
	// The original checks the local sequence, not the echoed sequence.
	// It also leaves the measurement active for subsequent replies.
	conn.speedProbeSequence = 1
	for _, tc := range []struct {
		start, now, rtt uint32
		want            int32
	}{
		{1000, 1030, 10, 12800}, {1000, 1011, 10, 256000},
		{1000, 1010, 10, -1}, {1000, 1009, 10, -1},
		{0xfffffffc, 12, 6, 25600},
	} {
		speeds = nil
		conn.speedProbeSentMS = tc.start
		conn.lastRoundTrip = time.Duration(tc.rtt) * time.Millisecond
		g.networkClock = time.Duration(tc.now) * time.Millisecond
		conn.processLegacyStreamDatagram_553210(ack, out[:], udpDatagram{})
		if !slices.Equal(speeds, []int32{tc.want}) {
			t.Errorf("speed for %+v = %v", tc, speeds)
		}
	}
}

func TestSendLegacySpeedProbe552F20(t *testing.T) {
	local, remote := connectedPingSocket(t), connectedPingSocket(t)
	g := NewStreams(nil)
	g.networkClock = time.Second
	listener := g.newStreamAt(0, -1, &Options{})
	peer := g.newStreamAt(1, 1, &Options{})
	peer.listener, peer.pc = listener, local
	peer.addr = remote.LocalAddr().(*net.UDPAddr).AddrPort()
	*peer.data2hdr() = [2]byte{1, 37}
	peer.speedProbeSequence = 0x12345677
	other := g.newStreamAt(2, 2, &Options{})
	for i, sender := range []*Conn{peer, listener} {
		if sender.SendLegacySpeedProbe_552F20() != 0 {
			t.Fatal("registered sender failed")
		}
		var wire [512]byte
		n, _, err := remote.ReadFromUDP(wire[:])
		if err != nil {
			t.Fatal(err)
		}
		var expected [258]byte
		copy(expected[:], []byte{1, 37, 5, byte(0x78 + i), 0x56, 0x34, 0x12})
		if !slices.Equal(wire[:n], expected[:]) {
			t.Fatalf("probe %d had length %d or incorrect bytes", i, n)
		}
		if peer.speedProbeSentMS != 1000 || other.speedProbeSequence != 0 || listener.speedProbeSequence != 0 {
			t.Fatal("incorrect target or start time")
		}
	}
	g.streams[peer.ind] = nil
	if peer.SendLegacySpeedProbe_552F20() != -3 {
		t.Fatal("unregistered stream accepted a speed probe")
	}
}
