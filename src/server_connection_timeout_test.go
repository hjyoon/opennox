package opennox

import (
	"math"
	"testing"

	"github.com/opennox/opennox/v1/server"
)

func TestPlayerConnectionTimeoutUsesMapReadiness(t *testing.T) {
	host := &Server{Server: &server.Server{}}
	host.SetTickRate(30)
	for _, test := range []struct {
		name     string
		status   uint32
		deadline uint32
	}{
		{name: "loading map", status: server.PlayerStatusObserver, deadline: 2700},
		{name: "loaded map", status: server.PlayerStatusMapReady | server.PlayerStatusObserver, deadline: 900},
	} {
		t.Run(test.name, func(t *testing.T) {
			player := &server.Player{
				StatusFlags:     test.status,
				JoinPhase:       server.PlayerJoinReady,
				LastPacketFrame: math.MaxUint32 - 100,
			}
			host.SetFrame(player.LastPacketFrame + test.deadline)
			if host.playerConnectionTimedOut_4DECA1(player) {
				t.Fatalf("connection timed out at the %d-frame deadline", test.deadline)
			}
			host.SetFrame(host.Frame() + 1)
			if !host.playerConnectionTimedOut_4DECA1(player) {
				t.Fatalf("connection survived past the %d-frame deadline", test.deadline)
			}
		})
	}
}
