package opennox

import (
	"bytes"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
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
	oldInterval := receivedServerUpdateInterval_43C790()
	oldConnected := legacy.ClientConnectionWord_43C700()
	noxServer, noxClient = srv, c
	legacy.SwapClientConnectionWord_69B828(1)
	t.Cleanup(func() {
		noxServer, noxClient = oldServer, oldClient
		legacy.SwapClientConnectionWord_69B828(oldConnected)
		setReceivedServerUpdateInterval_43C7A0(oldInterval)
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
			setReceivedServerUpdateInterval_43C7A0(1)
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
				if op != payloadOp || !bytes.Equal(data, envelope[4:]) || receivedServerUpdateInterval_43C790() != tc.wantRate {
					t.Fatalf("unexpected ordered delivery of %x at rate %d", data, receivedServerUpdateInterval_43C790())
				}
				dispatched = true
				return 1
			}
			if got := c.receiveLocalHostPackets_494E90(); got != tc.wantResult || dispatched != tc.wantDispatch {
				t.Fatalf("local receive = %d, dispatched = %t, want %d and %t", got, dispatched, tc.wantResult, tc.wantDispatch)
			}
			if rate := receivedServerUpdateInterval_43C790(); rate != tc.wantRate {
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
		if got := c.receiveLocalHostPackets_494E90(); got != 1 || receivedServerUpdateInterval_43C790() != 4 {
			t.Fatal("nested receive did not decode its own batch")
		}
		if !bytes.Equal(data, outer) {
			t.Fatalf("nested receive changed outer bytes to %x, want %x", data, outer)
		}
		return 1
	}
	if got := c.receiveLocalHostPackets_494E90(); got != 1 || receivedServerUpdateInterval_43C790() != 2 || c.receivingLocalHostPackets {
		t.Fatalf("outer receive = %d, rate = %d, active = %t", got, receivedServerUpdateInterval_43C790(), c.receivingLocalHostPackets)
	}
}

func TestLocalHostEmptyQueueRefreshesLastPacketFrame(t *testing.T) {
	if isDedicatedServer {
		t.Skip("a dedicated server has no local client")
	}
	hostFlags := noxflags.GameHost | noxflags.GameClient
	addedFlags := hostFlags &^ noxflags.GetGame()
	noxflags.SetGame(addedFlags)
	t.Cleanup(func() { noxflags.UnsetGame(addedFlags) })
	replayRead := noxflags.GetEngine() & noxflags.EngineReplayRead
	noxflags.UnsetEngine(replayRead)
	t.Cleanup(func() { noxflags.SetEngine(replayRead) })

	s := &Server{Server: server.New(nil, nil, strman.New())}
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
