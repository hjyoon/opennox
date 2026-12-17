package legacy

import (
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

func TestQuestObserverRecoveryReadsLivePlayerOnEntryUpdate(t *testing.T) {
	for _, replaceDeadline := range []bool{false, true} {
		name := "live player after team assignment"
		if replaceDeadline {
			name = "retain deadline sampled before current frame"
		}
		t.Run(name, func(t *testing.T) {
			world := server.New(nil, console.NewMultiPrinter(), strman.New())
			t.Cleanup(world.Close)
			oldServer, oldClient, oldFrame := GetServer, GetClient, gameFrameHook
			oldLeave, oldUnlock := LeaveObserverMode_4E6AA0, Nox_xxx_playerCameraUnlock_4E6040
			oldRecoverFrame := legacyWords.questObserverRecoveryAfterFrame_750444
			oldGame := noxflags.GetGame()
			t.Cleanup(func() {
				GetServer, GetClient, gameFrameHook = oldServer, oldClient, oldFrame
				LeaveObserverMode_4E6AA0, Nox_xxx_playerCameraUnlock_4E6040 = oldLeave, oldUnlock
				legacyWords.questObserverRecoveryAfterFrame_750444 = oldRecoverFrame
				noxflags.ResetGame()
				noxflags.SetGame(oldGame)
			})
			noxflags.ResetGame()
			noxflags.SetGame(noxflags.GameHost | noxflags.GameModeQuest)
			GetServer = func() Server { return &netClientSendTestServer{srv: world} }
			GetClient = func() Client { return nil }
			SetQuestObserverRecoveryFrame_4D7140(100)
			gameFrameHook = func() uint32 {
				if replaceDeadline {
					SetQuestObserverRecoveryFrame_4D7140(250)
				}
				return 101
			}

			if team := world.Teams.Create(0); team == nil {
				t.Fatal("could not make team for observer recovery")
			}
			player := world.Players.ByIndRaw(0)
			player.Active, player.StatusFlags, player.QuestParticipation = 1, server.PlayerStatusObserver|server.PlayerStatusMapReady, 1
			entryUpdate := &server.PlayerUpdateData{Player: player}
			otherUpdate := &server.PlayerUpdateData{Player: player}
			playerUnit := &server.Object{NetCode: 777, ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(entryUpdate)}
			player.PlayerUnit = playerUnit
			player.NetCodeVal = playerUnit.NetCode
			replacement := world.Players.ByIndRaw(1)
			var events []string
			world.NetSendPacketXxx = func(_ int, data []byte, _ *server.Object, _, _ int) int {
				if !slices.Equal(data, []byte{54}) {
					t.Fatalf("unexpected team assignment packet %x", data)
				}
				events = append(events, "assign")
				entryUpdate.Player = replacement
				playerUnit.UpdateData = unsafe.Pointer(otherUpdate)
				return 1
			}
			var observed *server.Player
			LeaveObserverMode_4E6AA0 = func(got *server.Player) {
				observed = got
				events = append(events, "leave")
			}
			Nox_xxx_playerCameraUnlock_4E6040 = func(unit *server.Object) {
				if unit != playerUnit {
					t.Fatal("camera was unlocked for the wrong unit")
				}
				events = append(events, "unlock")
			}

			RecoverQuestObservers_4D7150()
			if !slices.Equal(events, []string{"assign", "leave", "unlock"}) || observed != replacement {
				t.Fatalf("recovery events = %v, player = %p, want live entry player %p", events, observed, replacement)
			}
		})
	}
}
