package netstr

import (
	"bytes"
	"encoding/binary"
	"errors"
	"net"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/server/netlib"
)

type delayedWriteSocket struct {
	net.PacketConn
	started chan struct{}
	release chan struct{}
	closed  chan struct{}
	once    sync.Once
}

func (pc *delayedWriteSocket) WriteTo(buf []byte, addr net.Addr) (int, error) {
	pc.once.Do(func() {
		close(pc.started)
		select {
		case <-pc.release:
		case <-pc.closed:
		}
	})
	return pc.PacketConn.WriteTo(buf, addr)
}

func (pc *delayedWriteSocket) Close() error {
	close(pc.closed)
	return pc.PacketConn.Close()
}

func startTestUDPSender(t *testing.T, samples *[]uint32) (*Conn, *delayedWriteSocket, *net.UDPConn) {
	t.Helper()
	local, remote := connectedPingSocket(t), connectedPingSocket(t)
	c := connectedPingClient(local, remote, samples)
	pc := &delayedWriteSocket{
		PacketConn: local,
		started:    make(chan struct{}),
		release:    make(chan struct{}),
		closed:     make(chan struct{}),
	}
	c.pc = pc
	t.Cleanup(func() { _ = c.Close() })
	(&Client{c}).StartQueuedWrites()
	return c, pc, remote
}

func waitForTestWrite(t *testing.T, pc *delayedWriteSocket) {
	t.Helper()
	select {
	case <-pc.started:
	case <-time.After(2 * time.Second):
		t.Fatal("sender never called the socket")
	}
}

func TestUDPSendPollFillsLastByte_5529AC(t *testing.T) {
	local, remote := connectedPingSocket(t), connectedPingSocket(t)
	c := connectedPingClient(local, remote, nil)
	c.g.Xor = false
	c.sendBuf = c.sendBuf[:8]
	for _, n := range []int{3, 6} {
		want := bytes.Repeat([]byte{'A'}, n)
		c.sendPoll = func(_ netlib.StreamID, buf []byte) int {
			if len(buf) != 6 {
				t.Fatalf("poll received %d bytes", len(buf))
			}
			return copy(buf, want)
		}
		if err := c.FlushAndPoll(); err != nil {
			t.Fatal(err)
		}
		var packet [16]byte
		size, err := remote.Read(packet[:])
		if err != nil || size != n+2 || !bytes.Equal(packet[2:size], want) || c.sendWrite != 2 {
			t.Fatalf("poll length %d: size %d packet %x, write position %d, error %v", n, size, packet[:size], c.sendWrite, err)
		}
	}
}

func TestQueuedUDPWritesPreserveWireOrderAndOwnership(t *testing.T) {
	c, pc, remote := startTestUDPSender(t, nil)
	c.g.Xor, c.xorKey = true, 0x5b
	send := func(op netmsg.Op) error {
		if _, err := c.SendUnreliable([]byte{byte(op)}, false); err != nil {
			return err
		}
		return c.Flush()
	}
	// The caller must finish queuing later packets while the socket is
	// still blocked writing the first one.
	queued := make(chan error, 1)
	go func() {
		if err := send(netmsg.MSG_KEEP_ALIVE); err != nil {
			queued <- err
			return
		}
		if _, err := c.SendReliable([]byte{byte(netmsg.MSG_CLIENT_READY)}); err != nil {
			queued <- err
			return
		}
		c.data2hdr()[1] = 42
		queued <- send(netmsg.MSG_RECEIVED_MAP)
	}()
	waitForTestWrite(t, pc)
	select {
	case err := <-queued:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		close(pc.release)
		<-queued
		t.Fatal("socket write held up the game loop")
	}
	if got := c.TransferStats(); got != 0 {
		t.Fatalf("counted %d bytes before writing to the socket", got)
	}
	close(pc.release)
	c.SendClientClose()

	for _, want := range [][]byte{
		{1, 37, byte(netmsg.MSG_KEEP_ALIVE)},
		{1 | reliableFlag, 0, byte(netmsg.MSG_CLIENT_READY)},
		{1, 42, byte(netmsg.MSG_RECEIVED_MAP)},
		{1, 42, byte(netmsg.MSG_CLIENT_CLOSE)},
	} {
		var packet [16]byte
		n, _, err := remote.ReadFromUDP(packet[:])
		got := packet[:n]
		applyGameStreamByteMask_56FDD0(0x5b, got)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("UDP packet = %x, err=%v, want %x", got, err, want)
		}
	}
	if got := c.TransferStats(); got != 9 {
		t.Fatalf("transfer bytes = %d, want 9 from three flushed datagrams", got)
	}
}

func TestFullUDPSendQueueKeepsTheUnsentBatch(t *testing.T) {
	c, pc, _ := startTestUDPSender(t, nil)
	for i := 0; i < udpSendQueueCap; i++ {
		if _, err := c.SendUnreliable([]byte{byte(netmsg.MSG_KEEP_ALIVE)}, true); err != nil {
			t.Fatal(err)
		}
	}
	waitForTestWrite(t, pc)
	staged := []byte{byte(netmsg.MSG_RECEIVED_MAP)}
	if _, err := c.SendUnreliable(staged, false); err != nil {
		t.Fatal(err)
	}
	if err := c.Flush(); !errors.Is(err, errUDPSendQueueFull) {
		t.Fatalf("flush error = %v, want a full queue", err)
	}
	if c.sendWrite != 3 || !bytes.Equal(c.sendBuf[2:c.sendWrite], staged) {
		t.Fatalf("flushing a full queue changed the staged batch, sendWrite=%d", c.sendWrite)
	}
	sender := c.udpSend
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-sender.done:
	default:
		t.Fatal("closing the socket left the writer running")
	}
}

