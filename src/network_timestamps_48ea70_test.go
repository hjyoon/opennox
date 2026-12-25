package opennox

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestServerTimestampHistoryFollowsTheReceivingClient(t *testing.T) {
	oldHostFlag := noxflags.GetGame() & noxflags.GameHost
	oldPlayer := getCurPlayer()
	oldClient, oldClock := noxClient, legacy.PlatformTicks
	noxflags.UnsetGame(noxflags.GameHost)
	setCurPlayer(nil)
	t.Cleanup(func() {
		noxflags.SetGame(oldHostFlag)
		setCurPlayer(oldPlayer)
		noxClient, legacy.PlatformTicks = oldClient, oldClock
	})

	var tick uint64
	legacy.PlatformTicks = func() uint64 { return tick }
	peers := [2]struct {
		client *Client
		offset uint64
	}{
		{&Client{srv: &Server{Server: new(server.Server)}}, 0},
		{&Client{srv: &Server{Server: new(server.Server)}}, 20},
	}
	for frame := uint32(1); frame <= 60; frame++ {
		for _, peer := range peers {
			tick = uint64(frame)*30 + peer.offset
			var timestamps clientDatagramTimestamps48EA70
			if frame == 1 {
				packet := [5]byte{byte(netmsg.MSG_FULL_TIMESTAMP)}
				binary.LittleEndian.PutUint32(packet[1:], frame)
				if got := peer.client.receiveFullServerTimestamp_48EADF(packet[:], &timestamps); got != len(packet) {
					t.Fatalf("full timestamp consumed %d bytes, want %d", got, len(packet))
				}
			} else {
				packet := [3]byte{byte(netmsg.MSG_TIMESTAMP)}
				binary.LittleEndian.PutUint16(packet[1:], uint16(frame))
				if got := peer.client.receiveShortServerTimestamp_48EB1E(packet[:], &timestamps); got != len(packet) {
					t.Fatalf("short timestamp consumed %d bytes, want %d", got, len(packet))
				}
			}
		}
	}

	for _, peer := range peers {
		noxClient = peer.client
		legacy.RecomputeServerTimestampInterval_43CEB0()
		last, mean := legacy.LastServerTimestampTick_69B810(), legacy.MeanServerTimestampInterval_59D6E8()
		if last != 1800+peer.offset || mean != 30 {
			t.Errorf("client at offset %d ms recorded arrival %d and mean %d, want %d and 30", peer.offset, last, mean, 1800+peer.offset)
		}
	}

	noxClient = peers[0].client
	tick = 1830
	legacy.RecordServerTimestampInterval_43C650()
	if got := legacy.LastServerTimestampTick_69B810(); got != tick {
		t.Fatalf("legacy record used arrival %d instead of %d", got, tick)
	}
	noxClient = peers[1].client
	if got := legacy.LastServerTimestampTick_69B810(); got != 1820 {
		t.Errorf("recording on one client changed the other client's arrival to %d, want 1820", got)
	}
}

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
	previousRejected := noxPerfmon.rejectedServerTimestamps_85B474
	previousGapCount := noxPerfmon.serverFrameGapCount_853BA8
	previousClock := legacy.PlatformTicks
	t.Cleanup(func() {
		noxPerfmon.rejectedServerTimestamps_85B474 = previousRejected
		noxPerfmon.serverFrameGapCount_853BA8 = previousGapCount
		legacy.PlatformTicks = previousClock
	})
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
			c := &Client{Client: new(client.Client), srv: world, lastAppliedServerTimestamp_6F9834: 100, connectionWord_69B828: 1}
			setCurPlayer(&server.Player{StatusFlags: tt.playerStatus})
			noxPerfmon.serverFrameGapCount_853BA8 = tt.initialGaps
			noxPerfmon.rejectedServerTimestamps_85B474 = tt.initialRejects
			c.setReceivedServerUpdateInterval_43C7A0(2)
			rateChange := []byte{byte(netmsg.MSG_RATE_CHANGE), 4}
			datagram := append([]byte{byte(netmsg.MSG_TIMESTAMP), tt.shortFrame, 0}, rateChange...)

			if result := c.receiveClientDatagram_48EA70(server.HostPlayerIndex, datagram); result != 1 {
				t.Fatalf("datagram result = %d, want 1", result)
			}
			if frame := world.Frame(); frame != 100 || c.lastAppliedServerTimestamp_6F9834 != 100 {
				t.Fatalf("unused timestamp changed frames to %d, %d", frame, c.lastAppliedServerTimestamp_6F9834)
			}
			if interval := c.receivedServerUpdateInterval_43C790(); interval != 2 {
				t.Fatalf("remainder of stopped datagram changed the interval to %d", interval)
			}
			gaps, rejects := noxPerfmon.serverFrameGapCount_853BA8, noxPerfmon.rejectedServerTimestamps_85B474
			if gaps != tt.wantGaps || rejects != tt.wantRejects {
				t.Fatalf("gaps, rejected = %d, %d, want %d, %d", gaps, rejects, tt.wantGaps, tt.wantRejects)
			}
			if result := c.receiveClientDatagram_48EA70(server.HostPlayerIndex, rateChange); result != 1 || c.receivedServerUpdateInterval_43C790() != 4 {
				t.Fatalf("next datagram was not applied: result = %d, interval = %d", result, c.receivedServerUpdateInterval_43C790())
			}
		})
	}
}

func TestClientJoinSettingsPreserveDWORDs40A360(t *testing.T) {
	previousPort := clientNetworkPort_40A420()
	srv := &Server{Server: &server.Server{NetStr: new(netstr.Streams)}}
	t.Cleanup(func() { setClientNetworkPort_40A410(previousPort) })

	// GAME.EXE 0040A360 and 0040A410 store all 32 bits in separate slots.
	values := []uint32{0, 1, 18590, 65535, math.MaxInt32, math.MaxInt32 + 1, math.MaxUint32}
	for i, frame := range values {
		port := values[len(values)-1-i]
		srv.setMapAnnouncementFrame_40A360(frame)
		setClientNetworkPort_40A410(int(port))
		if got := srv.mapAnnouncementFrame_40A370(); got != frame {
			t.Errorf("announced frame = %#x, want %#x", got, frame)
		}
		if got := uint32(clientNetworkPort_40A420()); got != port {
			t.Errorf("client UDP port bits = %#x, want %#x", got, port)
		}
	}
}
