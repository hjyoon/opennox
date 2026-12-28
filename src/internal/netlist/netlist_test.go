package netlist

import (
	"bytes"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/inputtrace"
)

func TestCopyPacketsAReusesBackingBuffer(t *testing.T) {
	const ind = ntype.PlayerInd(hostIndex)

	list := New()
	list.Init()
	t.Cleanup(list.Free)

	for i := 0; i < bufSize*2; i++ {
		want := []byte{byte(i), byte(i >> 8)}
		if !list.AddToMsgListCli(ind, Kind1, want) {
			t.Fatalf("iteration %d: failed to queue packet after previous packets were drained", i)
		}
		if got := list.CopyPacketsA(ind, Kind1); !bytes.Equal(got, want) {
			t.Fatalf("iteration %d: CopyPacketsA() = %v, want %v", i, got, want)
		}
	}
}

func TestServerUpdateFlushReplaysHeadersBeforePendingObjects(t *testing.T) {
	const playerIndex = ntype.PlayerInd(7)
	list := New()
	list.Init()
	t.Cleanup(list.Free)

	timestamp := []byte{0x27, 0x34, 0x12}
	playerAnchor := []byte{0xc3, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
	pendingObject := []byte{0x31, 2, 3, 4, 5, 6, 7, 8, 9}
	nextObject := []byte{0x31, 9, 8, 7, 6, 5, 4, 3, 2}
	filler := bytes.Repeat([]byte{0x31}, 0x7f0-len(timestamp)-len(playerAnchor)-len(pendingObject))
	for _, packet := range [][]byte{timestamp, playerAnchor, filler, pendingObject} {
		if !list.AddToMsgListSrv(playerIndex, packet, nil) {
			t.Fatal("initial packet was rejected")
		}
	}
	queuedUpdates := list.ByInd(playerIndex, Kind2)
	flushCalls := 0
	flushed := list.AddToMsgListSrv(playerIndex, nextObject, func(index ntype.PlayerInd) {
		if index != playerIndex {
			t.Fatalf("flushed recipient %d, want %d", index, playerIndex)
		}
		flushCalls++
		for _, want := range [][]byte{timestamp, playerAnchor, filler} {
			if got := queuedUpdates.Get(); !bytes.Equal(got, want) {
				t.Fatal("flush read a different packet")
			}
		}
	})
	if !flushed || flushCalls != 1 {
		t.Fatalf("enqueue = %t, flush calls = %d", flushed, flushCalls)
	}
	for index, want := range [][]byte{timestamp, playerAnchor, pendingObject, nextObject} {
		if got := queuedUpdates.Get(); !bytes.Equal(got, want) {
			t.Fatalf("packet %d = % x, want % x", index, got, want)
		}
	}
	if queuedUpdates.Count() != 0 {
		t.Fatal("extra packets after the replay")
	}
}

func TestServerUpdateRetryUsesRemainingStorage(t *testing.T) {
	const recipient = 7
	list := New()
	list.Init()
	t.Cleanup(list.Free)

	timestamp := []byte{0x27, 0x34, 0x12}
	anchor := []byte{0xc3, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0xff, 0}
	pending := bytes.Repeat([]byte{0x31}, 0x7f0-len(timestamp)-len(anchor))
	packet := bytes.Repeat([]byte{0x32}, 16)
	for _, data := range [][]byte{timestamp, anchor, pending} {
		if !list.AddToMsgListSrv(recipient, data, nil) {
			t.Fatal("initial packet was rejected")
		}
	}
	updates := list.ByInd(recipient, Kind2)
	flushCalls := 0
	if !list.AddToMsgListSrv(recipient, packet, func(_ ntype.PlayerInd) {
		flushCalls++
		updates.Get()
		updates.Get()
	}) || flushCalls != 1 || updates.Size() != 0x800 {
		t.Fatalf("flush calls = %d, stored bytes = %d, want 1 and 2048", flushCalls, updates.Size())
	}
	for _, want := range [][]byte{timestamp, anchor, pending, packet} {
		if got := updates.Get(); !bytes.Equal(got, want) {
			t.Fatal("retry changed a queued record")
		}
	}
}

func TestCopyPacketsAIntoPacksAndClearsTheClientQueue(t *testing.T) {
	const ind = ntype.PlayerInd(hostIndex)
	list := New()
	list.Init()
	t.Cleanup(list.Free)
	var scratch PacketBuffer
	for _, payloads := range [][2][]byte{
		{{1, 2}, {3, 4, 5}},
		{{6}, {7, 8}},
	} {
		for _, payload := range payloads {
			if !list.AddToMsgListCli(ind, Kind0, payload) {
				t.Fatal("could not queue client packet")
			}
		}
		want := append(append([]byte(nil), payloads[0]...), payloads[1]...)
		got := list.CopyPacketsAInto(ind, Kind0, &scratch)
		if !bytes.Equal(got, want) || &got[0] != &scratch[0] {
			t.Fatalf("copied batch = %v, want %v in the supplied storage", got, want)
		}
		if list.ByInd(ind, Kind0).Count() != 0 || list.buffersList[Kind0+1][ind].cur != 0 {
			t.Fatal("client send list or its backing storage retained the batch")
		}
	}
}

func TestTracedPlayerInputMarksFollowBytesAndQueueLifetime(t *testing.T) {
	const ind = ntype.PlayerInd(hostIndex)
	list := New()
	list.Init()
	t.Cleanup(list.Free)

	prefix, first, second := []byte{1, 2, 3}, []byte{4, 5, 6}, []byte{7, 8}
	marks := []inputtrace.ControlMark{{Offset: 1, ID: 10}}
	if !list.AddToMsgListCli(ind, Kind0, prefix) ||
		!list.AddTracedPlayerInput(ind, first, marks) {
		t.Fatal("could not fill the send queue")
	}
	marks[0] = inputtrace.ControlMark{Offset: 0, ID: 11}
	if !list.AddTracedPlayerInput(ind, second, marks) {
		t.Fatal("could not queue the second control")
	}
	var scratch PacketBuffer
	list.HandlePacketsAIntoWithTrace(ind, Kind0, &scratch, func(data []byte, got []inputtrace.ControlMark) {
		if want := slices.Concat(prefix, first, second); !bytes.Equal(data, want) {
			t.Fatalf("trace metadata changed the wire bytes: %v, want %v", data, want)
		}
		if &data[0] != &scratch[0] {
			t.Fatal("input was not packed in the supplied buffer")
		}
		want := []inputtrace.ControlMark{{Offset: 4, ID: 10}, {Offset: 6, ID: 11}}
		if !slices.Equal(got, want) {
			t.Fatalf("trace marks = %v, want %v", got, want)
		}
		if list.buffersList[Kind0+1][ind].cur != len(data) {
			t.Fatal("input storage was cleared before the handler returned")
		}
		if !list.AddToMsgListCli(ind, Kind0, prefix) {
			t.Fatal("could not enqueue during host receive")
		}
	})
	if list.ByInd(ind, Kind0).Count() != 0 || list.buffersList[Kind0+1][ind].cur != 0 {
		t.Fatal("input queued by the handler was not cleared after it returned")
	}
	if !list.AddToMsgListCli(ind, Kind0, second) {
		t.Fatal("could not enqueue after host receive")
	}
	data, got := list.CopyPacketsAIntoWithTrace(ind, Kind0, &scratch)
	if len(got) != 0 || !bytes.Equal(data, second) {
		t.Fatalf("reused queue retained trace state: bytes=%v trace=%v", data, got)
	}
}

func TestVisitPendingPacketsCanRemoveCurrentPacket_420A60(t *testing.T) {
	const ind = ntype.PlayerInd(hostIndex)
	list := New()
	list.Init()
	t.Cleanup(list.Free)

	for id := byte(1); id <= 3; id++ {
		if !list.AddTracedPlayerInput(ind, []byte{id, 0}, []inputtrace.ControlMark{{ID: uint64(id)}}) {
			t.Fatalf("could not queue packet %d", id)
		}
	}
	packets := list.ByInd(ind, Kind0)
	var visited []byte
	packets.Each(func(packet []byte) bool {
		visited = append(visited, packet[0])
		packets.FindAndFreeBuf(packet)
		return false
	})
	if want := []byte{1, 2, 3}; !bytes.Equal(visited, want) {
		t.Errorf("visited packets = %v, want %v", visited, want)
	}
	if packets.Count() != 0 || packets.Size() != 0 || packets.first != nil || packets.last != nil {
		t.Error("the queue retained packets after the visitor removed them")
	}
	if len(packets.inputMarks) != 0 {
		t.Error("the queue retained trace marks for removed packets")
	}
}
