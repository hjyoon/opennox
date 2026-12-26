package opennox

import (
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// GameBallReset417F50 recreates the ball at a randomly selected GameBallStart.
// GAME.EXE 00417F50 is at PE32 file offset 0x17F50.
func (s *Server) GameBallReset417F50(previousBall *server.Object) int {
	srv := s.S()
	marker := s.gameBallStartMarker_417F50()
	if marker == nil {
		return 0
	}

	ball := srv.NewObjectByTypeID("GameBall")
	if ball == nil {
		return 0
	}
	update := (*server.GameBallUpdateData4EA800)(ball.UpdateData)
	update.LastActiveMillis = legacy.PlatformTicks()
	update.PossessionLimitFrames = uint32(server.X87TruncateSignedDWORD419A70(srv.Balance.Float32("FlagballPossDuration")))
	update.CarrierClearSpeed = srv.Balance.Float32("FlagballResetVel")

	for player := srv.Players.First(); player != nil; player = srv.Players.Next(player) {
		srv.Players.MarkMinimapObject_417190(player.PlayerIndex(), ball, 1)
	}
	s.CreateObjectAt(ball, nil, types.Pointf{})
	srv.ObjClearOwner(ball)
	srv.RecordGameBallCarrier_4EB9B0(ball, nil)
	legacy.UpdateGameBallStatusInWorld_4E8290(srv, server.GameBallAtHome, 0)
	legacy.Nox_xxx_unitMove_4E7010(ball, marker.WorldPosition)
	ball.HorizontalVelocity = types.Pointf{}
	ball.MovementForce.X = 0
	ball.ExternalAccel.Y = 0

	if previousBall != nil {
		s.retargetGameBallCameras_41807A(previousBall, ball)
		s.DelayedDelete(previousBall)
	}
	return 1
}

func (s *Server) gameBallStartMarker_417F50() *server.Object {
	srv := s.S()
	if s.gameBallStartType_6552BC == 0 {
		s.gameBallStartType_6552BC = uint32(srv.Types.IndByID("GameBallStart"))
	}
	markerType := s.gameBallStartType_6552BC
	markerCount := 0
	for obj := srv.Objs.First(); obj != nil; obj = obj.Next() {
		if uint32(obj.TypeInd) == markerType {
			markerCount++
		}
	}
	if markerCount == 0 {
		return nil
	}

	selectedMarker := srv.Rand.Logic.IntClamp(0, markerCount-1)
	for obj := srv.Objs.First(); obj != nil; obj = obj.Next() {
		if uint32(obj.TypeInd) != markerType {
			continue
		}
		if selectedMarker == 0 {
			return obj
		}
		selectedMarker--
	}
	return nil
}

func (s *Server) retargetGameBallCameras_41807A(previousBall, ball *server.Object) {
	for unit := s.Players.FirstUnit(); unit != nil; unit = s.Players.NextUnit(unit) {
		player := unit.ControllingPlayer()
		if player.CameraTarget() == previousBall {
			player.CameraUnlock()
			player.CameraFollow(ball)
		}
	}
}
