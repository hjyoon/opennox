package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func TestClientDialogAndDeparturePacketWidths48EA70(t *testing.T) {
	connected := memmap.PtrUint32(0x5D4594, clientConnectedFlagOffset_69B828)
	previousConnected := *connected
	*connected = 0
	t.Cleanup(func() { *connected = previousConnected })
	c := &Client{Client: new(client.Client)}

	dialog := byte(netmsg.MSG_DIALOG)
	depart := byte(netmsg.MSG_PLAYER_QUIT)
	open := make([]byte, 136)
	open[0], open[1], open[135] = dialog, 3, 0xa5
	for _, tc := range []struct {
		name   string
		packet []byte
		width  int
	}{
		{"short dialog", []byte{dialog}, -1},
		{"short dialog open", open[:134], -1},
		{"dialog open with following byte", open, 135},
		{"dialog close with following byte", []byte{dialog, 4, 0xa5}, 2},
		{"unsupported dialog subtype", []byte{dialog, 0xff}, -1},
		{"short departure", []byte{depart, 1}, -1},
		{"departure with following byte", []byte{depart, 1, 0, 0xa5}, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var timestamps clientDatagramTimestamps48EA70
			got := c.decodeClientPacket_48EA70(0, netmsg.Op(tc.packet[0]), tc.packet, &timestamps)
			if got != tc.width {
				t.Fatalf("consumed %d bytes, want %d", got, tc.width)
			}
		})
	}
}

func TestClientDepartureClearsActiveSlot491F39(t *testing.T) {
	world := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(world.Server.Close)
	connected := memmap.PtrUint32(0x5D4594, clientConnectedFlagOffset_69B828)
	oldServer, oldFlags := noxServer, noxflags.GetGame()
	oldConnected, oldPlayState := *connected, nox_game_playState_811372
	t.Cleanup(func() {
		noxServer = oldServer
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		*connected, nox_game_playState_811372 = oldConnected, oldPlayState
	})
	noxServer = world
	noxflags.SetGame(noxflags.GameHost)
	*connected, nox_game_playState_811372 = 1, 0
	c := &Client{Client: &client.Client{Server: world.Server}, srv: world}

	player := world.Players.ResetInd(0)
	player.NetCodeVal = 0x1234
	active := (*uint32)(unsafe.Pointer(&player.Active))
	packet := []byte{byte(netmsg.MSG_PLAYER_QUIT), 0x34, 0x12}
	for _, word := range []uint32{1, 0x100, 0x01000001, 0x80000000} {
		*active = word
		var timestamps clientDatagramTimestamps48EA70
		if got := c.decodeClientPacket_48EA70(0, netmsg.MSG_PLAYER_QUIT, packet, &timestamps); got != len(packet) {
			t.Fatalf("departure consumed %d bytes, want %d", got, len(packet))
		}
		if *active != 0 || world.Players.ByID(int(player.NetCodeVal)) != nil {
			t.Fatalf("departed player is still active, slot word %#08x became %#08x", word, *active)
		}
	}
}
