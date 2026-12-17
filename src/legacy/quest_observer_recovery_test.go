package legacy

import (
	"testing"

	"github.com/opennox/opennox/v1/server"
)

func TestQuestObserverRecoveryChecksLiveUpdateAndPlayerState(t *testing.T) {
	const readyObserver = server.PlayerStatusObserver | server.PlayerStatusMapReady
	player := server.Player{StatusFlags: readyObserver, QuestParticipation: 1}
	update := server.PlayerUpdateData{Player: &player}
	if got := questObserverReadyPlayer4D7150(&update); got != &player {
		t.Fatalf("eligible native player returned %p, want %p", got, &player)
	}
	for _, row := range []struct {
		name         string
		flags, state uint32
		exit, warp   *server.Object
	}{
		{"not observing", server.PlayerStatusMapReady, 1, nil, nil},
		{"map not ready", server.PlayerStatusObserver, 1, nil, nil},
		{"wrong participation", readyObserver, 2, nil, nil},
		{"occupied exit", readyObserver, 1, &server.Object{}, nil},
		{"occupied warp gate", readyObserver, 1, nil, &server.Object{}},
	} {
		t.Run(row.name, func(t *testing.T) {
			player.StatusFlags, player.QuestParticipation = row.flags, row.state
			update.QuestExit, update.QuestWarpGate = row.exit, row.warp
			if got := questObserverReadyPlayer4D7150(&update); got != nil {
				t.Fatalf("ineligible native player %p", got)
			}
		})
	}
	update.Player = nil
	if got := questObserverReadyPlayer4D7150(&update); got != nil {
		t.Fatalf("missing native player returned %p", got)
	}
	if got := questObserverReadyPlayer4D7150(nil); got != nil {
		t.Fatalf("missing native update record returned %p", got)
	}
}
