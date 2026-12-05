package opennox

import (
	"testing"
	"time"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/platform"
)

type clientLinkTestClock struct {
	platform.Platform
	tick time.Duration
}

func (clock clientLinkTestClock) Ticks() time.Duration { return clock.tick }

func TestReceiveServerStreamPing43C860(t *testing.T) {
	previousClock := platform.Get()
	platform.Set(clientLinkTestClock{Platform: previousClock, tick: 2345 * time.Millisecond})
	t.Cleanup(func() { platform.Set(previousClock) })

	previousArrival := lastServerDatagramTick_69B7F8
	previousWarning, previousDialog := disconnectIndicatorActive_69B7EC, disconnectDialogActive_69B7F0
	previousBytes, previousPing := noxPerfmon.lastServerDatagramBytes_69B7F4, noxPerfmon.clientRoundTripTime_85298C
	t.Cleanup(func() {
		lastServerDatagramTick_69B7F8 = previousArrival
		disconnectIndicatorActive_69B7EC, disconnectDialogActive_69B7F0 = previousWarning, previousDialog
		noxPerfmon.lastServerDatagramBytes_69B7F4, noxPerfmon.clientRoundTripTime_85298C = previousBytes, previousPing
	})
	lastServerDatagramTick_69B7F8 = 1234
	disconnectIndicatorActive_69B7EC, disconnectDialogActive_69B7F0 = false, false
	noxPerfmon.lastServerDatagramBytes_69B7F4 = 14
	noxPerfmon.clientRoundTripTime_85298C = 18 * time.Millisecond

	pingReport := []byte{byte(netmsg.MSG_PING), 77, 0, 0, 0}
	for length := 0; length < len(pingReport); length++ {
		if got := receiveServerStreamDatagram_43C860(nil, pingReport[:length]); got != 0 {
			t.Fatalf("truncated ping length %d returned %d, want 0", length, got)
		}
		if lastServerDatagramTick_69B7F8 != 1234 || noxPerfmon.lastServerDatagramBytes_69B7F4 != 14 ||
			noxPerfmon.clientRoundTripTime_85298C != 18*time.Millisecond {
			t.Fatalf("truncated ping length %d changed liveness, datagram size or ping", length)
		}
	}

	if got := receiveServerStreamDatagram_43C860(nil, pingReport); got != 1 {
		t.Fatalf("complete ping report returned %d, want 1", got)
	}
	if lastServerDatagramTick_69B7F8 != platformTicks() || noxPerfmon.lastServerDatagramBytes_69B7F4 != len(pingReport) ||
		noxPerfmon.clientRoundTripTime_85298C != 77*time.Millisecond {
		t.Fatalf("complete ping report: last arrival %d, datagram size %d, ping %v",
			lastServerDatagramTick_69B7F8, noxPerfmon.lastServerDatagramBytes_69B7F4, noxPerfmon.clientRoundTripTime_85298C)
	}
}
