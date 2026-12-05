package server

func recordGameBallCarrierNative_4EB9B0(
	ball, target *Object,
	loadFrame func() uint32,
) *Object {
	return recordGameBallCarrier_4EB9B0(ball, target, gameBallCarrierRecordHooks4EB9B0[
		*Object,
		*GameBallUpdateData4EA800,
	]{
		loadUpdateData: func(obj *Object) *GameBallUpdateData4EA800 {
			return (*GameBallUpdateData4EA800)(obj.UpdateData)
		},
		findPlayer: (*Object).FindOwnerChainPlayer,
		loadClassLow: func(obj *Object) uint8 {
			return uint8(obj.ObjClass)
		},
		storeLastCarrier: func(data *GameBallUpdateData4EA800, carrier *Object) {
			data.LastCarrier = carrier
		},
		loadTeamID: func(obj *Object) uint8 {
			return uint8(obj.TeamVal.ID)
		},
		storeTeamID: func(data *GameBallUpdateData4EA800, teamID uint32) {
			data.LastCarrierTeamID = teamID
		},
		loadFrame: loadFrame,
		storeFrame: func(data *GameBallUpdateData4EA800, frame uint32) {
			data.LastCarrierFrame = frame
		},
	})
}

// RecordGameBallCarrier_4EB9B0 binds GAME.EXE 004EB9B0 to native-width Object
// pointers and the full GameBall update record. Frame is loaded only after a
// Player carrier and its live team byte have been stored.
func (s *Server) RecordGameBallCarrier_4EB9B0(ball, target *Object) *Object {
	return recordGameBallCarrierNative_4EB9B0(ball, target, s.Frame)
}
