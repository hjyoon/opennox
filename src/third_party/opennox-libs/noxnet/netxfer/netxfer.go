package netxfer

import (
	"math"
	"time"

	"github.com/opennox/libs/noxnet/netmsg"
)

const (
	minStreams           = 16
	maxStreams           = 256
	blockSize            = 512
	maxUnwrappedChunks   = math.MaxUint16
	maxUnwrappedDataSize = maxUnwrappedChunks * blockSize
	retryInterval        = 3 * time.Second
	receiveTimeout       = 30 * time.Second
	maxRetries           = 20
)

type Data struct {
	Action Action
	Type   string
	Data   []byte
}

type Conn interface {
	comparable
	SendReliable(m netmsg.Message) error
	SendUnreliable(m netmsg.Message) error
}

type State[C Conn] struct {
	Sender[C]
	Receiver[C]
}

func (x *State[C]) Reset(n int) {
	x.Sender.Reset(n)
	x.Receiver.Reset(n)
}

func (x *State[C]) Update(ts time.Duration) {
	x.Sender.Update(ts)
	x.Receiver.Update(ts)
}

// CancelAll releases transfers for a departing peer while its transport can
// still send the cancellation for accepted outbound transfers.
func (x *State[C]) CancelAll(conn C) {
	x.Receiver.closePeer(conn)
	x.Sender.cancelPeer(conn, true)
}

// PeerClosed releases all transfers for a connection that is no longer usable.
func (x *State[C]) PeerClosed(conn C) {
	x.Receiver.closePeer(conn)
	x.Sender.cancelPeer(conn, false)
}

func (x *State[C]) Handle(conn C, ts time.Duration, m Msg) {
	switch m := m.(type) {
	case *MsgStart:
		x.Receiver.HandleStart(conn, ts, m)
	case *MsgAccept:
		x.Sender.HandleAccept(conn, m)
	case *MsgCancel:
		x.Receiver.HandleCancel(conn, m)
	case *MsgAbort:
		x.Sender.HandleAbort(conn, m)
	case *MsgData:
		x.Receiver.HandleData(conn, ts, m)
	case *MsgAck:
		x.Sender.HandleAck(conn, m)
	case *MsgDone:
		x.Sender.HandleDone(conn, m)
	}
}
