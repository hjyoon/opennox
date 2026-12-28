package netstr

import (
	"bytes"
	"encoding/binary"
	"errors"
	"net"
	"net/netip"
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
	peer.handshakeState = clientAcceptComplete
	peer.xorKey = 0x5b
	peer.seqRecv = 37
	*peer.data2hdr() = [2]byte{0, 19}

	queue := func(sender *net.UDPConn, data []byte) {
		t.Helper()
		wire := slices.Clone(data)
		applyGameStreamByteMask_56FDD0(peer.xorKey, wire)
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
	if len(events) != 0 || g.peerRoundTrips[1].clientPingSentMS != 0 || peer.data2hdr()[1] != 19 {
		t.Fatalf("packet dispatch ran during the wait: callbacks=%v timing=%d ack=%d",
			events, g.peerRoundTrips[1].clientPingSentMS, peer.data2hdr()[1])
	}

	var wire [7]byte
	n, from, err := remote.ReadFromUDPAddrPort(wire[:])
	applyGameStreamByteMask_56FDD0(peer.xorKey, wire[:])
	want := ping
	want[0], want[1], want[2] = 0, 19, byte(netmsg.MSG_CLIENT_PONG)
	if err != nil || n != len(want) || from != local.LocalAddr().(*net.UDPAddr).AddrPort() || wire != want {
		t.Fatalf("early pong = %x from %v, n=%d err=%v; want %x", wire, from, n, err, want)
	}

	listener.RecvLoop(false)
	if !slices.Equal(events, []netmsg.Op{netmsg.MSG_KEEP_ALIVE, code37}) ||
		peer.data2hdr()[1] != 20 || g.peerRoundTrips[1].clientPingSentMS != token {
		t.Fatalf("frame dispatch callbacks=%v timing=%d ack=%d", events, g.peerRoundTrips[1].clientPingSentMS, peer.data2hdr()[1])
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
	c.SendClientPing_552E70()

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

func TestGameFrameTimingTracksOnlyServerSnapshots(t *testing.T) {
	local, remote, other := connectedPingSocket(t), connectedPingSocket(t), connectedPingSocket(t)
	g := NewStreams(nil)
	var received [][]byte
	c := g.newStreamAt(0, 1, &Options{OnReceive: func(_ netlib.StreamID, data []byte) int {
		received = append(received, slices.Clone(data))
		return len(data)
	}})
	c.pc = local
	c.addr = remote.LocalAddr().(*net.UDPAddr).AddrPort()
	c.xorKey = 0x5b
	c.seqRecv = 37
	t.Cleanup(func() { _ = c.Close() })

	short := []byte{0, 37, byte(netmsg.MSG_TIMESTAMP), 1, 0}
	full := []byte{0, 37, byte(netmsg.MSG_FULL_TIMESTAMP), 2, 0, 1, 0}
	withUpdate := func(header []byte) []byte {
		return append(slices.Clone(header), byte(netmsg.MSG_UPDATE_STREAM), 1, 2, 0, 3, 0, 0, 0, 0, 0)
	}
	arrival := time.Now()
	queue := func(sender *net.UDPConn, data []byte) time.Time {
		t.Helper()
		wire := slices.Clone(data)
		applyGameStreamByteMask_56FDD0(c.xorKey, wire)
		if _, err := sender.WriteToUDP(wire, local.LocalAddr().(*net.UDPAddr)); err != nil {
			t.Fatal(err)
		}
		packet := receiveDuringFrameWait(t, c)
		arrival = arrival.Add(33 * time.Millisecond)
		packet.arrived = arrival
		c.DeferDatagram(packet, true)
		return arrival
	}
	queue(remote, short)
	queue(remote, append(slices.Clone(full), byte(netmsg.MSG_UPDATE_STREAM)))
	queue(other, withUpdate(short))
	if !c.udp.lastFrame.IsZero() {
		t.Fatal("timestamp-only, truncated or foreign traffic marked a game frame")
	}
	shortFrame, fullFrame := withUpdate(short), withUpdate(full)
	if want := queue(remote, shortFrame); c.udp.lastFrame != want {
		t.Fatal("short timestamp snapshot was not observed")
	}
	want := queue(remote, fullFrame)
	expected, period, variation := c.GameFrameEstimate(want)
	if c.udp.lastFrame != want || expected.Sub(want) < 32*time.Millisecond || expected.Sub(want) > 34*time.Millisecond || len(received) != 0 {
		t.Fatal("queued snapshots did not update cadence or were dispatched too soon")
	}
	for i := 0; i < 5; i++ {
		c.recvLoop(RecvJustOne)
	}
	if got, step, err := c.GameFrameEstimate(want); got != expected || step != period || err != variation || len(received) != 4 ||
		!bytes.Equal(received[2], shortFrame[2:]) || !bytes.Equal(received[3], fullFrame[2:]) {
		t.Fatalf("normal dispatch did not drain queued snapshots in order: %x", received)
	}
}

func TestWaitForGameFrameDefersPacketsUntilReceive(t *testing.T) {
	g := NewStreams(nil)
	g.Xor = false
	g.Debug = false
	var received [][]byte
	c := g.newStreamAt(0, 1, &Options{OnReceive: func(_ netlib.StreamID, data []byte) int {
		received = append(received, slices.Clone(data))
		return len(data)
	}})
	c.pc = connectedPingSocket(t)
	c.addr = netip.MustParseAddrPort("127.0.0.1:18590")
	c.seqRecv = 37
	now := time.Now()
	r := &udpReceiver{
		ready: make(chan udpDatagram, 3),
	}
	r.observeGameFrame(now.Add(-2*gameFrameInterval), 65535)
	r.observeGameFrame(now.Add(-gameFrameInterval), 0)
	c.udp = r

	timestamp := []byte{0, 37, byte(netmsg.MSG_TIMESTAMP), 1, 0}
	snapshot := append(slices.Clone(timestamp), byte(netmsg.MSG_UPDATE_STREAM), 1, 2, 0, 3, 0, 0, 0, 0, 0)
	previous := slices.Clone(snapshot)
	previous[3] = 0
	c.DeferDatagram(udpDatagram{data: previous, from: c.addr, arrived: r.lastFrame}, true)
	r.ready <- udpDatagram{data: timestamp, from: c.addr, arrived: now}
	r.ready <- udpDatagram{data: snapshot, from: c.addr, arrived: now}
	r.ready <- udpDatagram{data: timestamp, from: c.addr, arrived: now}

	c.WaitForGameFrame(now)
	if r.count != 1 {
		t.Fatal("an expired draw budget should leave packets for the receive pass")
	}
	c.WaitForGameFrame(now.Add(time.Second))
	if r.count != 3 || !r.lastFrame.Equal(now) || len(received) != 0 {
		t.Fatalf("snapshot wait deferred %d packets and dispatched %d", r.count, len(received))
	}
	c.WaitForGameFrame(now.Add(time.Second))
	if r.count != 3 || len(r.ready) != 1 {
		t.Fatal("an already queued recent snapshot should skip polling")
	}
	c.RecvLoop(false)
	want := [][]byte{previous[2:], timestamp[2:], snapshot[2:], timestamp[2:]}
	if r.count != 0 || !slices.EqualFunc(received, want, bytes.Equal) {
		t.Fatalf("receive pass did not dispatch packets in arrival order: %x", received)
	}
}

func TestServerSnapshotCadenceHandlesBurstsAndDetectsSlowHosts(t *testing.T) {
	var r udpReceiver
	c := &Conn{udp: &r}
	now := time.Now()
	r.observeGameFrame(now, 65535)
	if r.regularFrames {
		t.Fatal("one snapshot is insufficient to infer a cadence")
	}
	now = now.Add(33 * time.Millisecond)
	r.observeGameFrame(now, 0)
	if !r.regularFrames {
		t.Fatal("normal 30 Hz snapshots did not enable frame alignment")
	}
	r.observeGameFrame(now.Add(time.Millisecond), 0)
	r.observeGameFrame(now.Add(2*time.Millisecond), 65535)
	if r.lastFrame != now || !r.regularFrames {
		t.Fatal("duplicate or out-of-order packets changed the cadence")
	}
	now = now.Add(54 * time.Millisecond)
	r.observeGameFrame(now, 1)
	now = now.Add(13 * time.Millisecond)
	r.observeGameFrame(now, 2)
	if r.lastFrame != now || !r.regularFrames || r.frameVariation == 0 {
		t.Fatal("a late snapshot and its short successor should update jitter without losing cadence")
	}
	if expected, _, _ := c.GameFrameEstimate(now.Add(2 * gameFrameInterval)); !expected.IsZero() {
		t.Fatal("an expired estimate should leave presentation to the client clock")
	}
	r.observeGameFrame(now.Add(67*time.Millisecond), 3)
	r.observeGameFrame(now.Add(134*time.Millisecond), 4)
	if r.regularFrames {
		t.Fatal("a slower server must keep ordinary client pacing")
	}
}

func TestGameFrameEstimateFollowsCadenceWithoutFollowingPacketJitter(t *testing.T) {
	var r udpReceiver
	c := &Conn{udp: &r}
	now := time.Now()
	const period = 33600 * time.Microsecond
	for i := range 128 {
		r.observeGameFrame(now, uint16(i))
		now = now.Add(period)
	}
	expected, step, steady := c.GameFrameEstimate(now)
	if diff := expected.Sub(now); diff.Abs() > 100*time.Microsecond {
		t.Fatalf("estimate differs from the host cadence by %s", diff)
	}
	if diff := (step - period).Abs(); diff > 100*time.Microsecond {
		t.Fatalf("estimated period %s differs from the host period %s", step, period)
	}

	late := now.Add(6 * time.Millisecond)
	r.observeGameFrame(late, 128)
	after, _, variable := c.GameFrameEstimate(late)
	if shift := after.Sub(expected.Add(period)); shift.Abs() > time.Millisecond || variable <= steady {
		t.Fatalf("one late packet moved the estimate by %s, variation %s (steady %s)", shift, variable, steady)
	}
	for i := range 128 {
		now = now.Add(period)
		r.observeGameFrame(now, uint16(129+i))
	}
	after, _, recovered := c.GameFrameEstimate(now)
	if diff := after.Sub(now.Add(period)); diff.Abs() > 100*time.Microsecond || recovered > 25*time.Microsecond {
		t.Fatalf("stable packets did not recover the cadence, error %s and variation %s", diff, recovered)
	}
}
