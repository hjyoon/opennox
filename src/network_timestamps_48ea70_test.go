package opennox

import (
	"math"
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
	previousConnected, previousRejected := *connected, noxPerfmon.rejectedServerTimestamps_85B474
	previousGapCount := noxPerfmon.serverFrameGapCount_853BA8
	previousInterval := receivedServerUpdateInterval_43C790()
	previousClock := legacy.PlatformTicks
	t.Cleanup(func() {
		*connected = previousConnected
		noxPerfmon.rejectedServerTimestamps_85B474 = previousRejected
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
		name                        string
		shortFrame                  byte
		playerStatus                uint32
		initialGaps, initialRejects int32
		wantGaps, wantRejects       int32
	}{
		{"older frame", 99, 0, 5, 7, 4, 8},
		{"waiting for full timestamp", 101, server.PlayerStatusFullTimestampPending, 5, 7, 5, 7},
		// GAME.EXE 0049429D uses a DWORD decrement and increment before stopping the datagram.
		{"first rejection", 99, 0, 0, 0, -1, 1},
		{"wrap both counters", 99, 0, math.MinInt32, -1, math.MaxInt32, 0},
		{"signed rejection display boundary", 99, 0, math.MaxInt32, math.MaxInt32, math.MaxInt32 - 1, math.MinInt32},
	} {
		t.Run(tt.name, func(t *testing.T) {
			world.SetFrame(100)
			c := &Client{Client: new(client.Client), srv: world, lastAppliedServerTimestamp_6F9834: 100}
			setCurPlayer(&server.Player{StatusFlags: tt.playerStatus})
			noxPerfmon.serverFrameGapCount_853BA8 = tt.initialGaps
			noxPerfmon.rejectedServerTimestamps_85B474 = tt.initialRejects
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
			gaps, rejects := noxPerfmon.serverFrameGapCount_853BA8, noxPerfmon.rejectedServerTimestamps_85B474
			if gaps != tt.wantGaps || rejects != tt.wantRejects {
				t.Fatalf("gaps, rejected = %d, %d, want %d, %d", gaps, rejects, tt.wantGaps, tt.wantRejects)
			}
			if result := c.receiveClientDatagram_48EA70(server.HostPlayerIndex, rateChange); result != 1 || receivedServerUpdateInterval_43C790() != 4 {
				t.Fatalf("next datagram was not applied: result = %d, interval = %d", result, receivedServerUpdateInterval_43C790())
			}
		})
	}
}

func TestClientJoinSettingsPreserveDWORDs40A360(t *testing.T) {
	previousServer := noxServer
	previousFrame, previousPort := mapAnnouncementFrame_40A370(), clientNetworkPort_40A420()
	noxServer = &Server{Server: &server.Server{NetStr: new(netstr.Streams)}}
	t.Cleanup(func() {
		setMapAnnouncementFrame_40A360(previousFrame)
		setClientNetworkPort_40A410(previousPort)
		noxServer = previousServer
	})

	// GAME.EXE 0040A360 and 0040A410 store all 32 bits in separate slots.
	values := []uint32{0, 1, 18590, 65535, math.MaxInt32, math.MaxInt32 + 1, math.MaxUint32}
	for i, frame := range values {
		port := values[len(values)-1-i]
		setMapAnnouncementFrame_40A360(frame)
		setClientNetworkPort_40A410(int(port))
		if got := mapAnnouncementFrame_40A370(); got != frame {
			t.Errorf("announced frame = %#x, want %#x", got, frame)
		}
		if got := uint32(clientNetworkPort_40A420()); got != port {
			t.Errorf("client UDP port bits = %#x, want %#x", got, port)
		}
	}
}
