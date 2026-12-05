package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestObserverRetargetUsesOriginalObjectFlag4E6150(t *testing.T) {
	for _, tc := range []struct {
		name  string
		flags object.Flags
		skip  bool
	}{
		{name: "skip pending deletion", flags: object.FlagDestroyed, skip: true},
		{name: "allow death animation", flags: object.FlagDead},
	} {
		t.Run(tc.name, func(t *testing.T) {
			world := &Server{Server: server.New(nil, nil, strman.New())}
			t.Cleanup(world.Server.Close)
			addPlayer := func(slot ntype.PlayerInd) *server.Player {
				record := world.Players.ResetInd(slot)
				record.Active = 1
				record.NetCodeVal = uint32(slot) + 1
				record.PlayerUnit = &server.Object{
					NetCode:    record.NetCodeVal,
					ObjClass:   object.ClassPlayer,
					UpdateData: unsafe.Pointer(&server.PlayerUpdateData{Player: record}),
				}
				return record
			}
			observer := addPlayer(0)
			observer.StatusFlags = server.PlayerStatusObserver
			observer.CameraFollowTarget = addPlayer(1).PlayerUnit
			candidate := addPlayer(2).PlayerUnit
			candidate.ObjFlags = tc.flags
			following := addPlayer(3).PlayerUnit

			world.PlayerLeaveMonsterObserver(observer)

			want := candidate
			if tc.skip {
				want = following
			}
			if got := observer.CameraTarget(); got != want {
				t.Fatalf("camera target = %p, want %p", got, want)
			}
		})
	}
}

func TestObserveCreatureReloadsPlayerAfterLeavingObserver4DDE80(t *testing.T) {
	world := &Server{Server: server.New(nil, nil, strman.New())}
	t.Cleanup(world.Server.Close)
	previousServer, previousLeave := legacy.GetServer, legacy.LeaveObserverMode_4E6AA0
	previousFlags := noxflags.GetGame()
	legacy.GetServer = func() legacy.Server { return world }
	noxflags.UnsetGame(previousFlags)
	t.Cleanup(func() {
		legacy.GetServer, legacy.LeaveObserverMode_4E6AA0 = previousServer, previousLeave
		noxflags.UnsetGame(noxflags.GetGame())
		noxflags.SetGame(previousFlags)
	})

	previousTarget := &server.Object{}
	creature := &server.Object{ObjClass: object.ClassMonster}
	entryPlayer := &server.Player{StatusFlags: server.PlayerStatusObserver, CameraFollowTarget: previousTarget}
	livePlayer := &server.Player{StatusFlags: 0x200 | server.PlayerStatusObservingCreature, CameraFollowTarget: creature}
	playerUpdate := &server.PlayerUpdateData{Player: entryPlayer}
	playerUnit := &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(playerUpdate)}
	legacy.LeaveObserverMode_4E6AA0 = func(observer *server.Player) {
		if observer != entryPlayer {
			t.Fatal("observer exit received a different player")
		}
		observer.StatusFlags &^= server.PlayerStatusObserver
		playerUpdate.Player = livePlayer
	}

	legacy.Nox_xxx_playerObserveMonster_4DDE80(playerUnit, creature)

	if entryPlayer.StatusFlags != 0 || entryPlayer.CameraTarget() != previousTarget {
		t.Fatal("creature observation updated the previous player record")
	}
	if livePlayer.ObserveTarget() != creature || livePlayer.StatusFlags != 0x200|server.PlayerStatusObservingCreature ||
		playerUnit.Update != legacy.Get_nox_xxx_updatePlayerObserver_4E62F0() {
		t.Fatal("the live player did not enter creature observation")
	}
}