type writeDeadlineNotificationSocket struct {
	*delayedWriteSocket
	deadlineSet   chan struct{}
	deadlineClear chan struct{}
}

func (pc *writeDeadlineNotificationSocket) SetWriteDeadline(deadline time.Time) error {
	err := pc.delayedWriteSocket.SetWriteDeadline(deadline)
	if deadline.IsZero() {
		close(pc.deadlineClear)
	} else {
		close(pc.deadlineSet)
	}
	return err
}

func TestFullUDPSendQueuePreservesShutdownAcknowledgement(t *testing.T) {
	c, pc, remote := startTestUDPSender(t, nil)
	deadlineSet := make(chan struct{})
	deadlineClear := make(chan struct{})
	c.pc = &writeDeadlineNotificationSocket{
		delayedWriteSocket: pc,
		deadlineSet:        deadlineSet,
		deadlineClear:      deadlineClear,
	}
	for range udpSendQueueCap {
		if _, err := c.SendUnreliable([]byte{byte(netmsg.MSG_KEEP_ALIVE)}, true); err != nil {
			t.Fatal(err)
		}
	}
	waitForTestWrite(t, pc)
	if _, err := c.SendUnreliable([]byte{byte(netmsg.MSG_RECEIVED_MAP)}, false); err != nil {
		t.Fatal(err)
	}

	sent := make(chan error, 1)
	go func() {
		_, err := c.SendUnreliableBeforeClose([]byte{byte(netmsg.MSG_SERVER_QUIT_ACK)})
		sent <- err
	}()
	select {
	case err := <-sent:
		t.Fatalf("shutdown reply returned before the queued writes drained: %v", err)
	case <-deadlineSet:
		close(pc.release)
	case <-time.After(2 * time.Second):
		close(pc.release)
		<-sent
		t.Fatal("shutdown did not start draining the queue")
	}
	if err := <-sent; err != nil {
		t.Fatal(err)
	}
	select {
	case <-deadlineClear:
	default:
		t.Fatal("shutdown reply left the drain deadline active for the later client close")
	}
	c.SendClientClose()

	read := func(op netmsg.Op) {
		t.Helper()
		var packet [16]byte
		n, _, err := remote.ReadFromUDP(packet[:])
		want := []byte{1, 37, byte(op)}
		if err != nil || !bytes.Equal(packet[:n], want) {
			t.Fatalf("datagram from client = %x (%v), want %x", packet[:n], err, want)
		}
	}
	for range udpSendQueueCap {
		read(netmsg.MSG_KEEP_ALIVE)
	}
	read(netmsg.MSG_SERVER_QUIT_ACK)
	read(netmsg.MSG_RECEIVED_MAP)
	read(netmsg.MSG_CLIENT_CLOSE)
}

func TestQueuedPingMeasuresFromTheSocketWrite(t *testing.T) {
	var samples []uint32
	c, pc, remote := startTestUDPSender(t, &samples)
	c.g.Now = func() time.Duration { return time.Second }
	if _, err := c.SendUnreliable([]byte{byte(netmsg.MSG_KEEP_ALIVE)}, true); err != nil {
		t.Fatal(err)
	}
	waitForTestWrite(t, pc)
	c.SendClientPing_552E70()
	stamp := c.pingQueuedAt
	if stamp == nil || stamp.Load() != nil {
		t.Fatal("ping timestamp was recorded while the probe was queued")
	}
	var token [4]byte
	binary.LittleEndian.PutUint32(token[:], 1000)
	var ack [16]byte
	if n := c.processClientPong_5533C1(c, ack[:], token[:], time.Now()); n != 0 {
		t.Fatal("processed a pong for a probe still in the send queue")
	}
	released := time.Now()
	close(pc.release)
	var packet [16]byte
	if _, _, err := remote.ReadFromUDP(packet[:]); err != nil {
		t.Fatal(err)
	}
	n, _, err := remote.ReadFromUDP(packet[:])
	if err != nil || n != 7 || packet[2] != byte(netmsg.MSG_CLIENT_PING) || !bytes.Equal(packet[3:n], token[:]) {
		t.Fatalf("wire ping = %x, err=%v", packet[:n], err)
	}
	sent := stamp.Load()
	if sent == nil || sent.Before(released) {
		t.Fatalf("socket write timestamp = %v, writer released at %v", sent, released)
	}
	n = c.processClientPong_5533C1(c, ack[:], token[:], sent.Add(11*time.Millisecond))
	if n != 7 || !slices.Equal(samples, []uint32{11}) || binary.LittleEndian.Uint32(ack[3:n]) != 1011 {
		t.Fatalf("ping sample = %v, acknowledgment = %x", samples, ack[:n])
	}
}
