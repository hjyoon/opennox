package opennox

import (
	"bytes"
	"context"
	"net"
	"testing"
	"time"

	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/player"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestGameListenersReadTheirOwnAdmissionSettings553607(t *testing.T) {
	oldWorld, oldFlags := noxServer, noxflags.GetGame()
	playerLimit := memmap.PtrInt32(0x5D4594, 0x5D531C-0x5D4594)
	oldLimit := *playerLimit
	t.Cleanup(func() {
		noxServer, *playerLimit = oldWorld, oldLimit
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
	})
	*playerLimit = 4
	noxflags.ResetGame()
	noxflags.SetGame(noxflags.GameHost)

	// Keep all listener and peer traffic local.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	open := func(flags server.ServerFlags, password uint16) *Server {
		t.Helper()
		world := &Server{Server: server.New(nil, nil, nil)}
		t.Cleanup(world.Server.Close)
		settings := world.PublishedSettings_62F0D0()
		settings.ResetPublishedDefaults_416519()
		settings.AccessFlags = flags
		settings.JoinPassword[0] = password
		world.NetStr.GetMaxPlayers = world.getServerMaxPlayers
		world.NetStr.Xor = false
		probe, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero})
		if err != nil {
			t.Fatal(err)
		}
		port := probe.LocalAddr().(*net.UDPAddr).Port
		if err := probe.Close(); err != nil {
			t.Fatal(err)
		}
		if err := world.openGameListener_4DEBC0(ctx, port); err != nil {
			t.Fatal(err)
		}
		return world
	}
	first := open(server.ServerNoWizard, 'a')
	second := open(server.ServerPrivate, 'b')
	peer, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = peer.Close() })

	expectReply := func(t *testing.T, target, active *Server, request, expect netmsg.Message) {
		t.Helper()
		noxServer = active
		const sequence = 0x36
		packet, err := netmsg.Append([]byte{0xff, sequence}, request)
		if err != nil {
			t.Fatal(err)
		}
		want, err := netmsg.Append([]byte{0, sequence}, expect)
		if err != nil {
			t.Fatal(err)
		}
		endpoint := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: target.ServerPort()}
		if _, err := peer.WriteToUDP(packet, endpoint); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(time.Second)
		for target.NetStr.Host().RecvLoop(false) < 0 {
			if time.Now().After(deadline) {
				t.Fatal("listener did not receive the request")
			}
			time.Sleep(time.Millisecond)
		}
		if err := peer.SetReadDeadline(deadline); err != nil {
			t.Fatal(err)
		}
		var reply [32]byte
		n, from, err := peer.ReadFromUDP(reply[:])
		if err != nil || from.Port != endpoint.Port || !from.IP.IsLoopback() || !bytes.Equal(reply[:n], want) {
			t.Fatalf("reply from %v = %x (%v), want %x", from, reply[:n], err, want)
		}
	}
	join := &noxnet.MsgServerTryJoin{
		PlayerName: "Local wizard", PlayerClass: byte(player.Wizard), Version: uint32(NOX_CLIENT_VERS_CODE),
	}
	// Each listener must use its own rules even when the other world is active.
	for _, tt := range []struct {
		name            string
		target, active  *Server
		request, expect netmsg.Message
	}{
		{"first join", first, second, join, &noxnet.MsgServerError{Err: noxnet.ErrIllegalClass}},
		{"second join", second, first, join, &noxnet.MsgPasswordRequired{}},
		{"second password", second, first, &noxnet.MsgServerPass{Pass: "b"}, &noxnet.MsgJoinOK{}},
		{"other room password", second, first, &noxnet.MsgServerPass{Pass: "a"}, &noxnet.MsgServerError{Err: noxnet.ErrWrongPassword}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			expectReply(t, tt.target, tt.active, tt.request, tt.expect)
		})
	}

	t.Run("private chat counts", func(t *testing.T) {
		oldIndex := legacy.ActiveGameSettingsIndex_416580()
		liveRules := gameSettingsRecord_416590(server.GameSettingsLiveRecordIndex)
		oldGameRules := liveRules.GameFlags
		t.Cleanup(func() {
			legacy.SetActiveGameSettingsIndex_62F17C(oldIndex)
			liveRules.GameFlags = oldGameRules
		})
		legacy.SetActiveGameSettingsIndex_62F17C(server.GameSettingsLiveRecordIndex)
		liveRules.GameFlags = uint16(noxflags.GameModeChat | noxflags.GameClanLadder)
		// Create the team with the cooperative flag to suppress the announcement.
		noxflags.SetGame(noxflags.GameModeCoopTeam)
		team := first.Teams.Create(1)
		noxflags.UnsetGame(noxflags.GameModeCoopTeam)
		noxflags.SetGame(noxflags.GameModeChat | noxflags.GameClanLadder)
		team.SetPrivateTeamID(9)
		observer := second.Players.ResetInd(0)
		observer.Active, observer.StatusFlags = 1, server.PlayerStatusObserver
		for _, world := range []*Server{first, second} {
			settings := world.PublishedSettings_62F0D0()
			settings.AccessFlags = 0
			settings.PrivateTeamLimit, settings.PrivateObserverLimit = 1, 1
		}
		expectReply(t, first, second, join, &noxnet.MsgJoinOK{})
		expectReply(t, second, first, join, &noxnet.MsgServerError{Err: noxnet.ErrFull})
		withTeam := *join
		withTeam.PrivateTeamID = 4
		expectReply(t, second, first, &withTeam, &noxnet.MsgJoinOK{})
	})
}
