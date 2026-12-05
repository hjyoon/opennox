package opennox

import (
	"math"

	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// GameBallReset417F50 recreates the ball at a randomly selected GameBallStart.
// GAME.EXE 00417F50 is at PE32 file offset 0x17F50.
func (s *Server) GameBallReset417F50(previousBall *server.Object) int {
	srv := s.S()
	markerType := uint16(srv.Types.IndByID("GameBallStart"))
	markerCount := 0
	for obj := srv.Objs.First(); obj != nil; obj = obj.Next() {
		if obj.TypeInd == markerType {
			markerCount++
		}
	}
	if markerCount == 0 {
		return 0
	}

	selectedMarker := srv.Rand.Logic.IntClamp(0, markerCount-1)
	var marker *server.Object
	for obj := srv.Objs.First(); obj != nil; obj = obj.Next() {
		if obj.TypeInd != markerType {
			continue
		}
		if selectedMarker == 0 {
			marker = obj
			break
		}
		selectedMarker--
	}
	if marker == nil {
		return 0
	}

	ball := srv.NewObjectByTypeID("GameBall")
	if ball == nil {
		return 0
	}
	update := (*server.GameBallUpdateData4EA800)(ball.UpdateData)
	update.LastActiveMillis = legacy.PlatformTicks()
	update.PossessionLimitFrames = uint32(int32(math.RoundToEven(float64(float32(
		srv.Balance.Float("FlagballPossDuration"),
	)))))
	update.CarrierClearSpeed = float32(srv.Balance.Float("FlagballResetVel"))

	for player := srv.Players.First(); player != nil; player = srv.Players.Next(player) {
		srv.Players.MarkMinimapObject_417190(player.PlayerIndex(), ball, 1)
	}
	s.CreateObjectAt(ball, nil, types.Pointf{})
	srv.ObjClearOwner(ball)
	srv.RecordGameBallCarrier_4EB9B0(ball, nil)
	legacy.UpdateGameBallStatus_4E8290(server.GameBallAtHome, 0)
	legacy.Nox_xxx_unitMove_4E7010(ball, marker.WorldPosition)
	ball.HorizontalVelocity = types.Pointf{}
	ball.MovementForce.X = 0
	ball.ExternalAccel.Y = 0

	if previousBall != nil {
		for player := srv.Players.First(); player != nil; player = srv.Players.Next(player) {
			if player.CameraTarget() == previousBall {
				player.CameraUnlock()
				player.CameraFollow(ball)
			}
		}
		s.DelayedDelete(previousBall)
	}
	return 1
}
