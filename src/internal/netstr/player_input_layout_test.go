package netstr

import (
	"net"
	"testing"
	"time"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/server/netlib"
)

func TestPlayerInputLayoutHandshake(t *testing.T) {
	for _, tc := range []struct {
		name         string
		client, host bool
		want         player.InputWireLayout
	}{
		{"both offer", true, true, player.InputWireOpenNox},
		{"stock client", false, true, player.InputWireWestwood},
		{"stock host", true, false, player.InputWireWestwood},
		{"stock exchange", false, false, player.InputWireWestwood},
	} {
		t.Run(tc.name, func(t *testing.T) {
			portProbe := connectedPingSocket(t)
			port := portProbe.LocalAddr().(*net.UDPAddr).Port
			if err := portProbe.Close(); err != nil {
				t.Fatal(err)
			}
			host := NewStreams(func() uint32 { return 1 })
			host.IsHost = func() bool { return true }
			host.GetMaxPlayers = func() int { return 4 }
			host.KeyRand = func(int, int) int { return 42 }
			accepted := make(chan player.InputWireLayout, 1)
			opt := &Options{
				Port:                port,
				Max:                 4,
				ExtendedPlayerInput: tc.host,
				OnReceive: func(id netlib.StreamID, packet []byte) int {
					if len(packet) != 0 && netmsg.Op(packet[0]) == netmsg.MSG_CLIENT_ACCEPT {
						select {
						case accepted <- host.ConnByPlayerInd(id.Player()).PlayerInputLayout():
						default:
						}
					}
					return len(packet)
				},
			}
			listener, err := host.Listen(opt)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = listener.Close() })
			stop, stopped := make(chan struct{}), make(chan struct{})
			go func() {
				defer close(stopped)
				ticker := time.NewTicker(time.Millisecond)
				defer ticker.Stop()
				for {
					select {
					case <-stop:
						return
					case <-ticker.C:
						host.Update()
						listener.RecvLoop(false)
					}
				}
			}()
			t.Cleanup(func() {
				close(stop)
				<-stopped
			})

			client, err := NewStreams(nil).NewClient(&Options{ExtendedPlayerInput: tc.client})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = client.Close() })
			if err := client.Dial("127.0.0.1", opt.Port, 0, &fakeOpts{Str: "join"}); err != nil {
				t.Fatal(err)
			}
			if got := client.PlayerInputLayout(); got != tc.want || client.xorKey != 42 {
				t.Fatalf("client selected layout %d and XOR key %d, want %d and 42", got, client.xorKey, tc.want)
			}
			select {
			case got := <-accepted:
				if got != tc.want {
					t.Fatalf("host selected layout %d, want %d", got, tc.want)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("host did not receive the ordinary client accept")
			}
		})
	}
}
