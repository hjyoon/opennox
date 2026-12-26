package opennox

import (
	"bytes"
	"encoding/binary"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestLocalClientReceiveAcceptsEmptyQueues(t *testing.T) {
	list := netlist.New()
	list.Init()
	t.Cleanup(list.Free)
	c := &Client{srv: &Server{Server: &server.Server{NetList: list}}}

	if got := c.receiveLocalHostPackets_494E90(); got != 1 {
		t.Fatalf("local receive with empty queues = %d, want 1 so the host can draw", got)
	}
	if c.guiFPS.receivedPacketsSinceDraw_6DE85A != 2 {
		t.Fatal("the empty queues did not both reach the datagram decoder")
	}
	if allocs := testing.AllocsPerRun(100, func() { c.receiveLocalHostPackets_494E90() }); allocs != 0 {
		t.Fatalf("local receive with empty queues allocated %.2f times per call", allocs)
	}
}

func localHostPacketTestClient(t *testing.T) *Client {
	t.Helper()
	list := netlist.New()
	list.Init()
	t.Cleanup(list.Free)
	srv := &Server{Server: &server.Server{NetList: list, NetStr: new(netstr.Streams)}}
	c := &Client{Client: &client.Client{}, srv: srv}
	oldServer, oldClient := noxServer, noxClient
	oldConnected := legacy.ClientConnectionWord_43C700()
	noxServer, noxClient = srv, c
	legacy.SwapClientConnectionWord_69B828(1)
	t.Cleanup(func() {
		noxServer, noxClient = oldServer, oldClient
		legacy.SwapClientConnectionWord_69B828(oldConnected)
	})
	return c
}

func TestLocalHostReceiveUsesOrdinaryDecodeResult494E90(t *testing.T) {
	const ind = server.HostPlayerIndex
	const rate = byte(netmsg.MSG_RATE_CHANGE)
	for _, tc := range []struct {
		name         string
		world        []byte
		messages     []byte
		wantRate     uint32
		wantResult   int
		wantDispatch bool
	}{
		{"world then ordinary", []byte{rate, 2}, []byte{rate, 3}, 3, 1, true},
		{"world decode fails", []byte{rate}, []byte{rate, 3}, 3, 1, true},
		{"ordinary decode fails", []byte{rate, 2}, []byte{rate}, 2, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := localHostPacketTestClient(t)
			c.setReceivedServerUpdateInterval_43C7A0(1)
			list := c.srv.NetList
			if !list.AddToMsgListSrv(ind, tc.world, nil) || !list.AddToMsgListCli(ind, netlist.Kind1, tc.messages) {
				t.Fatal("could not queue local host packets")
			}
			const envelopeOp, payloadOp = netmsg.MSG_SEQ_IMPORTANT, netmsg.MSG_CODE25
			envelope := []byte{byte(envelopeOp), 0, 0, 1, byte(payloadOp)}
			var timestamps clientDatagramTimestamps48EA70
			if used := c.decodeClientPacket_48EA70(ind, envelopeOp, envelope, &timestamps); used != len(envelope) {
				t.Fatalf("queued %d sequence bytes, want %d", used, len(envelope))
			}
			oldDecode := legacy.DecodeNativeClientPacket
			t.Cleanup(func() { legacy.DecodeNativeClientPacket = oldDecode })
			dispatched := false
			legacy.DecodeNativeClientPacket = func(op netmsg.Op, data []byte) int {
				if op != payloadOp || !bytes.Equal(data, envelope[4:]) || c.receivedServerUpdateInterval_43C790() != tc.wantRate {
					t.Fatalf("unexpected ordered delivery of %x at rate %d", data, c.receivedServerUpdateInterval_43C790())
				}
				dispatched = true
				return 1
			}
			if got := c.receiveLocalHostPackets_494E90(); got != tc.wantResult || dispatched != tc.wantDispatch {
				t.Fatalf("local receive = %d, dispatched = %t, want %d and %t", got, dispatched, tc.wantResult, tc.wantDispatch)
			}
			if rate := c.receivedServerUpdateInterval_43C790(); rate != tc.wantRate {
				t.Fatalf("received interval = %d, want %d", rate, tc.wantRate)
			}
		})
	}
}

