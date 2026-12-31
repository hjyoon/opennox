package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestSuddenDeathDamageIntervals4F9E70(t *testing.T) {
	legacy.InitBlobData()
	previous := noxServer
	t.Cleanup(func() { noxServer = previous })
	noxServer = newObserverTestWorld(t)
	match := newObserverTestWorld(t)
	unit := addObserverTestPlayer(t, match, 1).PlayerUnit
	// GAME.EXE 004F9E70 at 30 Hz. 1 means a call to 004EE5E0, 0 means
	// none. A and B trapped at 004F9EA5 and 004F9EB1 respectively (Q202).
	frames := [...]uint32{0, 1, 2, 3, 5, 6, 10, 29, 30}
	for _, tc := range []struct {
		seconds uint32
		maxHP   uint16
		outcome string
	}{
		{1, 0, "AAAAAAAAA"}, {1, 3, "100000101"}, {1, 5, "100001001"},
		{1, 10, "100101001"}, {1, 15, "101001101"}, {1, 61, "BBBBBBBBB"},
		{2, 0, "AAAAAAAAA"}, {2, 3, "100000000"}, {2, 5, "100000000"},
		{2, 10, "100001001"}, {2, 15, "100000000"}, {2, 61, "BBBBBBBBB"},
	} {
		match.Elimination.LifeTime_5D4B04 = tc.seconds
		for i, frame := range frames {
			match.SetFrame(frame)
			unit.HealthData = &server.HealthData{Cur: 2, Max: tc.maxHP}
			drainPlayerHealthInSuddenDeath_4F9E70(unit)
			want := uint16(2)
			if tc.outcome[i] == '1' {
				want--
			}
			if got := unit.HealthData.Cur; got != want || match.Objs.PendingDeletionList != nil {
				t.Fatalf("seconds %d max %d frame %d (original %c): health %d, want %d without deletion",
					tc.seconds, tc.maxHP, frame, tc.outcome[i], got, want)
			}
		}
	}
}

func TestSuddenDeathDamageQueuesDeletionInThePlayersMatch(t *testing.T) {
	legacy.InitBlobData()
	consoleCommandTestFlags(t)
	previous := noxServer
	t.Cleanup(func() { noxServer = previous })
	active := &Server{Server: server.New(nil, nil, nil)}
	match := &Server{Server: server.New(nil, nil, nil)}
	t.Cleanup(active.Server.Close)
	t.Cleanup(match.Server.Close)
	noxServer = active
	match.ExtServer = match
	if !match.Objs.Init(2) {
		t.Fatal("initialize match objects")
	}
	match.SetTickRate(30)
	match.SetFrame(30)
	match.Elimination.LifeTime_5D4B04 = 1
	p := match.Players.ResetInd(0)
	unit := match.Objs.NewObject(&server.ObjectType{})
	if unit == nil {
		t.Fatal("allocate player unit")
	}
	unit.ObjClass = object.ClassPlayer
	unit.UpdateData = unsafe.Pointer(&server.PlayerUpdateData{Player: p})
	unit.HealthData = &server.HealthData{Cur: 1, Max: 1}
	p.Active, p.PlayerUnit = 1, unit
	drainPlayerHealthInSuddenDeath_4F9E70(unit)
	const destroyed = object.FlagDead | object.FlagDestroyed
	if unit.HealthData.Cur != 0 || unit.Flags()&destroyed != destroyed {
		t.Error("the due sudden death damage did not kill the player")
	}
	if match.Objs.PendingDeletionList != unit || unit.DeletionMarkedFrame != 30 {
		t.Error("the player's match did not schedule the deletion on its frame")
	}
	if active.Objs.PendingDeletionList != nil {
		t.Error("the active match received another match's player")
	}
}
