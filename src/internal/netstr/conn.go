package netstr

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net"
	"net/netip"
	"sync/atomic"
	"time"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server/netlib"
)

const (
	awaitingClientAccept byte = 1 // GAME.EXE 00551EC5 checks the pending state.
	clientAcceptComplete byte = 2 // GAME.EXE 00551F2D records MSG_CLIENT_ACCEPT.
	// A connect request may offer this exact trailer. Only a peer that offers
	// it receives a matching trailer on MSG_SERVER_ACCEPT.
	extendedPlayerInputTag = "ONI\x01"
)

func decodeMessage(packet []byte, dst netmsg.Message) bool {
	if _, err := dst.Decode(packet[3:]); err != nil {
		return false
	}
	return true
}

func encodeMessage(out []byte, m netmsg.Message) int {
	if m == nil {
		return 0
	}
	n, err := netmsg.Encode(out[2:], m)
	if err != nil {
		panic(err)
	}
	return 2 + n
}

type Conn struct {
	g        *Streams
	pc       net.PacketConn
	listener *Conn // Accepted peers borrow their listener's socket. GAME.EXE PE32 +0x14 holds its stream index.
	addr     netip.AddrPort
	id       int
	ind      int

	recv    bytes.Buffer
	udp     *udpReceiver
	udpSend *udpSender

	sendBuf   []byte
	sendWrite int

	max                  uint32
	openPeerCount        int           // GAME.EXE PE32 listener +0x54 includes pending handshakes.
	lastRoundTrip        time.Duration // PE32 connection +0x60 in milliseconds.
	speedProbeSequence   uint32        // PE32 connection +0x64, zero disables speed reports.
	speedProbeSentMS     uint32        // PE32 connection +0x68.
	seqRecv              int8
	sendPoll             Handler
	onReceive            Handler
	xorKey               byte
	handshakeState       byte   // PE32 connection +0x98, a DWORD in GAME.EXE.
	serverAcceptSequence byte   // PE32 connection +0x9C.
	serverAcceptFrame    uint32 // PE32 connection +0xA0.
	onJoin               JoinCheck
	checkPass            CheckPassFunc
	extendedPlayerInput  bool
	playerInputLayout    player.InputWireLayout

	pingSent     time.Duration
	pingSentAt   time.Time
	pingQueuedAt *atomic.Pointer[time.Time]
	pingPending  bool

	reliable *reliableSender
}

func (ns *Conn) String() string {
	if ns == nil {
		return "<nil>"
	}
	return fmt.Sprintf("Conn(ind: %d, id: %d, addr: %s)", ns.ind, ns.id, ns.addr.String())
}

func (ns *Conn) IsHost() bool {
	if ns == nil {
		return false
	}
	return ns.ind == 0
}

func (ns *Conn) PlayerInputLayout() player.InputWireLayout {
	return ns.playerInputLayout
}

func (ns *Conn) Player() ntype.PlayerInd {
	if ns == nil {
		return 0
	}
	return ntype.PlayerInd(ns.id - 1)
}

func (ns *Conn) Addr() netip.AddrPort {
	if ns == nil {
		return netip.AddrPort{}
	}
	return ns.addr
}

func (ns *Conn) setAddr(addr netip.AddrPort) {
	ns.addr = addr
}

func (ns *Conn) IP() netip.Addr {
	if ns == nil {
		return netip.Addr{}
	}
	return ns.addr.Addr()
}

func (ns *Conn) handle() handle {
	if ns == nil {
		return errHandle(-1)
	}
	return handle{ns.g, ns.id}
}

func (ns *Conn) isRegistered() bool {
	return ns != nil && ns.g.getForPacket(ns.ind).Get() == ns
}

func (ns *Conn) data2hdr() *[2]byte {
	if ns == nil {
		var v [2]byte
		return &v
	}
	return (*[2]byte)(ns.sendBuf[:2])
}

func (ns *Conn) callOnReceive(ns2 *Conn, buf []byte) int {
	if ns.onReceive == nil {
		return 0
	}
	return ns.onReceive(ns2, buf)
}

type streamTransferStats struct {
	pendingBytes_83637C     uint32
	lastSampleBytes_83657C  uint32
	lastSampleMillis_836780 uint64
}

