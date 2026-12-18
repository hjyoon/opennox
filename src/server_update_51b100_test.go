package opennox

import (
	"fmt"
	"log/slog"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/server"
)

func TestPlayerEquipmentAndCursorPass51B107(t *testing.T) {
	s := &Server{Server: server.New(slog.Default(), nil, strman.New())}
	t.Cleanup(s.Server.Close)
	previousServer := noxServer
	noxServer = s
	t.Cleanup(func() { noxServer = previousServer })

	untouched := &server.Object{}
	var players [3]*server.Player
	var originalUpdates [3]*server.PlayerUpdateData
	for index := range players {
		player := s.Players.ByIndRaw(ntype.PlayerInd(index))
		player.PlayerInd = byte(index)
		if index < 2 {
			player.Active = 1
		}
		update := &server.PlayerUpdateData{Player: player, CursorTarget: untouched}
		player.PlayerUnit = &server.Object{ObjClass: object.ClassPlayer, UpdateData: unsafe.Pointer(update)}
		players[index], originalUpdates[index] = player, update
	}

	replacement := &server.PlayerUpdateData{Player: players[0], CursorTarget: untouched}
	callback := unsafe.Pointer(new(byte))
	server.RegisterNativeModifUpdateEffect(fmt.Sprintf("cursor-pass-test-%p", callback), callback, nil, func(*server.ModifierEff, *server.Object) {
		players[0].PlayerUnit.UpdateData = unsafe.Pointer(replacement)
		players[1].Active = 0
		players[2].Active = 1
	})
	modifier := &server.ModifierEff{Update: server.ModifierEffFnc{Callback: callback}}
	modifierData := &server.ModifierInitData{Modifiers: [4]*server.ModifierEff{modifier}}
	players[0].PlayerUnit.InvFirstItem = &server.Object{
		ObjClass: object.ClassWeapon, ObjFlags: object.FlagEquipped, InitData: unsafe.Pointer(modifierData),
	}

	s.applyPlayerEquipmentAndUpdateCursorTargets_51B107()
	if originalUpdates[0].CursorTarget != nil || replacement.CursorTarget != untouched {
		t.Fatal("cursor result did not reach the record cached before the equipment callback")
	}
	if originalUpdates[1].CursorTarget != untouched || originalUpdates[2].CursorTarget != nil {
		t.Fatal("cursor evaluation did not follow the new player list after the callback")
	}
}

func TestPlayerCursorTargetClearsWhenItsWorldObjectIsReleased(t *testing.T) {
	s := &Server{Server: server.New(slog.Default(), nil, strman.New())}
	t.Cleanup(s.Server.Close)
	previousServer := noxServer
	noxServer = s
	t.Cleanup(func() { noxServer = previousServer })
	s.Map.Init()
	t.Cleanup(s.Map.Free)
	if s.Walls.InitHigh() == 0 {
		t.Fatal("initialize the wall grid")
	}
	t.Cleanup(s.Walls.Free)
	if !s.Objs.Init(4) {
		t.Fatal("initialize the object pool")
	}

	var updates [2]*server.PlayerUpdateData
	var targets [2]*server.Object
	for i := range updates {
		unit := s.Objs.NewObject(&server.ObjectType{})
		target := s.Objs.NewObject(&server.ObjectType{})
		if unit == nil || target == nil {
			t.Fatal("allocate player and cursor target")
		}
		y := 100 + 140*i
		player := s.Players.ResetInd(ntype.PlayerInd(i))
		player.Active, player.PlayerUnit = 1, unit
		player.CursorVec.X, player.CursorVec.Y = 100, y
		unit.ObjClass, unit.WorldPosition = object.ClassPlayer, types.Ptf(80, float32(y))
		update := &server.PlayerUpdateData{Player: player}
		unit.UpdateData = unsafe.Pointer(update)

		target.ObjClass, target.ObjFlags = object.ClassMonster, object.FlagActive
		target.WorldPosition = types.Ptf(100, float32(y))
		target.NextPosition = target.WorldPosition
		target.Shape.Kind = server.ShapeKindCircle
		target.Shape.SetCircleRadius(10)
		s.Map.AddObjectToIndex(target)
		updates[i], targets[i] = update, target
	}
	s.applyPlayerEquipmentAndUpdateCursorTargets_51B107()
	for i, update := range updates {
		if update.CursorTarget != targets[i] {
			t.Fatalf("player %d selected %p, want %p", i, update.CursorTarget, targets[i])
		}
	}

	s.Map.RemoveObjectFromIndex(targets[0])
	s.Objs.FreeObject(targets[0])
	if updates[0].CursorTarget != nil || updates[1].CursorTarget != targets[1] {
		t.Errorf("released and retained targets = %p/%p, want nil/%p", updates[0].CursorTarget, updates[1].CursorTarget, targets[1])
	}
	replacement := s.Objs.NewObject(&server.ObjectType{})
	if replacement != targets[0] {
		t.Fatal("the pool did not reuse the cursor target's slot")
	}
	if updates[0].CursorTarget != nil {
		t.Error("the saved cursor target now points at the replacement object before the next world update")
	}

	replacement.ObjClass = object.ClassPlayer
	s.Players.ResetInd(2).PlayerUnit = replacement
	s.Objs.FreeObject(replacement)
	// A slot can still reference a disconnected unit during teardown.
	s.Map.RemoveObjectFromIndex(targets[1])
	s.Objs.FreeObject(targets[1])
	if updates[1].CursorTarget != nil {
		t.Error("a released unit in another player slot prevented cursor cleanup")
	}
}

func TestUpdatablePassResetsEntryPlayerControls51B13B(t *testing.T) {
	s := &Server{Server: new(server.Server)}
	original := &server.PlayerUpdateData{Player: &server.Player{PlayerInd: 3}}
	replacement := &server.PlayerUpdateData{Player: &server.Player{PlayerInd: 9}}
	entryQueue, replacementQueue := s.Players.Control.Player(3), s.Players.Control.Player(9)
	for _, playerIndex := range []int{3, 9} {
		s.Players.Control.Player(playerIndex).Append([]server.PlayerCtrl{{Active: true}})
	}
	callback := unsafe.Pointer(new(byte))
	server.BindObjectUpdateAddressGo(callback, func(unit *server.Object) {
		unit.ObjClass = object.ClassMonster
		unit.UpdateData = unsafe.Pointer(replacement)
	})
	unit := &server.Object{ObjClass: object.ClassPlayer, Update: callback, UpdateData: unsafe.Pointer(original)}
	s.Objs.UpdatableList = unit
	s.updateUpdatableObjectsAndQueueCollisions_51B13B()
	if !entryQueue.IsEmpty() || replacementQueue.IsEmpty() {
		t.Fatal("controls were not cleared for the player selected before the callback")
	}
	if unit.PendingSyncMask != ^uint32(0) {
		t.Fatal("the live monster class was not used for the post-callback sync check")
	}
}
