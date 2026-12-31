package opennox

import (
	"encoding/binary"
	"slices"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func newRemotePlayerAnnouncementClient(t *testing.T) *Client {
	t.Helper()
	world := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(world.Server.Close)
	oldFlags, oldPlayState := noxflags.GetGame(), nox_game_playState_811372
	oldInternet, oldPlayerCode := legacy.InternetGameFlag_85B7B0(), legacy.ClientPlayerNetCode()
	t.Cleanup(func() {
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		nox_game_playState_811372 = oldPlayState
		legacy.SetInternetGameFlag_85B7B0(oldInternet)
		legacy.ClientSetPlayerNetCode(oldPlayerCode)
	})
	noxflags.ResetGame()
	nox_game_playState_811372 = 0
	legacy.SetInternetGameFlag_85B7B0(0)
	legacy.ClientSetPlayerNetCode(0)
	return &Client{Client: &client.Client{Server: world.Server}, srv: world}
}

func TestClientNewPlayerScoreWords491D3C(t *testing.T) {
	c := newRemotePlayerAnnouncementClient(t)
	const netCode = 0x1234
	sender := server.Player{NetCodeVal: 0x8000 | netCode}
	var packet [server.NewPlayerPacketSize]byte
	for _, score := range []int32{-32768, -1, 0, 32767} {
		for _, deaths := range []uint32{0, 1, 0x7ffe, 0x7fff, 0x8000, 0x8001, 0xffff} {
			sender.Score, sender.DeathCount = score, deaths
			sender.EncodeNewPlayerPacket(packet[:])
			var timestamps clientDatagramTimestamps48EA70
			if got := c.decodeClientPacket_48EA70(0, netmsg.MSG_NEW_PLAYER, packet[:], &timestamps); got != len(packet) {
				t.Fatalf("announcement consumed %d bytes, want %d", got, len(packet))
			}
			player := c.srv.Players.ByNetCode_417040(netCode)
			if player == nil {
				t.Fatal("announcement did not create the player record")
			}
			if player.Score != score || player.DeathCount != deaths {
				t.Fatalf("received score %d and death count %d, want %d and %d", player.Score, player.DeathCount, score, deaths)
			}
		}
	}
}

func TestClientNewPlayerRefreshesWestwoodAccount(t *testing.T) {
	c := newRemotePlayerAnnouncementClient(t)
	sender := server.Player{NetCodeVal: 0x1234}
	var packet [server.NewPlayerPacketSize]byte
	var timestamps clientDatagramTimestamps48EA70
	for _, name := range []string{"probe00ff", "Alice", "Bob", ""} {
		sender.SetWOLLoginName(name)
		sender.EncodeNewPlayerPacket(packet[:])
		if n := c.decodeClientPacket_48EA70(0, netmsg.MSG_NEW_PLAYER, packet[:], &timestamps); n != len(packet) {
			t.Fatalf("%q: announcement consumed %d bytes", name, n)
		}
		player := c.srv.Players.ByNetCode_417040(sender.NetCodeVal)
		if player == nil || player.WOLLoginName() != name {
			t.Fatalf("announcement did not set account %q", name)
		}
	}
}

func TestClientNewPlayerPreservesNameWords491D3C(t *testing.T) {
	c := newRemotePlayerAnnouncementClient(t)
	const netCode = 0x1234
	sender := server.Player{NetCodeVal: netCode}
	sender.Info().SetNameSuff(" 2")
	var packet [server.NewPlayerPacketSize]byte
	sender.EncodeNewPlayerPacket(packet[:])
	binary.LittleEndian.PutUint16(packet[server.NewPlayerInfoOffset:], 0xd800)

	var timestamps clientDatagramTimestamps48EA70
	if got := c.decodeClientPacket_48EA70(0, netmsg.MSG_NEW_PLAYER, packet[:], &timestamps); got != len(packet) {
		t.Fatalf("announcement consumed %d bytes, want %d", got, len(packet))
	}
	player := c.srv.Players.ByNetCode_417040(netCode)
	if player == nil {
		t.Fatal("announcement did not create the player record")
	}
	want := []uint16{0xd800, ' ', '2', 0}
	if got := player.NameFinal[:len(want)]; !slices.Equal(got, want) {
		t.Fatalf("display name units are %04x, want %04x", got, want)
	}
}
