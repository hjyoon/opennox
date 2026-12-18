package netstr

import (
	"errors"
	"io"
	"time"

	"github.com/opennox/libs/noxnet/netmsg"
)

func (ns *Conn) SendUnreliableMsg(msg netmsg.Message, flush bool) (int, error) {
	buf, err := netmsg.Append(nil, msg)
	if err != nil {
		return 0, err
	}
	return ns.SendUnreliable(buf, flush)
}

// SendUnreliableBeforeClose writes a shutdown response ahead of staged game
// data. Earlier datagrams already handed to the socket writer go out first.
func (ns *Conn) SendUnreliableBeforeClose(buf []byte) (int, error) {
	if !ns.isRegistered() {
		return -3, errors.New("no net struct")
	}
	if len(buf) == 0 {
		return -2, errors.New("empty buffer")
	}
	if ns.udpSend != nil {
		ns.drainQueuedWritesBeforeClose()
		// Teardown can flush the stream again after the shutdown response.
		defer ns.pc.SetWriteDeadline(time.Time{})
	}
	return ns.sendUnreliableNow(buf, udpSendOptions{})
}

func (ns *Conn) SendUnreliable(buf []byte, flush bool) (int, error) {
	if ns == nil {
		return -3, errors.New("no net struct")
	}
	if len(buf) == 0 {
		return -2, errors.New("empty buffer")
	}
	if flush {
		return ns.sendUnreliableNow(buf, udpSendOptions{})
	}
	dst := ns.sendDestBuf()
	if len(buf) > len(dst) {
		return -7, io.ErrShortBuffer
	}
	copy(dst, buf)
	ns.sendWrite += len(buf)
	return len(buf), nil
}

func (ns *Conn) sendUnreliableNow(buf []byte, opts udpSendOptions) (int, error) {
	n := len(buf)
	dst := ns.sendDestBuf()
	if n+2 > len(dst) {
		return -7, io.ErrShortBuffer
	}
	copy(dst[:2], ns.data2hdr()[:2])
	copy(dst[2:2+n], buf)
	opts.countBytes = true
	return ns.writeDatagram(dst[:n+2], ns.addr, opts)
}

func (ns *Conn) sendDestBuf() []byte {
	if ns == nil {
		return nil
	}
	return ns.sendBuf[ns.sendWrite:]
}

func (ns *Conn) callSendPoll(buf []byte) int {
	if ns.sendPoll == nil {
		return 0
	}
	return ns.sendPoll(ns, buf)
}

func (ns *Conn) Flush() error {
	return ns.sendFlush(false)
}

func (ns *Conn) FlushAndPoll() error {
	return ns.sendFlush(true)
}

func (ns *Conn) sendFlush(poll bool) error {
	if ns == nil {
		return errors.New("nil connection")
	}
	ns.reliable.sendPackets_5552D0(ns.g.networkClock, nil)
	if poll {
		dst := ns.sendDestBuf()
		n := ns.callSendPoll(dst)
		if n > 0 && n <= len(dst) {
			ns.sendWrite += n
		}
	}
	buf := ns.sendBuf[:ns.sendWrite]
	if len(buf) <= 2 {
		return nil // don't send the header only
	}
	_, err := ns.writeDatagram(buf, ns.addr, udpSendOptions{countBytes: true})
	if err != nil {
		return err
	}
	ns.sendWrite = 2 // keep the header
	return nil
}
