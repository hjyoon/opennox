package netstr

import (
	"bytes"
	"encoding/binary"
	"errors"
	"net"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/server/netlib"
)

func receiveDuringFrameWait(t *testing.T, ns *Conn) udpDatagram {
	t.Helper()
	select {
	case packet, ok := <-ns.DatagramsWhileWaiting():
		if !ok || packet.arrived.IsZero() {
			t.Fatalf("UDP reader returned %v, open=%t", packet, ok)
		}
		return packet
	case <-time.After(2 * time.Second):
		t.Fatal("UDP did not wake the frame wait")
		return udpDatagram{}
	}
}

func TestUDPFrameWaitRepliesBeforeDispatch(t *testing.T) {
	local, remote, other := connectedPingSocket(t), connectedPingSocket(t), connectedPingSocket(t)
	var events []netmsg.Op
	g := NewStreams(nil)
	listener := g.newStreamAt(0, -1, &Options{OnReceive: func(_ netlib.StreamID, data []byte) int {
		events = append(events, netmsg.Op(data[0]))
		return 1
	}})
	listener.pc = local
	t.Cleanup(func() { _ = listener.Close() })
	peer := g.newStreamAt(1, 1, &Options{})
	peer.pc = local
	peer.addr = remote.LocalAddr().(*net.UDPAddr).AddrPort()
	peer.field38 = 2
	peer.xorKey = 0x5b
	peer.seqRecv = 37
	*peer.data2hdr() = [2]byte{0, 19}

	queue := func(sender *net.UDPConn, data []byte) {
		t.Helper()
		wire := slices.Clone(data)
		netCrypt(peer.xorKey, wire)
		if _, err := sender.WriteToUDP(wire, local.LocalAddr().(*net.UDPAddr)); err != nil {
			t.Fatal(err)
		}
		listener.DeferDatagram(receiveDuringFrameWait(t, listener), true)
	}
	token := uint32(1234)
	ping := [7]byte{1, 37, byte(netmsg.MSG_CLIENT_PING)}
	binary.LittleEndian.PutUint32(ping[3:], token)
	queue(other, ping[:])
	queue(remote, []byte{reliableFlag | 1, 19, byte(netmsg.MSG_KEEP_ALIVE)})
	queue(remote, ping[:])
	if listener.udp.deferred[0].replied || !listener.udp.deferred[2].replied {
		t.Fatal("only the established peer's ping should be answered during the wait")
	}
	if len(events) != 0 || g.timing[1].field4 != 0 || peer.data2hdr()[1] != 19 {
		t.Fatalf("packet dispatch ran during the wait: callbacks=%v timing=%d ack=%d",
			events, g.timing[1].field4, peer.data2hdr()[1])
	}

	var wire [7]byte
	n, from, err := remote.ReadFromUDPAddrPort(wire[:])
	netCrypt(peer.xorKey, wire[:])
	want := ping
	want[0], want[1], want[2] = 0, 19, byte(netmsg.MSG_CLIENT_PONG)
	if err != nil || n != len(want) || from != local.LocalAddr().(*net.UDPAddr).AddrPort() || wire != want {
		t.Fatalf("early pong = %x from %v, n=%d err=%v; want %x", wire, from, n, err, want)
	}

	listener.RecvLoop(false)
	if !slices.Equal(events, []netmsg.Op{netmsg.MSG_KEEP_ALIVE, code37}) ||
		peer.data2hdr()[1] != 20 || g.timing[1].field4 != token {
		t.Fatalf("frame dispatch callbacks=%v timing=%d ack=%d", events, g.timing[1].field4, peer.data2hdr()[1])
	}
	if err := remote.SetReadDeadline(time.Now().Add(20 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	if n, _, err := remote.ReadFromUDPAddrPort(wire[:]); !errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatalf("ping was answered again on the game tick: n=%d err=%v", n, err)
	}

	pending := listener.DatagramsWhileWaiting()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case _, ok := <-pending:
		if ok {
			t.Fatal("closed connection delivered extra traffic")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("socket reader did not exit on close")
	}
}

func TestQueuedPongUsesSocketArrival(t *testing.T) {
	local, remote := connectedPingSocket(t), connectedPingSocket(t)
	var samples []uint32
	c := connectedPingClient(local, remote, &samples)
	t.Cleanup(func() { _ = c.Close() })
	now := time.Second
	c.g.Now = func() time.Duration { return now }
	c.SendCode6()

	var wire [7]byte
	n, from, err := remote.ReadFromUDPAddrPort(wire[:])
	if err != nil || n != len(wire) || wire[2] != byte(netmsg.MSG_CLIENT_PING) {
		t.Fatalf("wire ping = %x n=%d err=%v", wire, n, err)
	}
	wire[0], wire[1], wire[2] = 0, 19, byte(netmsg.MSG_CLIENT_PONG)
	if _, err := remote.WriteToUDPAddrPort(wire[:], from); err != nil {
		t.Fatal(err)
	}

	packet := receiveDuringFrameWait(t, c)
	elapsed := packet.arrived.Sub(c.pingSentAt)
	now += elapsed + 80*time.Millisecond
	c.DeferDatagram(packet, true)
	if len(samples) != 0 {
		t.Fatalf("frame wait dispatched ping callback: %v", samples)
	}
	c.RecvLoop(false)
	if want := uint32(elapsed / time.Millisecond); !slices.Equal(samples, []uint32{want}) {
		t.Fatalf("HUD samples = %v, want [%d] from the actual socket arrival", samples, want)
	}

	n, _, err = remote.ReadFromUDPAddrPort(wire[:])
	received := uint32((c.pingSent + elapsed) / time.Millisecond)
	wantAck := [7]byte{1, 37, byte(code9)}
	binary.LittleEndian.PutUint32(wantAck[3:], received)
	if err != nil || n != len(wantAck) || !bytes.Equal(wire[:], wantAck[:]) {
		t.Fatalf("wire timing acknowledgment = %x n=%d err=%v, want %x", wire, n, err, wantAck)
	}
}

func TestUDPFrameWaitPreservesFIFOWhenBacklogFills(t *testing.T) {
	local, remote := connectedPingSocket(t), connectedPingSocket(t)
	var received []byte
	g := NewStreams(nil)
	g.Xor = false
	c := g.newStreamAt(0, 1, &Options{OnReceive: func(_ netlib.StreamID, data []byte) int {
		received = append(received, data[1])
		return len(data)
	}})
	c.pc = local
	c.addr = remote.LocalAddr().(*net.UDPAddr).AddrPort()
	c.seqRecv = 0
	t.Cleanup(func() { _ = c.Close() })

	const extra = 3
	want := make([]byte, udpQueueCap+extra)
	queue := func(begin, end int) {
		t.Helper()
		for i := begin; i < end; i++ {
			want[i] = byte(i)
			wire := [7]byte{0, 0, byte(netmsg.MSG_MOUSE), want[i]}
			if _, err := remote.WriteToUDP(wire[:], local.LocalAddr().(*net.UDPAddr)); err != nil {
				t.Fatal(err)
			}
			c.DeferDatagram(receiveDuringFrameWait(t, c), true)
		}
	}
	queue(0, udpQueueCap)
	if c.DatagramsWhileWaiting() != nil {
		t.Fatal("a full backlog must stop consuming datagrams until the next frame")
	}
	for i := 0; i < extra; i++ {
		c.recvLoop(RecvJustOne)
	}
	queue(udpQueueCap, len(want))
	c.RecvLoop(false)
	if !bytes.Equal(received, want) {
		t.Fatalf("queued payloads = %x, want %x", received, want)
	}
}
