package netxfer

import (
	"testing"
	"time"
)

func TestReceiveSlotBelongsToCurrentPeer(t *testing.T) {
	var receiver Receiver[*recordingXferConn]
	receiver.Reset(1)
	previous, current := &recordingXferConn{}, &recordingXferConn{}
	receiver.HandleStart(previous, time.Second, &MsgStart{Size: 2})
	receiver.HandleCancel(previous, &MsgCancel{RecvID: 0})
	receiver.HandleStart(current, 2*time.Second, &MsgStart{Size: 2})

	// Leave notifications and data may still be in transit on the old connection.
	receiver.HandleCancel(previous, &MsgCancel{RecvID: 0})
	receiver.HandleData(previous, 3*time.Second, &MsgData{RecvID: 0, Chunk: 1, Data: []byte("AB")})
	if receiver.arr[0] == nil || receiver.arr[0].lastUpdate != 2*time.Second || len(current.reliable) != 1 {
		t.Fatal("the old connection disturbed the current receive slot")
	}

	deliveries := 0
	receiver.OnReceive(func(sender *recordingXferConn, data Data) {
		deliveries++
		if sender != current || string(data.Data) != "CD" {
			t.Errorf("delivered data %q with the wrong transfer owner or contents", data.Data)
		}
	})
	receiver.HandleData(current, 4*time.Second, &MsgData{RecvID: 0, Chunk: 1, Data: []byte("CD")})
	if deliveries != 1 || receiver.active != 0 {
		t.Fatalf("after owner completed: %d deliveries, %d active", deliveries, receiver.active)
	}
}

func TestPeerDepartureReleasesPartialInboundTransfer(t *testing.T) {
	var x State[*recordingXferConn]
	x.Reset(2)
	departing, other := &recordingXferConn{}, &recordingXferConn{}
	x.HandleStart(departing, time.Second, &MsgStart{Size: 2})
	x.HandleStart(other, time.Second, &MsgStart{Size: 2})

	x.CancelAll(departing)
	if x.Receiver.active != 1 || x.Receiver.arr[0] != nil || x.Receiver.arr[1].conn != other {
		t.Fatal("departure did not retire only the departing peer's receive slot")
	}
	x.HandleStart(other, 2*time.Second, &MsgStart{Size: 2})
	if x.Receiver.active != 2 || x.Receiver.arr[0].conn != other || len(departing.reliable) != 1 {
		t.Fatal("released receive slot was not reusable or notified the departing peer")
	}
}

func TestPeerClosedRetiresOutgoingAndIncomingTransfers(t *testing.T) {
	var x State[*recordingXferConn]
	x.Reset(3)
	departed, remaining := &recordingXferConn{}, &recordingXferConn{}
	x.HandleStart(departed, time.Second, &MsgStart{Size: 10})
	x.HandleStart(remaining, time.Second, &MsgStart{Size: 10})
	aborted := 0
	data := Data{Data: []byte("character save")}
	onAbort := func(reason Error) {
		if reason != ErrClosed {
			t.Errorf("closed connection reported %v", reason)
		}
		aborted++
	}
	first, ok := x.StartSend(departed, data, nil, onAbort)
	if !ok {
		t.Fatal("could not start outbound transfer")
	}
	x.HandleAccept(departed, &MsgAccept{SendID: first, RecvID: 3})
	if _, ok := x.StartSend(departed, data, nil, onAbort); !ok {
		t.Fatal("could not start transfer awaiting acceptance")
	}
	if _, ok := x.StartSend(remaining, data, nil, func(Error) {
		t.Error("other peer's transfer was aborted")
	}); !ok {
		t.Fatal("could not start other peer's transfer")
	}

	x.PeerClosed(departed)
	x.PeerClosed(departed)
	if x.Sender.active != 1 || x.Receiver.active != 1 || aborted != 2 {
		t.Fatalf("outgoing %d, incoming %d, aborts %d", x.Sender.active, x.Receiver.active, aborted)
	}
	if len(departed.reliable) != 3 {
		t.Fatalf("closed transport received %d messages, want three opening messages", len(departed.reliable))
	}
}
