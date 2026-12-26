package opennox

import (
	"testing"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestWOLReconnectDeadlineUsesActiveServerFrame(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	if legacy.WOLReconnectScheduled_655510() != 0 || legacy.WOLReconnectAttemptFrame_655518() != 0 ||
		legacy.WOLReconnectLoginInProgress_655514() != 0 {
		t.Fatal("a previous test left a Westwood reconnect pending")
	}

	active := &Server{Server: server.New(nil, nil, nil)}
	other := &Server{Server: server.New(nil, nil, nil)}
	t.Cleanup(active.Server.Close)
	t.Cleanup(other.Server.Close)

	const initialRate = 40
	start := uint32(0xfffff800)
	deadline := start + 120*initialRate
	expired := memmap.PtrUint32(0x5D4594, 0x655520-0x5D4594)
	oldServer, oldExpired := noxServer, *expired
	noxServer, *expired = active, 0
	t.Cleanup(func() {
		if legacy.WOLReconnectScheduled_655510() != 0 {
			active.SetTickRate(1)
			active.SetFrame(deadline + 1)
			legacy.AttemptWOLReconnect_41E390()
		}
		noxServer, *expired = oldServer, oldExpired
	})

	// The expired path exercises the scheduler without starting a login request.
	active.SetTickRate(initialRate)
	active.SetFrame(start)
	legacy.StartWOLReconnect_41E400()
	if legacy.WOLReconnectScheduled_655510() != 1 || uint32(legacy.WOLReconnectAttemptFrame_655518()) != deadline {
		t.Fatalf("reconnect was not armed for frame %#x", deadline)
	}
	active.SetTickRate(1)
	active.SetFrame(deadline + 1)
	other.SetFrame(deadline)
	noxflags.SetGame(noxflags.GameRoundEnded)
	other.GameFlags.Flags_5D53A4 = noxflags.GameRoundEnded
	other.updateServerMatch_4D2DA0(0)
	active.updateServerMatch_4D2DA0(0)
	if legacy.WOLReconnectScheduled_655510() != 1 || *expired != 0 {
		t.Fatal("a secondary tick at the deadline or an active tick after it consumed the reconnect")
	}

	active.SetFrame(deadline)
	active.updateServerMatch_4D2DA0(0)
	if legacy.WOLReconnectScheduled_655510() != 0 || *expired != 1 {
		t.Fatal("the active tick at the deadline did not expire the reconnect")
	}
}
