package opennox

import (
	"unsafe"

	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 004E8320 (PE32 file offset 0xE8320) selects a six-byte record by the low byte of the team ID.
func teamFlagStatusGetter4E8320(
	base *server.TeamFlagStatusRecord,
	teamID uint32,
) *server.TeamFlagStatusRecord {
	teamIndex := uint8(teamID)
	return (*server.TeamFlagStatusRecord)(unsafe.Add(
		unsafe.Pointer(base),
		uintptr(teamIndex)*server.TeamFlagStatusRecordSizePE32,
	))
}
