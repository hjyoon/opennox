package netstr

import (
	"bytes"
	"encoding/binary"
	"math/rand"
	"net"
	"net/netip"
	"time"

	"github.com/opennox/libs/log"
	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/platform"
	"github.com/opennox/libs/prand"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server/netlib"
)

const (
	maxStructs   = 128
	maskID       = byte(maxStructs - 1) // 0x7F
	reliableFlag = byte(maxStructs)     // 0x80
	anyID        = byte(0xff)
)

const (
	codeErr2           = netmsg.Op(0x02)
	code3              = netmsg.Op(0x03)
	codeAlreadyJoined4 = netmsg.Op(0x04)
	codeSpeedProbe     = netmsg.Op(0x05) // GAME.EXE 00552F74 constructs the probe.
	codeSpeedProbeAck  = netmsg.Op(0x07) // GAME.EXE 005534AB sets the reply opcode.
	code9              = netmsg.Op(0x09)
	code37             = netmsg.Op(0x25)
	code38             = netmsg.Op(0x26)
)

var (
	Log = log.New("network")
)

func NewStreams(frame func() uint32) *Streams {
	s := &Streams{
		KeyRand: func(min, max int) int {
			return min + rand.Intn(max-min)
		},
		PacketDropRand: prand.New(0).Int,
		IsHost: func() bool {
			return false
		},
		IsFlag4: func() bool {
			return false
		},
		GameFrame:     frame,
		Now:           platform.Ticks,
		Sleep:         platform.Sleep,
		Debug:         DebugSockets,
		Log:           Log,
		Xor:           true,
		MaxPacketLoss: 3,
	}
	s.reset()
	return s
}

type Streams struct {
	lastRetrySweepAt time.Duration // GAME.EXE 00839D8C.
	networkClock     time.Duration // GAME.EXE 00835B44. Whole milliseconds.
	lis              Server
	streams          [maxStructs]*Conn
	joinProbes       [maxStructs]joinPingProbe
	peerRoundTrips   [maxStructs]peerRoundTripTiming
	transfer         [maxStructs]streamTransferStats
	sendXorBuf       [4096]byte // TODO: remove this buffer?
	Log              *log.Logger
	Now              func() time.Duration
	Sleep            func(dt time.Duration)
	IsHost           func() bool
	IsFlag4          func() bool
	GameFrame        func() uint32
	GetMaxPlayers    func() int
	OnDiscover       func(src, dst []byte) int
	OnExtPacket      func(pc net.PacketConn, buf1 []byte, from netip.AddrPort)
	KeyRand          func(min, max int) int
	PacketDropRand   func(min, max int) int
	PacketDrop       int
	MaxPacketLoss    int
	Responded        bool
	Xor              bool
	Debug            bool
}

func (g *Streams) reset() {
	for i, ns := range g.streams {
		if ns != nil && ns.pc != nil {
			_ = ns.Close()
		}
		g.streams[i] = nil
	}
	for i := range g.joinProbes {
		g.joinProbes[i] = joinPingProbe{}
	}
}

func (g *Streams) ConnByPlayerInd(pind ntype.PlayerInd) *Conn {
	return g.streams[int(pind)+1]
}

func (g *Streams) getForPacket(i int) handle {
	return handle{g, i}
}

// GetTimingByInd1 reads the peer's average as in GAME.EXE 00554271.
func (g *Streams) GetTimingByInd1(playerIndex ntype.PlayerInd) int {
	return int(g.peerRoundTrips[int(playerIndex)+1].averageMS)
}

func (g *Streams) ByPlayer(p ntype.Player) *Conn {
	return g.ConnByPlayerInd(p.PlayerIndex())
}

func (g *Streams) StreamByPlayerInd(pind ntype.PlayerInd) netlib.Stream {
	return g.ConnByPlayerInd(pind)
}

func (g *Streams) HostStream() netlib.Stream {
	return g.Host()
}

func (g *Streams) Host() *Conn {
	return g.streams[0]
}

func (g *Streams) Update() {
	g.refreshClockAndExpireHandshakes_5524C0()
	g.MaybeSendReliable()
}