func (s *streamTransferStats) drain(sender *udpSender) uint32 {
	sent := s.pendingBytes_83637C
	s.pendingBytes_83637C = 0
	if sender != nil {
		sent += sender.written.Swap(0)
	}
	return sent
}

func (ns *Conn) addTransferStats(n int) {
	ns.g.transfer[ns.ind].pendingBytes_83637C += uint32(n)
}

func (ns *Conn) TransferStats() uint32 {
	if ns == nil {
		return 0
	}
	return ns.g.transfer[ns.ind].drain(ns.udpSend)
}

// TransferSample_553ED0 reads the previous count until the stream slot is due
// for its next one-second sample. The original operates on slots even when a
// connection has been removed. GAME.EXE PE32 file offset 0x153ED0.
func (g *Streams) TransferSample_553ED0(index int) uint32 {
	sample := &g.transfer[index]
	now := uint64(g.Now().Milliseconds())
	if now < sample.lastSampleMillis_836780+1000 {
		return sample.lastSampleBytes_83657C
	}
	var sender *udpSender
	if connection := g.streams[index]; connection != nil {
		sender = connection.udpSend
	}
	sample.lastSampleMillis_836780 = now
	sample.lastSampleBytes_83657C = sample.drain(sender)
	return sample.lastSampleBytes_83657C
}

func (ns *Conn) reset() {
	if ns == nil {
		return
	}
	ns.recv.Reset()
	*ns = Conn{g: ns.g, ind: ns.ind, sendBuf: ns.sendBuf}
	ns.resetReliable()
}

func (ns *Conn) resetReliable() {
	ns.reliable = &reliableSender{write: ns.write}
}

func (ns *Conn) Close() error {
	ns.close(false)
	return nil
}

func (ns *Conn) close(sendNotice bool) {
	if !ns.isRegistered() {
		return
	}
	if ns.id == -1 {
		// GAME.EXE 00554615 walks the stream table in slot order before closing the listener.
		for _, peer := range ns.g.streams {
			if peer != nil && peer.listener == ns {
				peer.close(sendNotice)
			}
		}
	} else if sendNotice {
		ns.sendServerCloseNotice_554627()
	}
	if ns.listener != nil {
		ns.releaseClosedStream()
		return
	}
	sender := ns.udpSend
	if sender != nil {
		sender.cancel.Store(true)
		close(sender.queue)
	}
	if ns.pc != nil {
		if ns.g.Debug {
			ns.g.Log.Printf("closing connection: %d", ns.id)
		}
		if ns.udp != nil {
			close(ns.udp.stop)
		}
		_ = ns.pc.Close()
	}
	if sender != nil {
		<-sender.done
		ns.addTransferStats(int(sender.written.Load()))
	}
	ns.releaseClosedStream()
}

func (ns *Conn) releaseClosedStream() {
	if ns.listener != nil {
		// GAME.EXE 00554652 decrements the listening stream's count before releasing the peer.
		ns.listener.openPeerCount--
	}
	ns.reliable.Clear()
	ns.g.streams[ns.ind] = nil
	ns.reset()
}

func (ns *Conn) SendServerClose() {
	ns.close(true)
}

// sendServerCloseNotice_554627 flushes staged traffic before the close packet.
// GAME.EXE PE32 file offset 0x154627.
func (ns *Conn) sendServerCloseNotice_554627() {
	_ = ns.Flush()
	packet := [...]byte{byte(netmsg.MSG_SERVER_CLOSE)}
	_, _ = ns.SendUnreliable(packet[:], false)
	_ = ns.Flush()
}

func (ns *Conn) SendClientClose() {
	if !ns.isRegistered() {
		return
	}
	ns.drainQueuedWritesBeforeClose()
	_ = ns.FlushAndPoll()
	packet := [...]byte{byte(netmsg.MSG_CLIENT_CLOSE)}
	_, _ = ns.SendUnreliable(packet[:], false)
	_ = ns.FlushAndPoll()
	_ = ns.Close()
}

func (ns *Conn) drainQueuedWritesBeforeClose() {
	if sender := ns.udpSend; sender != nil {
		// Finish accepted writes in order and bound the wait on a stalled socket.
		_ = ns.pc.SetWriteDeadline(time.Now().Add(udpCloseWriteMax))
		close(sender.queue)
		<-sender.done
		ns.addTransferStats(int(sender.written.Load()))
		ns.udpSend = nil
	}
}