func TestNestedLocalHostReceiveKeepsUnreadPackets494E90(t *testing.T) {
	const ind = server.HostPlayerIndex
	const rate = byte(netmsg.MSG_RATE_CHANGE)
	c := localHostPacketTestClient(t)
	list := c.srv.NetList
	// The callback represents a receiver that synchronously flushes another batch.
	const callbackOp = netmsg.MSG_CODE25
	outer := []byte{byte(callbackOp), rate, 2}
	if !list.AddToMsgListSrv(ind, outer, nil) {
		t.Fatal("could not queue the outer world batch")
	}
	oldDecode := legacy.DecodeNativeClientPacket
	t.Cleanup(func() { legacy.DecodeNativeClientPacket = oldDecode })
	legacy.DecodeNativeClientPacket = func(op netmsg.Op, data []byte) int {
		if op != callbackOp || cap(data) != len(data) || !bytes.Equal(data, outer) {
			t.Fatalf("unexpected callback packet %x", data)
		}
		if !list.AddToMsgListSrv(ind, []byte{rate, 3, rate, 4}, nil) {
			t.Fatal("could not queue the nested world batch")
		}
		if got := c.receiveLocalHostPackets_494E90(); got != 1 || c.receivedServerUpdateInterval_43C790() != 4 {
			t.Fatal("nested receive did not decode its own batch")
		}
		if !bytes.Equal(data, outer) {
			t.Fatalf("nested receive changed outer bytes to %x, want %x", data, outer)
		}
		return 1
	}
	if got := c.receiveLocalHostPackets_494E90(); got != 1 || c.receivedServerUpdateInterval_43C790() != 2 || c.receivingLocalHostPackets {
		t.Fatalf("outer receive = %d, rate = %d, active = %t", got, c.receivedServerUpdateInterval_43C790(), c.receivingLocalHostPackets)
	}
}

func TestLocalHostEmptyQueueRefreshesLastPacketFrame(t *testing.T) {
	if isDedicatedServer {
		t.Skip("a dedicated server has no local client")
	}
	replayRead := noxflags.GetEngine() & noxflags.EngineReplayRead
	noxflags.UnsetEngine(replayRead)
	t.Cleanup(func() { noxflags.SetEngine(replayRead) })

	s := &Server{Server: server.New(nil, nil, strman.New())}
	s.GameFlags.Flags_5D53A4 = noxflags.GameHost | noxflags.GameClient
	t.Cleanup(s.Server.Close)
	s.NetList.Init()
	t.Cleanup(s.NetList.Free)
	s.SetTickRate(30)
	s.SetFrame(s.SecToFrames(30) + 1)

	player := s.Players.ResetInd(server.HostPlayerIndex)
	player.StatusFlags = server.PlayerStatusMapReady
	if !s.playerConnectionTimedOut_4DECA1(player) {
		t.Fatal("fixture should start past the map-ready timeout")
	}
	s.receiveHostClientPackets_4DEB50()
	if player.LastPacketFrame != s.Frame() || s.playerConnectionTimedOut_4DECA1(player) {
		t.Fatalf("empty local queue left last packet frame at %d, want %d", player.LastPacketFrame, s.Frame())
	}
	if allocs := testing.AllocsPerRun(100, s.receiveHostClientPackets_4DEB50); allocs != 0 {
		t.Fatalf("local input with an empty queue allocated %.2f times per call", allocs)
	}
}