// GAME.EXE 00553432 updates a 0x20-byte record per peer at 00838D88.
type peerRoundTripTiming struct {
	nextSample       uint32    // PE32 +0x00. Updated at 00553498.
	clientPingSentMS uint32    // PE32 +0x04. Copied from MSG_CLIENT_PING at 005533AA.
	samplesMS        [5]uint32 // PE32 +0x08. Stored at 00553462.
	averageMS        uint32    // PE32 +0x1C. Updated on wrap at 00553492.
}

// GAME.EXE 005521A0 processes the 0x44-byte join probes at 00836B88.
type joinPingProbe struct {
	active         bool              // PE32 +0x00.
	lostSamples    uint8             // PE32 +0x04.
	addr           netip.AddrPort    // PE32 +0x08. Originally a sockaddr.
	nextSample     uint8             // PE32 +0x05. Index into samples.
	samples        [10]time.Duration // PE32 +0x18. Originally signed milliseconds.
	lastPingSentAt time.Duration     // PE32 +0x40. Originally platform milliseconds.
}

func (probe *joinPingProbe) writeJoinPingPacket_552340(out []byte, now time.Duration) int {
	probe.lastPingSentAt = now
	out[2] = byte(netmsg.MSG_SERVER_PING)
	out[3] = probe.nextSample
	binary.LittleEndian.PutUint32(out[4:], uint32(now.Milliseconds()))
	return 8
}

func (g *Streams) getFreeIndex() (int, bool) {
	for i, it := range g.streams {
		if it == nil {
			return i, true
		}
	}
	return -1, false
}

func (g *Streams) getFreeIndexWithAddr(addr netip.AddrPort) (int, bool) {
	for i, it := range g.streams {
		if it == nil {
			return i, true
		} else if it.addr == addr {
			return i, false
		}
	}
	return -1, false
}

func (g *Streams) findFreeJoinPingProbe_553D10() int {
	for i := range g.joinProbes {
		if !g.joinProbes[i].active {
			return i
		}
	}
	return -1
}

func (g *Streams) connByAddr(addr netip.AddrPort) *Conn {
	for i := range g.streams {
		ns := g.streams[i]
		if ns == nil {
			continue
		}
		if addr == ns.addr {
			return ns
		}
	}
	return nil
}

func (g *Streams) findJoinPingProbeByAddr_553D30(addr netip.AddrPort) int {
	for i := range g.joinProbes {
		nx := &g.joinProbes[i]
		if addr == nx.addr {
			return i
		}
	}
	return -1
}

func (g *Streams) hasConnWithIndAndAddr(ind handle, addr netip.AddrPort) bool {
	for i := range g.streams {
		ns := g.streams[i]
		if ns == nil {
			continue
		}
		if addr == ns.addr && ind.i == i {
			return true
		}
	}
	return false
}

type Handler func(conn netlib.StreamID, buf []byte) int

type Options struct {
	Port       int
	Max        int
	BufferSize int
	// ExtendedPlayerInput offers or accepts OpenNox's prepared-spell target field.
	ExtendedPlayerInput bool
	// SendPoll polls additional data for sending.
	// Caller must copy the data to provided buffer and return its size.
	SendPoll  Handler
	OnReceive Handler
	OnJoin    JoinCheck
	CheckPass CheckPassFunc
}

func (g *Streams) newStream(id int, opt *Options) *Conn {
	ind, ok := g.getFreeIndex()
	if !ok {
		return nil
	}
	return g.newStreamAt(ind, id, opt)
}

func (g *Streams) newStreamAt(ind int, id int, opt *Options) *Conn {
	ns := &Conn{
		g:                   g,
		ind:                 ind,
		id:                  id,
		max:                 uint32(opt.Max),
		seqRecv:             -1,
		xorKey:              0,
		sendPoll:            opt.SendPoll,
		onReceive:           opt.OnReceive,
		onJoin:              opt.OnJoin,
		checkPass:           opt.CheckPass,
		extendedPlayerInput: opt.ExtendedPlayerInput,
	}
	ns.resetReliable()
	if dsz := opt.BufferSize; dsz > 0 {
		dsz -= dsz % 4
		opt.BufferSize = dsz
	} else {
		opt.BufferSize = 1024
	}
	ns.recv.Grow(2 + opt.BufferSize)

	ns.sendBuf = make([]byte, 2+opt.BufferSize)
	ns.sendWrite = 2
	*ns.data2hdr() = [2]byte{anyID, 0}
	g.streams[ind] = ns
	return ns
}

