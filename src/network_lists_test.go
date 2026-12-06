package opennox

import (
	"testing"

	"github.com/opennox/libs/strman"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/server"
)

func TestLocalClientReceiveAcceptsEmptyQueues(t *testing.T) {
	list := netlist.New()
	list.Init()
	t.Cleanup(list.Free)
	c := &Client{srv: &Server{Server: &server.Server{NetList: list}}}

	if got := c.nox_netlist_receiveCli_494E90(); got != 1 {
		t.Fatalf("local receive with empty queues = %d, want 1 so the host can draw", got)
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
}
