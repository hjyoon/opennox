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

func connectedPingSocket(t *testing.T) *net.UDPConn {
	t.Helper()
	pc, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pc.Close() })
	if err := pc.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	return pc
}

func connectedPingClient(pc, remote *net.UDPConn, samples *[]uint32) *Conn {
	g := NewStreams(nil)
	g.Xor = false
	// The client stores its server at index zero, and sends with the
	// nonzero stream ID allocated to it by the server.
	c := g.newStreamAt(0, 1, &Options{OnReceive: func(_ netlib.StreamID, data []byte) int {
		if len(data) == 5 && netmsg.Op(data[0]) == netmsg.MSG_PING {
			*samples = append(*samples, binary.LittleEndian.Uint32(data[1:]))
		}
		return 0
	}})
	c.pc = pc
	c.addr = remote.LocalAddr().(*net.UDPAddr).AddrPort()
	*c.data2hdr() = [2]byte{1, 37}
	c.seqRecv = 18
	return c
}

func TestConnectedPingExchange(t *testing.T) {
	local, remote := connectedPingSocket(t), connectedPingSocket(t)
	var samples []uint32
	c := connectedPingClient(local, remote, &samples)
	host := NewStreams(nil)
	host.Xor = false
	listener := host.newStreamAt(0, -1, &Options{})
	listener.pc = remote
	peer := host.newStreamAt(1, 1, &Options{})
	peer.pc = remote
	peer.addr = local.LocalAddr().(*net.UDPAddr).AddrPort()
	*peer.data2hdr() = [2]byte{0, 19}
	peer.seqRecv = 37

	now := 5 * time.Second
	c.g.Now = func() time.Duration { return now }
	c.g.networkClock = now
	c.SendClientPing_552E70()
	listener.recvLoop(RecvJustOne)
	now += 27 * time.Millisecond
	c.g.networkClock = now
	c.recvLoop(RecvJustOne)

	if !slices.Equal(samples, []uint32{27}) {
		t.Fatalf("client samples from connected Go host = %v, want [27]", samples)
	}
	if c.seqRecv != 19 {
		t.Fatalf("pong acknowledgement = %d, want 19", c.seqRecv)
	}
	listener.recvLoop(RecvJustOne)
	if got := host.peerRoundTrips[peer.ind].samplesMS[0]; got != 27 {
		t.Fatalf("server latency protocol sample = %d, want 27", got)
	}
}

func TestConnectedPingUsesPacketTimes(t *testing.T) {
	local, remote := connectedPingSocket(t), connectedPingSocket(t)
	var samples []uint32
	c := connectedPingClient(local, remote, &samples)
	now := 1060*time.Millisecond + 750*time.Microsecond
	c.g.Now = func() time.Duration { return now }
	c.g.networkClock = time.Second // Last frame ran well before this probe was sent.
	c.SendClientPing_552E70()
	var wire [7]byte
	n, from, err := remote.ReadFromUDP(wire[:])
	if err != nil || n != len(wire) || wire[0] != 1 || wire[2] != byte(netmsg.MSG_CLIENT_PING) {
		t.Fatalf("wire ping = %x (%d bytes), err=%v", wire, n, err)
	}

	// A stock responder copies the four-byte send token into its reply.
	token := binary.LittleEndian.Uint32(wire[3:])
	wire[0], wire[1], wire[2] = 0, 19, byte(netmsg.MSG_CLIENT_PONG)
	sendPong := func() {
		t.Helper()
		if _, err := remote.WriteToUDP(wire[:], from); err != nil {
			t.Fatal(err)
		}
		c.recvLoop(RecvJustOne)
	}
	now += 15*time.Millisecond + 600*time.Microsecond
	c.g.networkClock = 1068 * time.Millisecond // Another cached frame time before the read.
	sendPong()
	if !slices.Equal(samples, []uint32{15}) {
		t.Fatalf("client samples = %v, want [15] from a 15.6 ms round trip", samples)
	}
	if token != 1060 {
		t.Fatalf("ping token = %d, want 1060 from the send timestamp", token)
	}
	n, _, err = remote.ReadFromUDP(wire[:])
	if err != nil || n != len(wire) || wire[2] != byte(code9) || binary.LittleEndian.Uint32(wire[3:]) != 1076 {
		t.Fatalf("latency measurement acknowledgement = %x (%d bytes), err=%v", wire, n, err)
	}

	wire[0], wire[1], wire[2] = 0, 19, byte(netmsg.MSG_CLIENT_PONG)
	binary.LittleEndian.PutUint32(wire[3:], token)
	now += 33 * time.Millisecond
	sendPong()
	if !slices.Equal(samples, []uint32{15}) {
		t.Fatalf("duplicate pong replaced the sample: %v", samples)
	}
}
