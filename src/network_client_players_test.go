package opennox

import (
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestClientNewPlayerScoreWords491D3C(t *testing.T) {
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
	c := &Client{Client: &client.Client{Server: world.Server}, srv: world}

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
			player := world.Players.ByNetCode_417040(netCode)
			if player == nil {
				t.Fatal("announcement did not create the player record")
			}
			if player.Score != score || player.DeathCount != deaths {
				t.Fatalf("received score %d and death count %d, want %d and %d", player.Score, player.DeathCount, score, deaths)
			}
		}
	}
}