func (ns *Conn) processServerConnect_5539B1(out []byte, pid handle, p1 byte, from netip.AddrPort, offer []byte) int {
	if ns.g.IsHost() && ns.g.IsFlag4() {
		return 0
	}
	out[0] = 0
	out[1] = p1
	if ns.openPeerCount >= ns.g.GetMaxPlayers()-1 {
		out[2] = byte(codeErr2)
		return 3
	}
	if pid.i != -1 {
		ns.g.Log.Printf("pid must be set to -1 when joining: was %d (%s)\n", pid.i, from.String())
		// pid in the request must be -1 (0xff); fail if it's not
		out[2] = byte(codeErr2)
		return 3
	}
	// now, find free net struct index and use it as pid
	ind, ok := ns.g.getFreeIndexWithAddr(from)
	if !ok {
		if ind >= 0 {
			out[2] = byte(codeAlreadyJoined4) // already joined?
			return 3
		}
		// no free streams left
		out[2] = byte(codeErr2)
		return 3
	}
	ns2 := ns.g.newStreamAt(ind, ind, &Options{
		BufferSize: len(ns.sendBuf),
		OnJoin:     ns.onJoin,
		CheckPass:  ns.checkPass,
	})
	ns2.listener = ns
	ns.openPeerCount++

	hdr := ns2.data2hdr()
	hdr[0] = byte(ns.ind)
	if hdr[1] == p1 {
		hdr[1]++
	}
	ns2.pc = ns.pc
	ns2.sendPoll = ns.sendPoll
	ns2.onReceive = ns.onReceive

	ns.g.peerRoundTrips[ind] = peerRoundTripTiming{averageMS: 1}
	key := byte(ns.g.KeyRand(1, 255))
	if !ns.g.Xor {
		key = 0
	}
	ns2.xorKey = 0 // send this packet without xor encoding

	ns2.setAddr(from)

	out[0] = byte(netmsg.MSG_ACCEPTED)
	out[1] = p1
	out[2] = byte(netmsg.MSG_SERVER_ACCEPT)
	binary.LittleEndian.PutUint32(out[3:], uint32(ind))
	out[7] = key
	accept := out[:8]
	ns2.playerInputLayout = player.InputWireWestwood
	if ns.extendedPlayerInput && string(offer) == extendedPlayerInputTag {
		ns2.playerInputLayout = player.InputWireOpenNox
		accept = append(accept, extendedPlayerInputTag...)
	}
	seq, _ := ns2.SendReliable(accept)

	ns2.xorKey = key
	ns2.handshakeState = awaitingClientAccept
	ns2.serverAcceptSequence = byte(seq)
	ns2.serverAcceptFrame = ns.g.GameFrame()
	return 0
}

func (ns *Conn) processClientPing_553359(ns2 *Conn, out []byte, packetCur []byte, replied bool) int {
	if ns2 == nil {
		return 0
	}
	if len(packetCur) < 4 {
		return 0
	}
	pingSentMS := binary.LittleEndian.Uint32(packetCur[:4])

	out[0] = byte(code37)
	ns.callOnReceive(ns2, out[:1])

	ns.g.peerRoundTrips[ns2.ind].clientPingSentMS = pingSentMS
	if replied {
		return 0
	}
	return ns.encodePingReply(ns2, out, pingSentMS)
}

func (ns *Conn) encodePingReply(peer *Conn, out []byte, token uint32) int {
	hdr := ns.data2hdr()
	if ns.id == -1 {
		// The accepted connection stores the server stream ID and its
		// acknowledgement in the same header used by game packets.
		hdr = peer.data2hdr()
	}
	copy(out[:2], hdr[:])
	out[2] = byte(netmsg.MSG_CLIENT_PONG)
	binary.LittleEndian.PutUint32(out[3:], token)
	return 7
}

// SendLegacySpeedProbe_552F20 is an explicit diagnostic. The normal ping
// schedule uses SendClientPing_552E70 and never starts this measurement.
func (ns *Conn) SendLegacySpeedProbe_552F20() int {
	if !ns.isRegistered() {
		return -3
	}
	if ns.id != -1 {
		ns.sendSpeedProbe()
		return 0
	}
	for _, peer := range ns.g.streams {
		if peer != nil && peer.listener == ns {
			peer.sendSpeedProbe()
		}
	}
	return 0
}

