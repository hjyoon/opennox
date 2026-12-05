package opennox

import (
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestClientDatagramStopsOnUnusableTimestamp48EA70(t *testing.T) {
	previousHostFlag := noxflags.GetGame() & noxflags.GameHost
	noxflags.UnsetGame(noxflags.GameHost)
	t.Cleanup(func() { noxflags.SetGame(previousHostFlag) })

	previousPlayer := getCurPlayer()
	t.Cleanup(func() { setCurPlayer(previousPlayer) })
	world := &Server{Server: &server.Server{NetStr: new(netstr.Streams)}}
	previousServer := noxServer
	noxServer = world
	t.Cleanup(func() { noxServer = previousServer })
	connected := memmap.PtrUint32(0x5D4594, clientConnectedFlagOffset_69B828)
	rejected := memmap.PtrUint32(0x85B3FC, rejectedServerTimestampCountOffset_85B474)
	previousConnected, previousRejected := *connected, *rejected
	previousGapCount := noxPerfmon.serverFrameGapCount_853BA8
	previousInterval := receivedServerUpdateInterval_43C790()
	previousClock := legacy.PlatformTicks
	t.Cleanup(func() {
		*connected, *rejected = previousConnected, previousRejected
		noxPerfmon.serverFrameGapCount_853BA8 = previousGapCount
		setReceivedServerUpdateInterval_43C7A0(previousInterval)
		legacy.PlatformTicks = previousClock
	})
	*connected = 1
	legacy.PlatformTicks = func() uint64 {
		t.Error("an unusable timestamp recorded an arrival sample")
		return 0
	}

	for _, tt := range []struct {
		name         string
		shortFrame   byte
		playerStatus uint32
		wantGapCount int
		wantRejected uint32
	}{
		{"older frame", 99, 0, 4, 8},
		{"waiting for full timestamp", 101, server.PlayerStatusFullTimestampPending, 5, 7},
	} {
		t.Run(tt.name, func(t *testing.T) {
			world.SetFrame(100)
			c := &Client{Client: new(client.Client), srv: world, lastAppliedServerTimestamp_6F9834: 100}
			setCurPlayer(&server.Player{StatusFlags: tt.playerStatus})
			noxPerfmon.serverFrameGapCount_853BA8 = 5
			*rejected = 7
			setReceivedServerUpdateInterval_43C7A0(2)
			rateChange := []byte{byte(netmsg.MSG_RATE_CHANGE), 4}
			datagram := append([]byte{byte(netmsg.MSG_TIMESTAMP), tt.shortFrame, 0}, rateChange...)

			if result := c.receiveClientDatagram_48EA70(server.HostPlayerIndex, datagram); result != 1 {
				t.Fatalf("datagram result = %d, want 1", result)
			}
			if frame := world.Frame(); frame != 100 || c.lastAppliedServerTimestamp_6F9834 != 100 {
				t.Fatalf("unused timestamp changed frames to %d, %d", frame, c.lastAppliedServerTimestamp_6F9834)
			}
			if interval := receivedServerUpdateInterval_43C790(); interval != 2 {
				t.Fatalf("remainder of stopped datagram changed the interval to %d", interval)
			}
			if gaps := noxPerfmon.serverFrameGapCount_853BA8; gaps != tt.wantGapCount || *rejected != tt.wantRejected {
				t.Fatalf("gaps, rejected = %d, %d, want %d, %d", gaps, *rejected, tt.wantGapCount, tt.wantRejected)
			}
			if result := c.receiveClientDatagram_48EA70(server.HostPlayerIndex, rateChange); result != 1 || receivedServerUpdateInterval_43C790() != 4 {
				t.Fatalf("next datagram was not applied: result = %d, interval = %d", result, receivedServerUpdateInterval_43C790())
			}
		})
	}
}
