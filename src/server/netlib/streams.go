package netlib

import (
	"net/netip"
	"time"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/common/ntype"
)

const (
	RecvCanRead = RecvFlags(0x1)
	RecvNoHooks = RecvFlags(0x2)
	RecvJustOne = RecvFlags(0x4)
)

type RecvFlags int

func (v RecvFlags) Has(mask RecvFlags) bool {
	return v&mask != 0
}

type StreamID interface {
	String() string
	IsHost() bool
	Player() ntype.PlayerInd
	IP() netip.Addr
	Addr() netip.AddrPort
}

type StreamStats interface {
	StreamID
	TransferStats() uint32
}

type Stream interface {
	StreamID
	StreamStats
	SendStream
	RecvStream
	Close() error
}

type RecvStream interface {
	StreamID
	RecvLoop(noHooks bool) int
}

type SendStream interface {
	StreamID

	SendUnreliable(buf []byte, flush bool) (int, error)
	SendUnreliableMsg(msg netmsg.Message, flush bool) (int, error)

	SendReliable(buf []byte) (int, error)
	SendReliableMsg(msg netmsg.Message) (int, error)
	ReliableInQueue(ops ...netmsg.Op) int

	Flush() error
	FlushAndPoll() error
	SendCode6() int
	SendClientClose()
	SendServerClose()
}

type SendStreamID interface {
	StreamID
	SendStream
}

type Streams interface {
	HostStream() Stream
	StreamByPlayerInd(pid ntype.PlayerInd) Stream
	MaybeSendReliable()
	ProcessStats(min, max time.Duration)
	GetTimingByInd1(ind ntype.PlayerInd) int
}