func (ns *Conn) sendSpeedProbe() {
	ns.speedProbeSequence++
	ns.speedProbeSentMS = uint32(ns.g.networkClock / time.Millisecond)
	// 00552F94 passes a 256-byte payload. Only the opcode and sequence
	// have defined values in GAME.EXE. Keep the unused 251 bytes zero.
	var probe [256]byte
	probe[0] = byte(codeSpeedProbe)
	binary.LittleEndian.PutUint32(probe[1:], ns.speedProbeSequence)
	_, _ = ns.sendUnreliableNow(probe[:], udpSendOptions{})
}

func (ns *Conn) replyLegacySpeedProbe_5534A8(out, payload []byte) int {
	if len(payload) < 4 {
		return 0
	}
	out[0] = ns.data2hdr()[0]
	out[1] = 0
	out[2] = byte(codeSpeedProbeAck)
	copy(out[3:7], payload[:4])
	return 7
}

func (ns *Conn) processSpeedResponse_5534C5(ns2 *Conn, out []byte) int {
	if ns2 == nil || ns2.speedProbeSequence == 0 {
		return 0
	}
	// 005534DC subtracts two DWORDs, then compares the signed result.
	now := uint32(ns.g.networkClock / time.Millisecond)
	ms := int32(now - ns2.speedProbeSentMS - uint32(ns2.lastRoundTrip/time.Millisecond))
	speed := int32(-1)
	if ms >= 1 {
		speed = 256000 / ms
	}
	out[0] = byte(netmsg.MSG_SPEED)
	binary.LittleEndian.PutUint32(out[1:], uint32(speed))
	ns.callOnReceive(ns2, out[:5])
	return 0
}

func (ns *Conn) processClientPong_5533C1(ns2 *Conn, out []byte, packetCur []byte, arrived time.Time) int {
	if ns2 == nil || !ns2.pingPending || len(packetCur) < 4 ||
		binary.LittleEndian.Uint32(packetCur) != uint32(ns2.pingSent/time.Millisecond) {
		return 0
	}
	sentAt := ns2.pingSentAt
	if ns2.pingQueuedAt != nil {
		sent := ns2.pingQueuedAt.Load()
		if sent == nil {
			return 0
		}
		sentAt = *sent
		if arrived.IsZero() {
			arrived = time.Now()
		}
	}
	var dt time.Duration
	if arrived.IsZero() {
		dt = ns.g.Now() - ns2.pingSent
	} else {
		dt = arrived.Sub(sentAt)
	}
	if dt < 0 {
		return 0
	}
	received := ns2.pingSent + dt
	ns2.pingPending = false
	ns2.pingQueuedAt = nil
	ns2.lastRoundTrip = dt
	out[0] = byte(netmsg.MSG_PING)
	binary.LittleEndian.PutUint32(out[1:], uint32(dt/time.Millisecond))
	ns.callOnReceive(ns2, out[:5])

	out[0] = ns.data2hdr()[0]
	out[1] = ns2.data2hdr()[1]
	out[2] = byte(code9)
	binary.LittleEndian.PutUint32(out[3:], uint32(received/time.Millisecond))
	return 7
}

type JoinCheck func(request *noxnet.MsgServerTryJoin, atCapacity bool, hasAcceptedPeer func(ntype.PlayerInd) bool) netmsg.Message

func (ns *Conn) hasAcceptedPeer(playerIndex ntype.PlayerInd) bool {
	index := int(playerIndex) + 1
	if index <= 0 || index >= len(ns.g.streams) {
		return false
	}
	peer := ns.g.ConnByPlayerInd(playerIndex)
	return peer != nil && peer.listener == ns && peer.handshakeState == clientAcceptComplete
}

func (ns *Conn) processTryJoin(out []byte, packet []byte, sequence byte, from netip.AddrPort) int {
	var request noxnet.MsgServerTryJoin
	if !decodeMessage(packet, &request) {
		return 0 // TODO: send some error code
	}
	out[0] = 0
	out[1] = sequence

	atCapacity := ns.openPeerCount >= ns.g.GetMaxPlayers()-1
	if m := ns.onJoin(&request, atCapacity, ns.hasAcceptedPeer); m != nil {
		return encodeMessage(out, m)
	}
	return ns.g.startJoinPingProbe_553942(out, from)
}

// SendCode6 implements the netlib.SendStream method.
func (ns *Conn) SendCode6() int { return ns.SendClientPing_552E70() }