func TestHostInputAndReplayStayInTheirMatch(t *testing.T) {
	if isDedicatedServer {
		t.Skip("a dedicated server has no local client")
	}
	const localSlot, replaySlot, frame = server.HostPlayerIndex, 5, 42
	const localFlags = noxflags.GameHost | noxflags.GameClient
	oldServer, oldReplay, oldEngine := noxServer, replay, noxflags.GetEngine()
	t.Cleanup(func() {
		noxServer, replay = oldServer, oldReplay
		noxflags.ResetEngine()
		noxflags.SetEngine(oldEngine)
	})
	noxflags.UnsetEngine(noxflags.EngineReplayRead | noxflags.EngineReplayWrite)

	newMatch := func() *Server {
		match := &Server{Server: server.New(nil, nil, strman.New())}
		t.Cleanup(match.Server.Close)
		match.NetList.Init()
		t.Cleanup(match.NetList.Free)
		match.SetFrame(frame)
		match.Players.ResetInd(localSlot).Active = 1
		match.Players.ResetInd(replaySlot).Active = 1
		return match
	}
	active, other := newMatch(), newMatch()
	noxServer = active
	defer noxflags.BindGameFlagState(&active.GameFlags, &active.ServerRuleWords().Dirty_5D5360)()
	active.GameFlags.Flags_5D53A4, other.GameFlags.Flags_5D53A4 = localFlags, noxflags.GameHost

	keepalive := []byte{byte(netmsg.MSG_CODE37)}
	queueLocal := func(match *Server) {
		t.Helper()
		if !match.NetList.AddToMsgListCli(localSlot, netlist.Kind0, keepalive) {
			t.Fatal("could not queue local input")
		}
	}
	frameFor := func(match *Server, slot ntype.PlayerInd) uint32 {
		return match.Players.ByInd(slot).LastPacketFrame
	}
	queueLocal(other)
	other.receiveHostClientPackets_4DEB50()
	if got := other.NetList.CopyPacketsA(localSlot, netlist.Kind0); !bytes.Equal(got, keepalive) || frameFor(other, localSlot) != 0 {
		t.Errorf("headless match consumed local input %x or refreshed the host receive frame", got)
	}

	var written bytes.Buffer
	replay.recordingWriter = &written
	noxflags.SetEngine(noxflags.EngineReplayWrite)
	active.GameFlags.Flags_5D53A4, other.GameFlags.Flags_5D53A4 = noxflags.GameHost, localFlags
	queueLocal(other)
	other.receiveHostClientPackets_4DEB50()
	if frameFor(other, localSlot) != frame || frameFor(active, localSlot) != 0 {
		t.Error("live local input did not reach the player in the receiving match")
	}
	active.GameFlags.Flags_5D53A4 = localFlags
	queueLocal(other)
	other.receiveHostClientPackets_4DEB50()
	if written.Len() != 0 {
		t.Errorf("the secondary match added %x to the app recording", written.Bytes())
	}
	queueLocal(active)
	active.receiveHostClientPackets_4DEB50()
	want := binary.LittleEndian.AppendUint32(nil, frame)
	want = append(want, replayOpClientPacket, localSlot)
	want = binary.LittleEndian.AppendUint32(want, 1)
	want = append(want, keepalive...)
	if !bytes.Equal(written.Bytes(), want) {
		t.Errorf("app replay contains %x, want its own input %x", written.Bytes(), want)
	}

	noxflags.UnsetEngine(noxflags.EngineReplayWrite)
	noxflags.SetEngine(noxflags.EngineReplayRead)
	want[5] = replaySlot
	stream := bytes.NewReader(want)
	replay.playbackReader, replay.playbackHeaderReady = stream, false
	other.SetFrame(frame + 1)
	queueLocal(other)
	other.receiveHostClientPackets_4DEB50()
	if frameFor(other, localSlot) != frame+1 || frameFor(other, replaySlot) != 0 || stream.Len() != len(want) {
		t.Errorf("other match consumed app replay or skipped its live input, frames %d/%d, remaining %d",
			frameFor(other, localSlot), frameFor(other, replaySlot), stream.Len())
	}
	queueLocal(active)
	active.receiveHostClientPackets_4DEB50()
	if frameFor(active, replaySlot) != frame || stream.Len() != 0 || len(active.NetList.CopyPacketsA(localSlot, netlist.Kind0)) != 0 {
		t.Errorf("active replay did not apply its record and clear its local queue, frame %d, remaining %d",
			frameFor(active, replaySlot), stream.Len())
	}
}

type localInputReplayWriterFunc func([]byte) (int, error)

func (f localInputReplayWriterFunc) Write(data []byte) (int, error) {
	return f(data)
}

func TestNestedLocalHostInputPreservesOuterReplayPacket4DEB50(t *testing.T) {
	if isDedicatedServer {
		t.Skip("a dedicated server has no local client")
	}
	const ind = server.HostPlayerIndex
	gameFlags := noxflags.GameHost | noxflags.GameClient
	addedGame := gameFlags &^ noxflags.GetGame()
	noxflags.SetGame(gameFlags)
	engineFlags := noxflags.EngineReplayRead | noxflags.EngineReplayWrite
	oldEngine := noxflags.GetEngine() & engineFlags
	noxflags.UnsetEngine(noxflags.EngineReplayRead)
	noxflags.SetEngine(noxflags.EngineReplayWrite)
	oldWriter := replay.recordingWriter
	t.Cleanup(func() {
		replay.recordingWriter = oldWriter
		noxflags.UnsetGame(addedGame)
		noxflags.UnsetEngine(engineFlags)
		noxflags.SetEngine(oldEngine)
	})

	list := netlist.New()
	list.Init()
	t.Cleanup(list.Free)
	s := &Server{Server: &server.Server{NetList: list}}
	oldServer := noxServer
	noxServer = s
	t.Cleanup(func() { noxServer = oldServer })
	outer := []byte{byte(netmsg.MSG_NEED_TIMESTAMP)}
	nested := []byte{byte(netmsg.MSG_CODE37)}
	var writes [][]byte
	replay.recordingWriter = localInputReplayWriterFunc(func(data []byte) (int, error) {
		writes = append(writes, bytes.Clone(data))
		if len(writes) == 1 {
			if !list.AddToMsgListCli(ind, netlist.Kind0, nested) {
				t.Fatal("could not queue nested input")
			}
			s.receiveHostClientPackets_4DEB50()
		}
		return len(data), nil
	})
	if !list.AddToMsgListCli(ind, netlist.Kind0, outer) {
		t.Fatal("could not queue outer input")
	}
	s.receiveHostClientPackets_4DEB50()
	if len(writes) != 4 || !bytes.Equal(writes[2], nested) || !bytes.Equal(writes[3], outer) {
		t.Fatalf("nested receive changed the recorded input: %x", writes)
	}
}
