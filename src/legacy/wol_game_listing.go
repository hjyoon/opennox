package legacy

import "github.com/opennox/opennox/v1/server"

var wolGameListingUpdatePending_62F188 int32

// WOLGameListingUpdatePending_416650 reads the original signed DWORD.
func WOLGameListingUpdatePending_416650() int {
	return int(wolGameListingUpdatePending_62F188)
}

func SetWOLGameListingUpdatePending_62F188(value int32) {
	wolGameListingUpdatePending_62F188 = value
}

// QueueWestwoodRoundStart schedules STARTG on the signed-in Go game channel.
var QueueWestwoodRoundStart func() bool

// RequestWOLGameListingUpdate_41D650 reports acceptance for an original listing entry.
func RequestWOLGameListingUpdate_41D650() bool {
	listed := wolGameRecordByName_41F800(wolLoginNameBuffer_656E78()) != nil
	// The Go registration can own a game channel even without a legacy listing record.
	queued := QueueWestwoodRoundStart != nil && QueueWestwoodRoundStart()
	SetWOLGameListingUpdatePending_62F188(1)
	return listed && queued
}

// RequestWOLMapStart_41D650 applies the shared conditions at 00459249 and 004D26A1.
func RequestWOLMapStart_41D650(newGame byte) {
	if newGame != 0 {
		return
	}
	if ConnectionMode_43AF70() == 1 {
		RequestWOLGameListingUpdate_41D650()
	} else if QueueWestwoodRoundStart != nil && QueueWestwoodRoundStart() {
		SetWOLGameListingUpdatePending_62F188(1)
	}
}

// ApplyWOLGameID_416670 runs on the game thread after a successful STARTG.
// GAME.EXE 0040C670 passes the server's DWORD even when it is zero.
func ApplyWOLGameID_416670(id uint32) {
	SetWOLGameListingUpdatePending_62F188(0)
	PublishedServerSettings_416640().WOLGameID = id
}

// ApplyWOLGameIDInWorld_416670 applies the STARTG reply to its own listing.
func ApplyWOLGameIDInWorld_416670(world *server.Server, id uint32) {
	if usesSharedMapState(world) {
		ApplyWOLGameID_416670(id)
		return
	}
	world.PublishedSettings_62F0D0().WOLGameID = id
}