func (ns *Conn) SendClientPing_552E70() int {
	if ns == nil {
		return -3
	}
	var buf [5]byte
	buf[0] = byte(netmsg.MSG_CLIENT_PING)
	// The cached stream clock is refreshed on a different part of the game
	// frame. Start the probe when the datagram is sent.
	sent := ns.g.Now()
	binary.LittleEndian.PutUint32(buf[1:], uint32(sent/time.Millisecond))
	var opts udpSendOptions
	if ns.udpSend != nil {
		opts.pingSentAt = new(atomic.Pointer[time.Time])
	}
	sentAt := time.Now()
	if n, err := ns.sendUnreliableNow(buf[:], opts); err == nil && n == len(buf)+2 {
		ns.pingSent = sent
		ns.pingSentAt = sentAt
		ns.pingQueuedAt = opts.pingSentAt
		ns.pingPending = true
	}
	return 0
}

func (ns *Conn) handlePendingClientAccept_551EB0(peer *Conn, sequence byte, packet []byte) bool {
	if peer == nil || peer.handshakeState != awaitingClientAccept || peer.serverAcceptSequence > sequence {
		return false
	}
	if ns.openPeerCount > (ns.g.GetMaxPlayers() - 1) {
		peer.SendServerClose()
		return true
	}
	const acceptedPayloadOffset = 4
	if len(packet) > acceptedPayloadOffset && packet[acceptedPayloadOffset] == byte(netmsg.MSG_CLIENT_ACCEPT) {
		peer.handshakeState = clientAcceptComplete
		peer.serverAcceptSequence = 0xff
		peer.serverAcceptFrame = 0
		ns.callOnReceive(peer, packet[acceptedPayloadOffset:])
	}
	return true
}

func (ns *Conn) processLegacyStreamDatagram_553210(packet []byte, out []byte, datagram udpDatagram) int {
	if ns == nil {
		return 0
	}
	if len(packet) < 2 {
		return 0
	}
	pid := ns.g.getForPacket(int(int8(packet[0])))
	p1 := packet[1]
	packetCur := packet[2:]
	from := datagram.from

	pidb := pid // TODO: some of the functions assume it's different from pid, check what's wrong
	for len(packetCur) != 0 {
		op := packetCur[0]
		packetCur = packetCur[1:]
		if ns.g.Debug {
			ns.g.Log.Printf("processStreamOp: op=%d [%d]\n", op, len(packetCur))
		}
		switch netmsg.Op(op) {
		default:
			return 0
		case netmsg.MSG_SERVER_CONNECT:
			return ns.processServerConnect_5539B1(out, pidb, p1, from, packetCur)
		case netmsg.MSG_SERVER_ACCEPT:
			if len(packetCur) < 5 {
				return 0
			}
			ind := int(binary.LittleEndian.Uint32(packetCur[:4]))
			xor := packetCur[4]
			packetCur = packetCur[5:]

			ns.id = ind
			ns.data2hdr()[0] = byte(ind)
			ns.xorKey = xor
			if !ns.g.Responded && ns.extendedPlayerInput && ns.addr == from && string(packetCur) == extendedPlayerInputTag {
				ns.playerInputLayout = player.InputWireOpenNox
				packetCur = nil
			}
			ns.g.Responded = true
		case codeErr2:
			ns.id = -18
			ns.g.Responded = true
		case code3: // ack?
			ns.id = -12
			ns.g.Responded = true
		case codeAlreadyJoined4:
			ns.id = -13
			ns.g.Responded = true
		case codeSpeedProbe:
			return ns.replyLegacySpeedProbe_5534A8(out, packetCur)
		case netmsg.MSG_CLIENT_PING:
			return ns.processClientPing_553359(pid.Get(), out, packetCur, datagram.replied)
		case codeSpeedProbeAck:
			return ns.processSpeedResponse_5534C5(pid.Get(), out)
		case netmsg.MSG_CLIENT_PONG:
			return ns.processClientPong_5533C1(pid.Get(), out, packetCur, datagram.arrived)
		case code9:
			return ns.g.processPeerRoundTripReport_553432(pid, packetCur)
		case netmsg.MSG_CLIENT_CLOSE:
			return ns.processClientCloseBranch_553BE3(pid.Get(), out)
		case netmsg.MSG_SERVER_CLOSE:
			ns7 := pid.Get()
			if ns7 == nil {
				return 0
			}
			out[0] = byte(netmsg.MSG_SERVER_CLOSE_ACK)
			ns.callOnReceive(ns7, out[:1])
			ns.Close()
			return 0
		case netmsg.MSG_SERVER_TRY_JOIN:
			return ns.processTryJoin(out, packet, p1, from)
		case netmsg.MSG_SERVER_PASSWORD:
			return ns.processCheckPass(out, packet, p1, from)
		case netmsg.MSG_SERVER_PONG:
			return ns.g.processJoinPong_553588(out, packet, from)
		case netmsg.MSG_ACCEPTED:
			if len(packetCur) < 1 {
				return 0
			}
			seq := packetCur[0]
			packetCur = packetCur[1:]

			ns8 := pidb.Get()
			if ns8 == nil {
				return 0
			}
			ns.g.Log.Printf("MSG_ACCEPTED: 0x%x 0x%x\n", seq, ns8.seqRecv)
			if seq != byte(ns8.seqRecv) {
				ns9 := pid.Get()
				ns9.reliable.SetCurrent(seq)
				ns8.seqRecv = int8(seq)
				out[0] = byte(code38)
				out[1] = seq
				ns.callOnReceive(ns9, out[:2])
			}
		}
	}
	return 0
}

