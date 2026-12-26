package opennox

import (
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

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