func (g *Streams) refreshClockAndExpireHandshakes_5524C0() {
	g.networkClock = g.Now().Truncate(time.Millisecond)
	for _, ns := range g.streams {
		if ns == nil {
			continue
		}
		if ns.handshakeState == awaitingClientAccept && ns.serverAcceptFrame+300 < g.GameFrame() {
			ns.SendServerClose()
		}
	}
}

func (g *Streams) processPeerRoundTripReport_553432(peer handle, payload []byte) int {
	if len(payload) < 4 {
		return 0
	}
	pongReceivedMS := binary.LittleEndian.Uint32(payload[:4])
	timing := &g.peerRoundTrips[peer.i]
	roundTripMS := pongReceivedMS - timing.clientPingSentMS
	if roundTripMS == 0 || roundTripMS >= 1000 {
		return 0
	}
	sampleIndex := timing.nextSample
	timing.samplesMS[sampleIndex] = roundTripMS
	nextSample := (sampleIndex + 1) % uint32(len(timing.samplesMS))
	if nextSample == 0 {
		var sampleTotalMS uint32
		for _, sampleMS := range timing.samplesMS {
			sampleTotalMS += sampleMS
		}
		timing.averageMS = sampleTotalMS / uint32(len(timing.samplesMS))
	}
	timing.nextSample = nextSample
	return 0
}

func applyGameStreamByteMask_56FDD0(mask byte, payload []byte) {
	if len(payload) == 0 {
		return
	}
	for i := range payload {
		payload[i] ^= mask
	}
}

func (g *Streams) decodeDatagram(dst *bytes.Buffer, packet udpDatagram) int {
	if g.Xor {
		if ns := g.connByAddr(packet.from); ns != nil && ns.xorKey != 0 {
			applyGameStreamByteMask_56FDD0(ns.xorKey, packet.data)
		}
	}
	// GAME.EXE 00552070 advances the cosmetic RNG even with -drop 0.
	// The host bypasses both the draw and the signed threshold comparison.
	if !g.IsHost() && int32(g.PacketDropRand(1, 99)) < int32(g.PacketDrop) {
		return 0
	}
	dst.Write(packet.data)
	return len(packet.data)
}

// ExtensionDatagramMarker is the first little-endian word of a GameEx datagram.
const ExtensionDatagramMarker = 0xF13A

func isExtensionPacket(buf []byte) bool {
	return len(buf) >= 2 && binary.LittleEndian.Uint16(buf[:2]) == ExtensionDatagramMarker
}

func (g *Streams) handleExtensionPacket(pc net.PacketConn, buf []byte, src netip.AddrPort) bool {
	if !isExtensionPacket(buf) {
		return false
	}
	if g.OnExtPacket != nil {
		g.OnExtPacket(pc, buf, src)
	}
	return true
}

func (g *Streams) recvRaw(pc net.PacketConn, buf []byte) (int, netip.AddrPort, error) {
	n, src, err := readFrom(g.Debug, g.Log, pc, buf)
	if err != nil {
		return n, src, err
	}
	if g.handleExtensionPacket(pc, buf[:n], src) {
		return 0, src, nil
	}
	return n, src, nil
}

func (g *Streams) startJoinPingProbe_553942(out []byte, from netip.AddrPort) int {
	index := g.findFreeJoinPingProbe_553D10()
	if index < 0 {
		out[2] = byte(netmsg.MSG_SERVER_JOIN_OK)
		return 3
	}
	probe := &g.joinProbes[index]
	probe.active = true
	probe.nextSample = 0
	probe.lostSamples = 0
	probe.addr = from
	return probe.writeJoinPingPacket_552340(out, g.Now())
}

