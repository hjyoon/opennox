package netstr

import (
	"errors"
	"net"
	"net/netip"
	"sync/atomic"
	"time"

	"github.com/opennox/libs/log"
)

const (
	udpSendQueueCap  = 32
	udpCloseWriteMax = 100 * time.Millisecond
)

var errUDPSendQueueFull = errors.New("UDP send queue is full")

type udpSendOptions struct {
	countBytes bool
	pingSentAt *atomic.Pointer[time.Time]
}

type udpSendPacket struct {
	data []byte
	addr netip.AddrPort
	udpSendOptions
}

// udpSender owns the socket writes. The game loop owns the protocol state,
// including packet sequence numbers, acknowledgements and retransmissions.
type udpSender struct {
	queue   chan *udpSendPacket
	free    chan *udpSendPacket
	done    chan struct{}
	cancel  atomic.Bool
	written atomic.Uint32
}

func newUDPSender(pc net.PacketConn, logger *log.Logger, debug bool) *udpSender {
	s := &udpSender{
		queue: make(chan *udpSendPacket, udpSendQueueCap),
		free:  make(chan *udpSendPacket, udpSendQueueCap),
		done:  make(chan struct{}),
	}
	slots := new([udpSendQueueCap]udpSendPacket)
	for i := range slots {
		s.free <- &slots[i]
	}
	go s.run(pc, logger, debug)
	return s
}

func (s *udpSender) enqueue(data []byte, addr netip.AddrPort, opts udpSendOptions) (int, error) {
	var packet *udpSendPacket
	select {
	case packet = <-s.free:
	default:
		return 0, errUDPSendQueueFull
	}
	// The frame can immediately reuse its send and encryption buffers.
	packet.data = append(packet.data[:0], data...)
	packet.addr = addr
	packet.udpSendOptions = opts
	s.queue <- packet // Each free slot also reserves room in the queue.
	return len(data), nil
}

func (s *udpSender) run(pc net.PacketConn, logger *log.Logger, debug bool) {
	defer close(s.done)
	for packet := range s.queue {
		if s.cancel.Load() {
			return
		}
		if packet.pingSentAt != nil {
			// Publish before sending so a fast reply can use the timestamp.
			sentAt := time.Now()
			packet.pingSentAt.Store(&sentAt)
		}
		n, err := writeTo(debug, logger, pc, packet.data, packet.addr)
		if err == nil && packet.countBytes {
			s.written.Add(uint32(n))
		}
		if (err != nil || n != len(packet.data)) && packet.pingSentAt != nil {
			packet.pingSentAt.Store(nil)
		}
		packet.udpSendOptions = udpSendOptions{}
		s.free <- packet
	}
}
