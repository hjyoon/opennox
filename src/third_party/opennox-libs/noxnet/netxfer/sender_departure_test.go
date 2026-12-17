package netxfer

import (
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
)

type departureTestConn struct {
	reliable []Msg
}

func (c *departureTestConn) SendReliable(m netmsg.Message) error {
	c.reliable = append(c.reliable, m.(*MsgXfer).Msg)
	return nil
}

func (c *departureTestConn) SendUnreliable(netmsg.Message) error { return nil }

func TestCancelDepartingPeerReleasesTransfersWhileWaitingForAccept(t *testing.T) {
	var sender Sender[*departureTestConn]
	sender.Reset(2)
	departing, remaining := &departureTestConn{}, &departureTestConn{}
	data := Data{Action: 2, Type: "SAVEDATA", Data: []byte{1}}
	var departed, active, replacement int
	first, ok := sender.StartSend(departing, data, nil, func(reason Error) {
		if reason != ErrClosed {
			t.Errorf("departure abort = %v", reason)
		}
		departed++
	})
	if !ok {
		t.Fatal("initial transfer could not start")
	}
	if _, ok := sender.StartSend(remaining, data, nil, func(Error) { active++ }); !ok {
		t.Fatal("other peer could not start")
	}

	sender.CancelAll(departing)
	if departed != 1 || active != 0 || len(departing.reliable) != 1 {
		t.Fatalf("departure: aborts %d/%d, messages %v", departed, active, departing.reliable)
	}
	next, ok := sender.StartSend(remaining, data, nil, func(Error) { replacement++ })
	if !ok || next != first {
		t.Fatalf("replacement transfer ID = %d, want released ID %d (started=%t)", next, first, ok)
	}

	// The departed peer's in-flight acceptance can arrive after its send slot was reused.
	sender.HandleAccept(departing, &MsgAccept{SendID: first, RecvID: 55})
	if sender.getS(next).state != sendStarted {
		t.Fatal("the departed peer accepted the replacement transfer")
	}
	sender.HandleAccept(remaining, &MsgAccept{SendID: next, RecvID: 42})
	if sender.getS(next).state != sendAccepted || sender.getS(next).recvID != 42 {
		t.Fatal("the current peer did not accept its transfer")
	}

	sender.CancelAll(remaining)
	if sender.active != 0 || active != 1 || replacement != 1 {
		t.Fatalf("remaining peer: active streams %d, aborts %d/%d", sender.active, active, replacement)
	}
	if len(remaining.reliable) != 3 {
		t.Fatalf("remaining peer sent %d messages, want two starts and one cancel", len(remaining.reliable))
	}
	cancel, ok := remaining.reliable[2].(*MsgCancel)
	if !ok || cancel.RecvID != 42 || cancel.Reason != ErrClosed {
		t.Fatalf("accepted transfer cancel = %#v", remaining.reliable[2])
	}
}
