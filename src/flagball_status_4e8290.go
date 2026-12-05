package opennox

import "github.com/opennox/opennox/v1/server"

type gameBallStatusHooks4E8290 struct {
	storeState          func(uint8)
	storeCarrierNetCode func(uint16)
	send                func(int32, uint8, uint16) int32
}

// GAME.EXE 004E8290 (PE32 file offset 0xE8290) stores the state and carrier before broadcasting both values.
func gameBallStatus4E8290(ballState uint8, carrierNetCode uint16, hooks gameBallStatusHooks4E8290) int32 {
	hooks.storeState(ballState)
	hooks.storeCarrierNetCode(carrierNetCode)
	return hooks.send(server.ImportantBroadcastRecipient, ballState, carrierNetCode)
}

func gameBallStatusNative4E8290(
	record *server.GameBallStatusRecord,
	ballState uint8,
	carrierNetCode uint16,
	send func(int32, uint8, uint16) int32,
) int32 {
	return gameBallStatus4E8290(ballState, carrierNetCode, gameBallStatusHooks4E8290{
		storeState: func(value uint8) {
			record.State = value
		},
		storeCarrierNetCode: func(value uint16) {
			record.CarrierNetCode = value
		},
		send: send,
	})
}
