package opennox

import (
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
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
