package legacy

import (
	"bytes"
	"testing"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/server"
)

func TestNetSendSimpleObject4DF360UsesGameplayCoordinates(t *testing.T) {
	s := new(server.Server)
	old := GetServer
	t.Cleanup(func() { GetServer = old })
	GetServer = func() Server { return &netClientSendTestServer{srv: s} }

	obj := &server.Object{TypeInd: 0x4321, NetCode: 0x2345}
	for _, tc := range []struct {
		position types.Pointf
		want     [4]byte
	}{
		{types.Pointf{X: 1.75, Y: 2.75}, [4]byte{1, 0, 2, 0}},
		{types.Pointf{X: 31.9, Y: 127.51}, [4]byte{31, 0, 127, 0}},
		{types.Pointf{X: -1.75, Y: 2.75}, [4]byte{0xff, 0xff, 2, 0}},
	} {
		obj.WorldPosition = tc.position
		sent := 0
		s.NetSendPacketXxx = func(recipient int, packet []byte, related *server.Object, remove, sequence int) int {
			sent++
			want := append([]byte{0x2f, 0x45, 0x23, 0x21, 0x43}, tc.want[:]...)
			if recipient != 7 || !bytes.Equal(packet, want) || related != nil || remove != 1 || sequence != 1 {
				t.Fatalf("simple object at %v packet=%x, want %x through the sequenced sender", tc.position, packet, want)
			}
			return 17
		}
		Nox_xxx_netSendSimpleObject2_4DF360(7, obj)
		if sent != 1 {
			t.Fatalf("sent %d simple object packets, want 1", sent)
		}
	}
}
