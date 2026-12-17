package netxfer

import (
	"bytes"
	"testing"
	"time"
)

func TestReceiveReorderedAndRepeatedChunks(t *testing.T) {
	blocks := [][]byte{
		bytes.Repeat([]byte{1}, blockSize),
		bytes.Repeat([]byte{2}, blockSize),
		bytes.Repeat([]byte{3}, 11),
	}
	shortBlocks := [][]byte{[]byte("first"), []byte("second"), []byte("third")}
	cases := []struct {
		name   string
		blocks [][]byte
		order  []Chunk
	}{
		{"ordered", blocks, []Chunk{1, 2, 3}},
		{"first arrives late", blocks, []Chunk{2, 1, 3}},
		{"reverse arrival", blocks, []Chunk{3, 2, 1}},
		{"retry after acknowledgment loss", blocks, []Chunk{1, 1, 2, 3}},
		{"retry while queued", blocks, []Chunk{2, 2, 1, 3}},
		{"short sequential chunks", shortBlocks, []Chunk{2, 1, 3}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var receiver Receiver[*recordingXferConn]
			receiver.Reset(1)
			conn := &recordingXferConn{}
			want := bytes.Join(tc.blocks, nil)
			received := 0
			receiver.OnReceive(func(sender *recordingXferConn, data Data) {
				received++
				if sender != conn || !bytes.Equal(data.Data, want) {
					t.Error("received content differs from the complete transfer")
				}
				if _, ok := conn.reliable[len(conn.reliable)-1].(*MsgDone); !ok {
					t.Error("completion was not sent before delivery")
				}
			})
			receiver.HandleStart(conn, time.Second, &MsgStart{Size: uint32(len(want))})
			for i, chunk := range tc.order {
				conn.reliable = nil
				receiver.HandleData(conn, time.Second+time.Duration(i), &MsgData{
					Chunk: chunk,
					Data:  tc.blocks[chunk-1],
				})
				done := i == len(tc.order)-1
				wantMessages, wantReceived := 1, 0
				if done {
					wantMessages, wantReceived = 2, 1
				}
				if received != wantReceived || len(conn.reliable) != wantMessages {
					t.Fatalf("after arrival %d (chunk %d): delivered %d, sent %v", i+1, chunk, received, conn.reliable)
				}
				if ack, ok := conn.reliable[0].(*MsgAck); !ok || ack.Chunk != chunk {
					t.Fatalf("acknowledgment for chunk %d: %#v", chunk, conn.reliable[0])
				}
			}
			if receiver.active != 0 {
				t.Fatal("completed transfer still holds the receiver slot")
			}
		})
	}
}

func TestReceiveDrainsQueuedChunksAcrossSequenceWrap(t *testing.T) {
	var receiver Receiver[*recordingXferConn]
	receiver.Reset(1)
	conn := &recordingXferConn{}
	// Position a transfer where the next packet's sequence number will wrap.
	const lastBeforeWrap = ^Chunk(0)
	const receivedBeforeWrap = (int(lastBeforeWrap) - 1) * blockSize
	blocks := [][]byte{
		bytes.Repeat([]byte{1}, blockSize),
		bytes.Repeat([]byte{2}, blockSize),
		bytes.Repeat([]byte{3}, 13),
	}
	want := bytes.Join(blocks, nil)
	receiver.HandleStart(conn, time.Second, &MsgStart{Size: uint32(receivedBeforeWrap + len(want))})
	stream := receiver.arr[0]
	stream.received = receivedBeforeWrap
	stream.nextChunk = lastBeforeWrap
	transfers := 0
	receiver.OnReceive(func(_ *recordingXferConn, data Data) {
		transfers++
		if got := data.Data[receivedBeforeWrap:]; !bytes.Equal(got, want) {
			t.Error("reassembled contents across the sequence wrap differ")
		}
	})
	for _, msg := range [...]MsgData{
		{Chunk: 1, Data: blocks[2]},
		{Chunk: 0, Data: blocks[1]},
		{Chunk: 0, Data: blocks[1]},
		{Chunk: lastBeforeWrap - 1, Data: blocks[0]},
	} {
		receiver.HandleData(conn, 2*time.Second, &msg)
	}
	if transfers != 0 || stream.received != receivedBeforeWrap {
		t.Fatal("queued or repeated packets advanced an incomplete transfer")
	}
	receiver.HandleData(conn, 3*time.Second, &MsgData{Chunk: lastBeforeWrap, Data: blocks[0]})
	if transfers != 1 || receiver.active != 0 {
		t.Fatalf("after delivering the missing chunk: %d deliveries, %d active", transfers, receiver.active)
	}
}
