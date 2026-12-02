package netstr

import (
	"encoding/binary"
	"errors"
	"net"
	"net/netip"
	"runtime"
	"time"

	"github.com/opennox/libs/log"
	"github.com/opennox/libs/noxnet/netmsg"
)

const (
	udpReadSize          = 16384
	udpQueueCap          = 128
	gameFrameInterval    = time.Second / 30
	gameFrameJitterDecay = 250 * time.Microsecond
	minGameFrameGap      = 25 * time.Millisecond
	maxGameFrameGap      = 42 * time.Millisecond
)

type udpDatagram struct {
	data    []byte
	from    netip.AddrPort
	arrived time.Time
	replied bool
}

// The reader owns socket reads. Only the game loop touches deferred packets
// and connection state, including acknowledgement and join state.
type udpReceiver struct {
	ready chan udpDatagram
	stop  chan struct{}

	deferred      [udpQueueCap]udpDatagram
	head          int
	count         int
	ended         bool
	lastFrame     time.Time
	regularFrames bool
	frameJitter   time.Duration
}

func (r *udpReceiver) run(pc *net.UDPConn, log *log.Logger) {
	defer close(r.ready)
	var buf [udpReadSize]byte
	for {
		n, from, err := pc.ReadFromUDPAddrPort(buf[:])
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			log.Println(err)
			// UDP can report transient errors, including an ICMP error for
			// a disconnected peer on the shared listener socket.
			select {
			case <-r.stop:
				return
			case <-time.After(time.Millisecond):
			}
			continue
		}
		arrived := time.Now()
		packet := udpDatagram{data: append([]byte(nil), buf[:n]...), from: from, arrived: arrived}
		select {
		case r.ready <- packet:
		case <-r.stop:
			return
		}
	}
}

// DatagramsWhileWaiting lets the frame limiter wake up for UDP traffic. It
// starts the socket reader after the connection has reached the game loop.
func (ns *Conn) DatagramsWhileWaiting() <-chan udpDatagram {
	if ns == nil {
		return nil
	}
	if ns.udp == nil {
		pc, ok := ns.pc.(*net.UDPConn)
		if !ok {
			return nil
		}
		ns.udp = &udpReceiver{ready: make(chan udpDatagram, udpQueueCap), stop: make(chan struct{})}
		go ns.udp.run(pc, ns.g.Log)
	}
	if ns.udp.ended || ns.udp.count == len(ns.udp.deferred) {
		return nil
	}
	return ns.udp.ready
}

// DeferDatagram keeps receive callbacks in their ordinary tick. An established
// peer's standalone ping can be answered immediately with the current ACK.
func (ns *Conn) DeferDatagram(packet udpDatagram, ok bool) {
	r := ns.udp
	if !ok {
		r.ended = true
		return
	}
	packet.replied = ns.replyToQueuedPing(packet)
	if ns.isServerFrame(packet) {
		r.observeGameFrame(packet.arrived)
	}
	r.deferred[(r.head+r.count)%len(r.deferred)] = packet
	r.count++
}

// WaitForGameFrame queues an imminent snapshot for the next receive pass. It
// only polls within the caller's drawing budget and leaves dispatch to RecvLoop.
func (ns *Conn) WaitForGameFrame(deadline time.Time) {
	if ns == nil || ns.udp == nil || !ns.udp.regularFrames {
		return
	}
	r := ns.udp
	now := time.Now()
	if age := now.Sub(r.lastFrame); age < minGameFrameGap || age > maxGameFrameGap || !deadline.After(now) {
		return
	}
	// A snapshot from the previous tick can still be in the queue. Its
	// arrival time tells us when a newer one is due.
	recent := now.Add(-minGameFrameGap)
	yield := runtime.GOMAXPROCS(0) == 1
	ready := ns.DatagramsWhileWaiting()
	for ready != nil && time.Now().Before(deadline) {
		select {
		case packet, ok := <-ready:
			ns.DeferDatagram(packet, ok)
			if r.lastFrame.After(recent) {
				return
			}
			ready = ns.DatagramsWhileWaiting()
		default:
			if yield {
				runtime.Gosched()
			}
		}
	}
}