func (g *Streams) processJoinPong_553588(out []byte, packet []byte, from netip.AddrPort) int {
	if len(packet) < 8 {
		return 0
	}
	token := binary.LittleEndian.Uint32(packet[4:])
	dt := joinPingElapsed(g.Now(), token)
	index := g.findJoinPingProbeByAddr_553D30(from)
	if index < 0 {
		return 0
	}
	probe := &g.joinProbes[index]
	if packet[3] != probe.nextSample {
		return 0
	}
	probe.samples[probe.nextSample] = dt
	probe.nextSample++
	if int(probe.nextSample) >= len(probe.samples) {
		return 0
	}
	// GAME.EXE 00552DCB stages the sockaddr in the reply buffer.
	// The ping writer leaves its Windows AF_INET word in the header.
	binary.LittleEndian.PutUint16(out, 2)
	return probe.writeJoinPingPacket_552340(out, g.Now())
}

// GAME.EXE 0055359C subtracts two 32-bit millisecond timestamps.
func joinPingElapsed(now time.Duration, sentMillis uint32) time.Duration {
	return time.Duration(int32(uint32(now.Milliseconds())-sentMillis)) * time.Millisecond
}

func (g *Streams) sendJoinPingProbe_5522E0(ind2 int) (int, error) {
	probe := &g.joinProbes[ind2]
	var buf [8]byte
	n := probe.writeJoinPingPacket_552340(buf[:], g.Now())
	return g.lis.writeTo(buf[:n], probe.addr)
}

func (g *Streams) sendJoinOK_552380(ind2 int) (int, error) {
	var buf [3]byte
	buf[0] = 0
	buf[1] = 0
	buf[2] = byte(netmsg.MSG_SERVER_JOIN_OK)

	nx := &g.joinProbes[ind2]
	nx.active = false

	return g.lis.writeTo(buf[:3], nx.addr)
}

func (g *Streams) sendJoinError_5523E0(code noxnet.ConnectError, ind2 int) (int, error) {
	var buf [4]byte
	buf[0] = 0
	buf[1] = 0
	buf[2] = byte(netmsg.MSG_SERVER_ERROR)
	buf[3] = byte(code)

	nx := &g.joinProbes[ind2]
	nx.active = false

	return g.lis.writeTo(buf[:4], nx.addr)
}

// ProcessStats follows GAME.EXE 005521A0 for the pending join probes.
func (g *Streams) ProcessStats(min, max time.Duration) {
	start := g.Now()
	for i := range g.joinProbes {
		nx := &g.joinProbes[i]
		if !nx.active {
			continue
		}
		sampleIndex := nx.nextSample
		if int(sampleIndex) >= len(nx.samples) {
			if int(nx.lostSamples) > g.MaxPacketLoss {
				_, _ = g.sendJoinError_5523E0(noxnet.ErrHighPing, i)
				_, _ = g.sendJoinOK_552380(i)
				continue
			}
			cnt := 0
			var sum time.Duration
			for i := 0; i < 10; i++ {
				if nx.samples[i] > 0 {
					cnt++
					sum += nx.samples[i]
				}
			}
			// 00552261 divides whole milliseconds. A zero-millisecond
			// round on a local connection can leave no positive samples.
			var avg time.Duration
			if cnt != 0 {
				avg = time.Duration(sum.Milliseconds()/int64(cnt)) * time.Millisecond
			}
			if min != -1 && avg < min {
				_, _ = g.sendJoinError_5523E0(noxnet.ErrLowPing, i)
			}
			if max != -1 && avg > max {
				_, _ = g.sendJoinError_5523E0(noxnet.ErrHighPing, i)
			}
			_, _ = g.sendJoinOK_552380(i)
		} else {
			if joinPingElapsed(start, uint32(nx.lastPingSentAt.Milliseconds())) > 2*time.Second {
				nx.samples[sampleIndex] = -1
				nx.lostSamples++
				if int(nx.lostSamples) <= g.MaxPacketLoss {
					nx.nextSample++
					_, _ = g.sendJoinPingProbe_5522E0(i)
				} else {
					_, _ = g.sendJoinError_5523E0(noxnet.ErrHighPing, i)
				}
			}
		}
	}
}
