package server

import (
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/sound"
)

const (
	questExitTimeoutFrames4D71F0 = uint32(0x2328)
	questWarpDelayFrames4D7600   = uint32(30)
)

// QuestWarpGateRuntime4D71F0 supplies the Quest state and integration calls
// that remain owned by the legacy runtime. Object, update-data, player, and
// exit pointers stay native-width throughout all four restored routines.
type QuestWarpGateRuntime4D71F0 struct {
	ExitCountdownStart      func() uint32
	StoreExitCountdownStart func(uint32)
	WarpEnabled             func() uint32
	StoreWarpEnabled        func(uint32)
	WarpFrame               func() uint32
	LeaveObserver           func(*Player)
	CameraUnlock            func(*Object)
	Move                    func(*Object, types.Pointf)
	Audio                   func(sound.ID, *Object, int, uint32)
	PointFX                 func(netmsg.Op, types.Pointf)
	ObjectSetOff            func(*Object) uint32
	MaybeWarp               func() int32
	PriMessage              func(*Object, strman.ID, byte)
}

// QuestExitTimeout4D71F0 preserves GAME.EXE 004D71F0. After 9000 frames,
// a multiplayer party with a player at the exit can share silver keys.
// The server broadcasts the new sharing state.
func (s *Server) QuestExitTimeout4D71F0(runtime QuestWarpGateRuntime4D71F0) uint32 {
	start := runtime.ExitCountdownStart()
	if start == 0 || s.Frame()-start < questExitTimeoutFrames4D71F0 {
		return start
	}

	hasExit := false
	for unit := s.Players.FirstUnit(); unit != nil; unit = s.questNextPlayerUnit4DA7F0(unit) {
		update := (*PlayerUpdateData)(unit.UpdateData)
		if update.QuestExit != nil {
			hasExit = true
		}
	}
	if !hasExit {
		return 0
	}

	players := s.questPlayerCount4E3CE0()
	if players <= 1 {
		return uint32(players)
	}
	runtime.StoreExitCountdownStart(0)
	if sharingWord := s.Doors.QuestSilverKeySharingWord_4D72C0(); sharingWord != 0 {
		return sharingWord
	}
	s.Doors.SetQuestSilverKeySharing_4D72B0(true)
	status := byte(s.Doors.QuestSilverKeySharingWord_4D72C0())
	return uint32(s.SendQuestSilverKeySharingStatus_4D7280(255, status))
}

// QuestLeaveWarpGate4D7480 preserves GAME.EXE 004D7480. It retains the gate's
// original collide record and reads the live coordinates for movement and
// sparks after the intervening callbacks.
func (s *Server) QuestLeaveWarpGate4D7480(playerUnit *Object, runtime QuestWarpGateRuntime4D71F0) {
	if playerUnit == nil || !playerUnit.ObjClass.Has(object.ClassPlayer) {
		return
	}
	playerUpdate := (*PlayerUpdateData)(playerUnit.UpdateData)
	gate := playerUpdate.QuestWarpGate
	if gate == nil {
		return
	}
	gateData := (*ExitCollideData)(gate.CollideData)

	runtime.LeaveObserver(playerUpdate.Player)
	runtime.CameraUnlock(playerUnit)
	playerUpdate.QuestWarpGate = nil
	runtime.Move(playerUnit, types.Ptf(gateData.DestinationX, gateData.DestinationY))
	runtime.Audio(sound.SoundPlayerEliminated, playerUnit, 2, playerUnit.NetCode)
	runtime.PointFX(netmsg.MSG_FX_BLUE_SPARKS, types.Ptf(gateData.DestinationX, gateData.DestinationY))
}

// QuestSetWarpEnabled4D7520 preserves GAME.EXE 004D7520. The expensive
// cleanup only runs on the 1 -> 0 transition. Exit successors are captured
// before ObjectSetOff because that callback may unlink the current object.
func (s *Server) QuestSetWarpEnabled4D7520(enabled int32, runtime QuestWarpGateRuntime4D71F0) uint8 {
	previous := runtime.WarpEnabled()
	result := uint8(previous)
	if previous != 1 || enabled != 0 {
		runtime.StoreWarpEnabled(uint32(enabled))
		return result
	}

	for unit := s.Players.FirstUnit(); unit != nil; unit = s.questNextPlayerUnit4DA7F0(unit) {
		update := (*PlayerUpdateData)(unit.UpdateData)
		if update.Player.QuestParticipation != 0 && update.QuestWarpGate != nil {
			s.QuestLeaveWarpGate4D7480(unit, runtime)
		}
	}

	worldObject := s.Objs.First()
	if worldObject == nil {
		runtime.StoreWarpEnabled(0)
		return 0
	}
	for worldObject != nil {
		next := worldObject.Next()
		class := worldObject.ObjClass
		result = uint8(class)
		if class.Has(object.ClassExit) && worldObject.ObjSubClass.AsExit().Has(object.ExitQuestWarp) {
			result = uint8(runtime.ObjectSetOff(worldObject))
		}
		worldObject = next
	}
	runtime.StoreWarpEnabled(0)
	return result
}

// QuestCheckWarpGate4D7600 preserves GAME.EXE 004D7600. A failed party warp
// returns every qualifying player to the gate destination and prints the
// original solo or multiplayer restriction message.
func (s *Server) QuestCheckWarpGate4D7600(runtime QuestWarpGateRuntime4D71F0) {
	expected := s.questPlayerCount4E3CE0()
	entryFrame := runtime.WarpFrame()
	if s.Frame()-entryFrame < questWarpDelayFrames4D7600 || expected == 0 {
		return
	}

	inGate := 0
	for unit := s.Players.FirstUnit(); unit != nil; unit = s.questNextPlayerUnit4DA7F0(unit) {
		update := (*PlayerUpdateData)(unit.UpdateData)
		if update.Player.QuestParticipation != 0 && update.QuestWarpGate != nil {
			inGate++
		}
	}
	if expected != inGate || runtime.MaybeWarp() != 0 {
		return
	}

	message := strman.ID("Gauntlet.c:WarpRestrictedSolo")
	if expected > 1 {
		message = "Gauntlet.c:WarpRestrictedMulti"
	}
	for unit := s.Players.FirstUnit(); unit != nil; unit = s.questNextPlayerUnit4DA7F0(unit) {
		update := (*PlayerUpdateData)(unit.UpdateData)
		if update.Player.QuestParticipation != 0 && update.QuestWarpGate != nil {
			s.QuestLeaveWarpGate4D7480(unit, runtime)
			runtime.PriMessage(unit, message, 0)
		}
	}
}