// GameFrameArrival reports when the last snapshot arrived, the recent late
// variation in packet spacing, and whether the game is sending around 30 Hz.
func (ns *Conn) GameFrameArrival() (time.Time, time.Duration, bool) {
	if ns == nil || ns.udp == nil {
		return time.Time{}, 0, false
	}
	return ns.udp.lastFrame, ns.udp.frameJitter, ns.udp.regularFrames
}

func (r *udpReceiver) observeGameFrame(arrived time.Time) {
	gap := arrived.Sub(r.lastFrame)
	if gap < 16*time.Millisecond {
		return // duplicates, or a burst of already delayed frames
	}
	r.regularFrames = gap >= minGameFrameGap && gap <= maxGameFrameGap
	// Keep the recent late variation across the short gaps that follow a
	// delayed packet. Give up the extra margin gradually when it goes away.
	r.frameJitter = max(0, r.frameJitter-gameFrameJitterDecay)
	if r.regularFrames {
		r.frameJitter = max(r.frameJitter, gap-gameFrameInterval)
	}
	r.lastFrame = arrived
}

func (ns *Conn) isServerFrame(packet udpDatagram) bool {
	b := packet.data
	if ns.id <= 0 || ns.ind != 0 || packet.from != ns.addr || len(b) < 6 || isExtensionPacket(b) {
		return false
	}
	var key byte
	if ns.g.Xor {
		key = ns.xorKey
	}
	if b[0]^key != 0 {
		return false
	}
	// The original send poll prefixes a world update with its server frame
	// number. A timestamp alone is also used during joining or map transfer.
	var update int
	switch netmsg.Op(b[2] ^ key) {
	case netmsg.MSG_TIMESTAMP:
		update = 5
	case netmsg.MSG_FULL_TIMESTAMP:
		update = 7
	default:
		return false
	}
	return len(b) > update+6 && netmsg.Op(b[update]^key) == netmsg.MSG_UPDATE_STREAM
}

func (ns *Conn) replyToQueuedPing(packet udpDatagram) bool {
	if ns.id != -1 || len(packet.data) != 7 || isExtensionPacket(packet.data) {
		return false
	}
	peer := ns.g.connByAddr(packet.from)
	if peer == nil || peer.field38 != 2 {
		return false
	}
	var data [7]byte
	copy(data[:], packet.data)
	if ns.g.Xor && peer.xorKey != 0 {
		netCrypt(peer.xorKey, data[:])
	}
	if data[0] != byte(peer.ind) || data[2] != byte(netmsg.MSG_CLIENT_PING) {
		return false
	}
	var out [7]byte
	ns.encodePingReply(peer, out[:], binary.LittleEndian.Uint32(data[3:]))
	n, err := ns.writeTo(out[:], packet.from)
	return err == nil && n == len(out)
}

func (r *udpReceiver) read(poll bool) (udpDatagram, bool) {
	if r.count > 0 {
		packet := r.deferred[r.head]
		r.deferred[r.head] = udpDatagram{}
		r.head = (r.head + 1) % len(r.deferred)
		r.count--
		return packet, true
	}
	var packet udpDatagram
	var ok bool
	if poll {
		select {
		case packet, ok = <-r.ready:
		default:
			return udpDatagram{}, false
		}
	} else {
		packet, ok = <-r.ready
	}
	r.ended = !ok
	return packet, ok
}

func (ns *Conn) readDatagram(poll bool) (udpDatagram, bool, error) {
	if ns.udp != nil {
		packet, ok := ns.udp.read(poll)
		if ok {
			if ns.isServerFrame(packet) {
				ns.udp.observeGameFrame(packet.arrived)
			}
			if ns.g.Debug {
				ns.g.Log.Printf("recv %s -> %s [%d]\n%x", packet.from, ns.pc.LocalAddr(), len(packet.data), packet.data)
			}
			if ns.g.handleExtensionPacket(ns.pc, packet.data, packet.from) {
				packet.data = nil
			}
		}
		return packet, ok, nil
	}
	if ns.pc == nil {
		return udpDatagram{}, false, net.ErrClosed
	}
	if poll {
		n, err := canReadConn(ns.g.Debug, ns.g.Log, ns.pc)
		if err != nil || n == 0 {
			return udpDatagram{}, false, err
		}
	}
	var buf [udpReadSize]byte
	n, from, err := ns.g.recvRaw(ns.pc, buf[:])
	if err != nil {
		return udpDatagram{}, false, err
	}
	return udpDatagram{data: buf[:n], from: from}, true, nil
}
