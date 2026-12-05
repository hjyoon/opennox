package opennox

import "github.com/opennox/opennox/v1/server"

// GAME.EXE 004E8310 (PE32 file offset 0xE8310) returns the address 0075318C.
func gameBallStatusGetter4E8310(record *server.GameBallStatusRecord) *server.GameBallStatusRecord {
	return record
}
