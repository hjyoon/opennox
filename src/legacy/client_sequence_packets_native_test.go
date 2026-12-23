package legacy

import (
	"reflect"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

func TestClientSequenceQueuePreservesWrapDeduplicationAndTimeout(t *testing.T) {
	ticks := uint64(500)
	oldTicks := PlatformTicks
	PlatformTicks = func() uint64 { return ticks }
	t.Cleanup(func() { PlatformTicks = oldTicks })

	queue := clientSequenceQueue{expected: 0xfffe}
	queued := []byte{3}
	queue.add(0, queued)
	queued[0] = 99
	queue.add(0xffff, []byte{2})
	queue.add(0xfffe, []byte{1})
	queue.add(0xffff, []byte{99})
	queue.add(0xfffd, []byte{99})

	var got []byte
	deliver := func(data []byte) { got = append(got, data...) }
	if result := queue.drain(deliver); result != 0 || queue.expected != 1 || !reflect.DeepEqual(got, []byte{1, 2, 3}) {
		t.Fatalf("wrapped queue: result=%d expected=%d payload=%v", result, queue.expected, got)
	}

	queue.add(3, []byte{6})
	queue.add(1, []byte{4})
	if result := queue.drain(deliver); result != 3 || queue.expected != 2 {
		t.Fatalf("missing sequence: result=%d expected=%d", result, queue.expected)
	}
	ticks += 30_000
	if result := queue.drain(deliver); result != 30_000 || queue.expected != 2 {
		t.Fatalf("timeout boundary: result=%d expected=%d", result, queue.expected)
	}
	ticks++
	if result := queue.drain(deliver); result != 0 || queue.expected != 2 {
		t.Fatalf("idle drain kept the previous stopping point: result=%d expected=%d", result, queue.expected)
	}
	queue.add(2, []byte{5})
	if result := queue.drain(deliver); result != 3 || queue.expected != 4 || !reflect.DeepEqual(got, []byte{1, 2, 3, 4, 5, 6}) {
		t.Fatalf("filled gap: result=%d expected=%d payload=%v", result, queue.expected, got)
	}

	queue.add(6, []byte{8})
	queue.add(4, []byte{7})
	queue.drain(deliver)
	ticks += 30_001
	if result := queue.drain(deliver); result != 6 || queue.expected != 7 || !reflect.DeepEqual(got, []byte{1, 2, 3, 4, 5, 6, 7, 8}) {
		t.Fatalf("timeout recovery: result=%d expected=%d payload=%v", result, queue.expected, got)
	}
}

func TestClientSequenceQueueTimeoutAcrossClockRollover(t *testing.T) {
	var ticks uint64
	oldTicks := PlatformTicks
	PlatformTicks = func() uint64 { return ticks }
	t.Cleanup(func() { PlatformTicks = oldTicks })

	for _, test := range []struct {
		name     string
		elapsed  uint64
		expected uint16
		payloads []byte
	}{
		{"short gap", 5, 0xffff, []byte{1}},
		{"at timeout", 30_000, 0xffff, []byte{1}},
		{"past timeout", 30_001, 1, []byte{1, 2}},
	} {
		t.Run(test.name, func(t *testing.T) {
			ticks = 1<<32 - 2
			queue := clientSequenceQueue{expected: 0xfffe}
			queue.add(0, []byte{2})
			queue.add(0xfffe, []byte{1})
			var delivered []byte
			deliver := func(data []byte) { delivered = append(delivered, data...) }
			queue.drain(deliver)
			ticks += test.elapsed
			queue.drain(deliver)
			if queue.expected != test.expected || !reflect.DeepEqual(delivered, test.payloads) {
				t.Fatalf("at %d ms expected sequence %04x and delivered %v, want %04x and %v",
					test.elapsed, queue.expected, delivered, test.expected, test.payloads)
			}
		})
	}
}

func TestClientSequenceDispatchRetainsNewSessionAfterReset(t *testing.T) {
	oldReceive, oldTicks := ReceiveClientDatagram_48EA70, PlatformTicks
	t.Cleanup(func() {
		ReleaseClientSequenceQueue_48D760()
		ReceiveClientDatagram_48EA70 = oldReceive
		PlatformTicks = oldTicks
	})
	PlatformTicks = func() uint64 { return 1_320 }
	InitClientSequenceQueue_48D740()

	queueRate := func(sequence, rate byte) {
		packet := []byte{byte(netmsg.MSG_SEQ_IMPORTANT), sequence, 0, 2, byte(netmsg.MSG_RATE_CHANGE), rate}
		if size := QueueClientSequencePacket_48D5A0(packet, true); size != len(packet) {
			t.Fatalf("queued %d bytes, want %d", size, len(packet))
		}
	}
	queueRate(0, 1)
	queueRate(1, 2)
	var got []byte
	ReceiveClientDatagram_48EA70 = func(sender ntype.PlayerInd, packet []byte) int {
		if sender != server.HostPlayerIndex || len(packet) != 2 || cap(packet) != len(packet) || packet[0] != byte(netmsg.MSG_RATE_CHANGE) {
			t.Fatalf("unexpected datagram from %d: %x (cap %d)", sender, packet, cap(packet))
		}
		got = append(got, packet[1])
		if packet[1] == 1 {
			ReleaseClientSequenceQueue_48D760()
			InitClientSequenceQueue_48D740()
			queueRate(0, 3)
		}
		return 1
	}
	DispatchClientSequencePackets_48D660()
	if !reflect.DeepEqual(got, []byte{1}) || clientSequences.expected != 0 {
		t.Fatalf("previous session advanced the new queue: rates=%v sequence=%v", got, clientSequences.expected)
	}
	DispatchClientSequencePackets_48D660()
	if !reflect.DeepEqual(got, []byte{1, 3}) || clientSequences.expected != 1 {
		t.Fatalf("new session did not receive its first datagram: rates=%v sequence=%v", got, clientSequences.expected)
	}
}
