package netstr

import (
	"errors"
	"slices"
	"time"

	"github.com/opennox/libs/noxnet/netmsg"
)

const reliableRetry = 2 * time.Second

func (g *Streams) MaybeSendReliable() {
	now := g.Now().Truncate(time.Millisecond)
	g.networkClock = now
	if now-g.lastRetrySweepAt <= time.Second {
		return
	}
	for _, ns := range g.streams {
		if ns != nil {
			ns.reliable.scheduleAndResend(now)
		}
	}
	g.lastRetrySweepAt = now
}

// SendReliable copies buf into the reliable send queue before returning.
func (ns *Conn) SendReliable(buf []byte) (int, error) {
	if ns == nil {
		return -3, errors.New("no net struct")
	}
	if len(buf) == 0 {
		return -2, errors.New("empty buffer")
	}
	sequence := ns.reliable.add(ns.data2hdr()[0], buf)
	ns.reliable.sendPackets_5552D0(ns.g.networkClock, &sequence)
	return int(sequence), nil
}

func (ns *Conn) SendReliableMsg(msg netmsg.Message) (int, error) {
	buf, err := netmsg.Append(nil, msg)
	if err != nil {
		return 0, err
	}
	return ns.SendReliable(buf)
}

func (ns *Conn) ReliableInQueue(ops ...netmsg.Op) int {
	return ns.reliable.InQueue(ops...)
}

type reliablePacket struct {
	next       *reliablePacket
	retryAt    time.Duration
	data       []byte
	seq        byte
	shouldSend bool
}

type reliableSender struct {
	write func(data []byte) (int, error)
	seq   uint8
	queue *reliablePacket
}

func (ns *reliableSender) InQueue(ops ...netmsg.Op) int {
	cnt := 0
	for it := ns.queue; it != nil; it = it.next {
		op := netmsg.Op(it.data[2])
		if len(ops) == 0 || slices.Contains(ops, op) {
			cnt++
		}
	}
	return cnt
}

func (ns *reliableSender) add(id byte, buf []byte) byte {
	seq := ns.seq
	ns.seq++

	data := make([]byte, 2+len(buf))
	data[0] = id | reliableFlag
	data[1] = seq
	copy(data[2:], buf)

	q := &reliablePacket{
		shouldSend: true,
		data:       data,
		seq:        seq,
	}
	q.next = ns.queue
	ns.queue = q

	return seq
}

// A supplied sequence selects matching packets. A nil sequence sends packets
// marked ready for transmission.
func (ns *reliableSender) sendPackets_5552D0(now time.Duration, sequence *byte) {
	for packet := ns.queue; packet != nil; packet = packet.next {
		ready := packet.shouldSend
		if sequence != nil {
			ready = packet.seq == *sequence
		}
		if !ready {
			continue
		}
		packet.shouldSend = false
		packet.retryAt = now + reliableRetry
		if _, err := ns.write(packet.data); err != nil {
			return
		}
	}
}

func (ns *reliableSender) Clear() {
	ns.queue = nil
}

func (ns *reliableSender) remove(prev, it *reliablePacket) {
	if head := ns.queue; it == head {
		ns.queue = head.next
	}
	if prev != nil {
		prev.next = it.next
	}
	it.next = nil
	*it = reliablePacket{}
}

func (ns *reliableSender) SetCurrent(seq byte) {
	ns.retry(seq)
	ns.acknowledgeEarlier_555360(seq)
}

func (ns *reliableSender) retry(seq byte) {
	for it := ns.queue; it != nil; it = it.next {
		if it.seq == seq {
			it.shouldSend = true
		}
	}
}

// acknowledgeEarlier_555360 implements the cumulative mode of the original queue
// removal routine (GAME.EXE PE32 0x155360). Near wrap it compares signed bytes.
func (ns *reliableSender) acknowledgeEarlier_555360(seq byte) {
	signedOrder := seq < 0x20 || seq > 0xe0
	var (
		next *reliablePacket
		prev *reliablePacket
	)
	for it := ns.queue; it != nil; it = next {
		next = it.next
		earlier := it.seq < seq
		if signedOrder {
			earlier = int8(it.seq) < int8(seq)
		}
		if earlier {
			ns.remove(prev, it)
			continue
		}
		prev = it
	}
}

func (ns *reliableSender) scheduleAndResend(now time.Duration) {
	for packet := ns.queue; packet != nil; packet = packet.next {
		if packet.retryAt <= now {
			packet.shouldSend = true
		}
	}
	ns.sendPackets_5552D0(now, nil)
}