func (ns *Conn) processClientCloseBranch_553BE3(ns2 *Conn, out []byte) int {
	if ns2 == nil || ns2.handshakeState == awaitingClientAccept {
		return 0
	}
	out[0] = byte(netmsg.MSG_CLIENT_CLOSE_ACK)
	ns.callOnReceive(ns2, out[:1])

	// GAME.EXE 00553C1A resets the receiving stream's RTT record.
	ns.g.peerRoundTrips[ns.ind] = peerRoundTripTiming{}

	ns2.SendServerClose()
	return 0
}

type CheckPassFunc func(password noxnet.LobbyPassword) netmsg.Message

func (ns *Conn) processCheckPass(out []byte, packet []byte, sequence byte, from netip.AddrPort) int {
	var password noxnet.LobbyPassword
	if !decodeMessage(packet, &password) {
		return 0 // TODO: send some error code
	}
	out[0] = 0
	out[1] = sequence
	if m := ns.checkPass(password); m != nil {
		return encodeMessage(out, m)
	}
	return ns.g.startJoinPingProbe_553942(out, from)
}

const (
	RecvCanRead = netlib.RecvCanRead
	RecvNoHooks = netlib.RecvNoHooks
	RecvJustOne = netlib.RecvJustOne
)

type RecvFlags = netlib.RecvFlags

