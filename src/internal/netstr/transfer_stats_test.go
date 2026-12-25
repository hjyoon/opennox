package netstr

import (
	"testing"
	"time"
)

func TestTransferSamplesStayWithTheirStreamSlot(t *testing.T) {
	var ticks time.Duration
	first, second := NewStreams(nil), NewStreams(nil)
	for _, streams := range []*Streams{first, second} {
		streams.Now = func() time.Duration { return ticks }
		for slot := range 3 {
			streams.streams[slot] = &Conn{g: streams, ind: slot}
		}
	}
	host, peer, otherPeer := first.streams[0], first.streams[1], first.streams[2]
	host.addTransferStats(44)
	host.udpSend = &udpSender{}
	host.udpSend.written.Store(8)
	peer.addTransferStats(123)
	otherPeer.addTransferStats(252)
	second.streams[1].addTransferStats(999)

	check := func(streams *Streams, slot int, want uint32) {
		t.Helper()
		if got := streams.TransferSample_553ED0(slot); got != want {
			t.Errorf("slot %d at %s = %d bytes, want %d", slot, ticks, got, want)
		}
	}
	ticks = 999 * time.Millisecond
	check(first, 0, 0)
	check(first, 1, 0)
	ticks = time.Second
	check(first, 0, 52)
	check(first, 1, 123)
	check(first, 2, 252)
	check(second, 1, 999)
	check(first, 1, 123)
	if got := host.TransferStats(); got != 0 {
		t.Errorf("sample did not drain the sender, %d bytes remain", got)
	}

	peer.addTransferStats(75)
	first.streams[1] = nil
	ticks = 1999 * time.Millisecond
	check(first, 1, 123)
	ticks = 2 * time.Second
	check(first, 1, 75)
	check(second, 1, 0)
	check(first, 1, 75)

	ticks = 0xfffffffe * time.Millisecond
	check(first, 2, 0)
	otherPeer.addTransferStats(31)
	ticks += 999 * time.Millisecond
	check(first, 2, 0)
	ticks += time.Millisecond
	check(first, 2, 31)
}
