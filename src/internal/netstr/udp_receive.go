package netstr

import (
	"encoding/binary"
	"errors"
	"net"
	"net/netip"
	"time"

	"github.com/opennox/libs/log"
	"github.com/opennox/libs/noxnet/netmsg"
)

const (
	udpReadSize       = 16384
	udpQueueCap       = 128
	gameFrameInterval = time.Second / 30
	minGameFrameGap   = 25 * time.Millisecond
	maxGameFrameGap   = 42 * time.Millisecond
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

	deferred       [udpQueueCap]udpDatagram
	head           int
	count          int
	ended          bool
	lastFrame      time.Time
	frameTimestamp uint16
	frameGap       time.Duration
	regularFrames  bool
	framePhase     time.Time
	framePeriod    time.Duration
	frameVariation time.Duration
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
	if timestamp, ok := ns.serverFrameTimestamp(packet); ok {
		r.observeGameFrame(packet.arrived, timestamp)
	}
	r.deferred[(r.head+r.count)%len(r.deferred)] = packet
	r.count++
}

// WaitForGameFrame queues an imminent snapshot for the next receive pass. It
// waits within the caller's drawing budget and leaves dispatch to RecvLoop.
func (ns *Conn) WaitForGameFrame(deadline time.Time) {
	if ns == nil || ns.udp == nil || !ns.udp.regularFrames {
		return
	}
	r := ns.udp
	now := time.Now()
	if age := now.Sub(r.lastFrame); age < minGameFrameGap || age >= 2*gameFrameInterval || !deadline.After(now) {
		return
	}
	// A snapshot from the previous tick can still be in the queue. Its
	// arrival time tells us when a newer one is due.
	recent := now.Add(-minGameFrameGap)
	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()
	for ready := ns.DatagramsWhileWaiting(); ready != nil && time.Now().Before(deadline); ready = ns.DatagramsWhileWaiting() {
		select {
		case <-timer.C:
			return
		case packet, ok := <-ready:
			ns.DeferDatagram(packet, ok)
			if r.lastFrame.After(recent) {
				return
			}
		}
	}
}

// GameFrameEstimate reports the next expected arrival, the estimated period,
// and the average absolute prediction error. Its zero value leaves a stalled
// or slower host paced by the client's presentation clock.
func (ns *Conn) GameFrameEstimate(now time.Time) (arrival time.Time, period, variation time.Duration) {
	if ns == nil || ns.udp == nil || !ns.udp.regularFrames || now.Sub(ns.udp.lastFrame) >= 2*gameFrameInterval {
		return time.Time{}, 0, 0
	}
	r := ns.udp
	return r.framePhase.Add(r.framePeriod), r.framePeriod, r.frameVariation
}

func (r *udpReceiver) observeGameFrame(arrived time.Time, timestamp uint16) {
	gap := arrived.Sub(r.lastFrame)
	step := int16(timestamp - r.frameTimestamp)
	restart := gap >= 3*gameFrameInterval || step > 3
	if gap <= 0 || step <= 0 && !restart {
		return // already observed, duplicate or out of order
	}
	previousGap := r.frameGap
	r.frameGap = 0
	if !restart {
		r.frameGap = gap / time.Duration(step)
	}
	// A late packet followed by an early one can still have a regular
	// average cadence. Give the first unusually spaced packet one interval
	// of grace to distinguish a burst from a sustained rate change.
	regularPair := previousGap > 0 && nearGameFrameRate((previousGap+r.frameGap)/2)
	grace := r.regularFrames && nearGameFrameRate(previousGap)
	r.regularFrames = !restart && (nearGameFrameRate(r.frameGap) || regularPair || grace)
	r.lastFrame = arrived
	r.frameTimestamp = timestamp
	if !r.regularFrames {
		r.framePhase = arrived
		r.framePeriod = gameFrameInterval
		r.frameVariation -= r.frameVariation / 16
		return
	}
	// Track the server's phase and rate over several snapshots so one early
	// or late packet has little influence on the next presentation slot.
	expected := r.framePhase.Add(r.framePeriod * time.Duration(step))
	offset := arrived.Sub(expected)
	r.framePhase = expected.Add(offset / 8)
	r.framePeriod = max(minGameFrameGap, min(maxGameFrameGap, r.framePeriod+offset/64))
	r.frameVariation += (offset.Abs() - r.frameVariation) / 16
}

func nearGameFrameRate(interval time.Duration) bool {
	return interval >= minGameFrameGap && interval <= maxGameFrameGap
}

func (ns *Conn) serverFrameTimestamp(packet udpDatagram) (uint16, bool) {
	b := packet.data
	if ns.id <= 0 || ns.ind != 0 || packet.from != ns.addr || len(b) < 6 || isExtensionPacket(b) {
		return 0, false
	}
	var key byte
	if ns.g.Xor {
		key = ns.xorKey
	}
	if b[0]^key != 0 {
		return 0, false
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
		return 0, false
	}
	if len(b) <= update+6 || netmsg.Op(b[update]^key) != netmsg.MSG_UPDATE_STREAM {
		return 0, false
	}
	return uint16(b[3]^key) | uint16(b[4]^key)<<8, true
}

func (ns *Conn) replyToQueuedPing(packet udpDatagram) bool {
	if ns.id != -1 || len(packet.data) != 7 || isExtensionPacket(packet.data) {
		return false
	}
	peer := ns.g.connByAddr(packet.from)
	if peer == nil || peer.handshakeState != clientAcceptComplete {
		return false
	}
	var data [7]byte
	copy(data[:], packet.data)
	if ns.g.Xor && peer.xorKey != 0 {
		applyGameStreamByteMask_56FDD0(peer.xorKey, data[:])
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
			if timestamp, ok := ns.serverFrameTimestamp(packet); ok {
				ns.udp.observeGameFrame(packet.arrived, timestamp)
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