func (ns *Conn) RecvLoop(noHooks bool) int {
	flags := RecvCanRead
	if noHooks {
		flags |= RecvNoHooks
	}
	return ns.recvLoop(flags)
}
func (ns *Conn) recvLoop(flags RecvFlags) int {
	if ns == nil {
		return -3
	}

	var tmp [256]byte
	poll := flags.Has(RecvCanRead)
	once := !poll || flags.Has(RecvJustOne)
	inJoin := true
	n := -1
	for {
		datagram, ok, err := ns.readDatagram(poll)
		if err != nil {
			return -1
		}
		if !ok {
			return n
		}
		src := datagram.from
		n = ns.g.decodeDatagram(&ns.recv, datagram)
		if n <= 2 { // empty payload
			ns.recv.Reset()
			if once {
				return n
			}
			continue
		}
		hdr := ns.recv.Bytes()[:3]
		encodedStreamID := hdr[0]
		h2 := ns.g.getForPacket(int(encodedStreamID & maskID))
		seq := hdr[1]
		op := netmsg.Op(hdr[2])
		if ns.g.Debug {
			ns.g.Log.Printf("servNetInitialPackets: op=%d (%s)\n", int(op), op.String())
		}
		dst := ns
		if op == netmsg.MSG_SERVER_DISCOVER {
			// Discover packets are not a part of the protocol, they are filtered out
			// and handled separately. Responses are written directly to underlying conn.
			n = ns.g.OnDiscover(ns.recv.Bytes(), tmp[:])
			if n > 0 {
				n, _ = ns.writeToRaw(tmp[:n], src)
			}
			goto continueX
		}
		if op >= netmsg.MSG_SERVER_TRY_JOIN && op <= netmsg.MSG_SERVER_JOIN_OK {
			inJoin = true
		} else {
			if encodedStreamID == anyID {
				if !inJoin {
					goto continueX
				}
			} else {
				inJoin = false
				if !ns.g.hasConnWithIndAndAddr(h2, src) {
					goto continueX
				}
				inJoin = true
			}
			if ns.id == -1 {
				dst = h2.Get()
			}
			if encodedStreamID&reliableFlag == 0 {
				if dst == nil {
					goto continueX
				}
				if seq != byte(dst.seqRecv) {
					ns9 := h2.Get()
					ns9.reliable.SetCurrent(seq)
					dst.seqRecv = int8(seq)
					handledPendingAccept := ns.handlePendingClientAccept_551EB0(ns9, seq, ns.recv.Bytes())
					tmp[0] = byte(code38)
					tmp[1] = byte(dst.seqRecv)
					ns.callOnReceive(ns9, tmp[:2])
					if handledPendingAccept {
						goto continueX
					}
				}
			} else if encodedStreamID == anyID {
				if op == 0 {
					n = ns.processLegacyStreamDatagram_553210(ns.recv.Bytes(), tmp[:], datagram)
					if n > 0 {
						n, _ = ns.writeTo(tmp[:n], src)
					}
					goto continueX
				}
			} else {
				data := ns.recv.Bytes()
				data[0] &= maskID // TODO: fails without this
				h2 = ns.g.getForPacket(int(data[0]))
				if dst == nil {
					goto continueX
				}
				hdr2 := dst.data2hdr()
				if hdr2[1] != seq {
					goto continueX
				}
				hdr2[1]++
				if ns.handlePendingClientAccept_551EB0(h2.Get(), seq, ns.recv.Bytes()) {
					goto continueX
				}
			}
		}
		if op < netmsg.MSG_CLIENT_ACCEPT {
			n = ns.processLegacyStreamDatagram_553210(ns.recv.Bytes(), tmp[:], datagram)
			if n > 0 {
				n, _ = ns.writeTo(tmp[:n], src)
			}
		} else {
			if dst != nil && !flags.Has(RecvNoHooks) {
				ns.callOnReceive(h2.Get(), ns.recv.Bytes()[2:n])
			}
		}
	continueX:
		ns.recv.Reset()
		if once {
			return n
		}
	}
	// unreachable
}

func (ns *Conn) SendSelfRaw(buf []byte) int {
	if ns == nil {
		return 0
	}
	n, _ := ns.writeToRaw(buf, ns.addr)
	return n
}

func (ns *Conn) writeToRaw(buf []byte, addr netip.AddrPort) (int, error) {
	return ns.writeEncoded(buf, addr, udpSendOptions{})
}

func (ns *Conn) writeEncoded(buf []byte, addr netip.AddrPort, opts udpSendOptions) (int, error) {
	if ns == nil || len(buf) == 0 {
		return 0, nil
	}
	if sender := ns.udpSend; sender != nil {
		return sender.enqueue(buf, addr, opts)
	}
	n, err := writeTo(ns.g.Debug, ns.g.Log, ns.pc, buf, addr)
	if err == nil && opts.countBytes {
		ns.addTransferStats(n)
	}
	return n, err
}

func (ns *Conn) write(buf []byte) (int, error) {
	return ns.writeTo(buf, ns.addr)
}

func (ns *Conn) writeTo(buf []byte, addr netip.AddrPort) (int, error) {
	return ns.writeDatagram(buf, addr, udpSendOptions{})
}

func (ns *Conn) writeDatagram(buf []byte, addr netip.AddrPort, opts udpSendOptions) (int, error) {
	if ns == nil || len(buf) == 0 {
		return 0, nil
	}
	ns2 := ns.g.connByAddr(addr)
	if ns2 == nil || ns2.xorKey == 0 {
		return ns.writeEncoded(buf, addr, opts)
	}
	dst := ns.g.sendXorBuf[:len(buf)]
	if ns.g.Xor {
		netCryptDst(ns2.xorKey, buf, dst)
	} else {
		copy(dst, buf)
	}
	return ns.writeEncoded(dst, ns2.addr, opts)
}

func netCryptDst(key byte, src, dst []byte) {
	if len(src) == 0 || len(dst) == 0 {
		return
	}
	for i := range src {
		dst[i] = key ^ src[i]
	}
}
