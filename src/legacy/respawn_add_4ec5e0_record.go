package legacy

import "github.com/opennox/opennox/v1/server"

// respawnRecord4EC5E0 is the Go view of nox_respawn_record_t. GAME.EXE
// allocates 0x3C bytes per record at 004ECA65. The layout checks cover both
// PE32 and pointer-width-expanded records.
type respawnRecord4EC5E0 struct {
	TypeInd                   uint32                  // PE32 +0x00.
	Object                    *server.Object          // PE32 +0x04.
	X                         float32                 // PE32 +0x08. Original spawn X.
	Y                         float32                 // PE32 +0x0C. Original spawn Y.
	Direction                 uint16                  // PE32 +0x10. Original facing.
	Reserved18                uint16                  // PE32 +0x12.
	RespawnAt                 uint32                  // PE32 +0x14. Scheduled server frame.
	Pending                   uint32                  // PE32 +0x18. Respawn scheduled.
	Attrs                     server.ModifierInitData // PE32 +0x1C.
	RemainingAmmoCharges      uint8                   // PE32 +0x30. AmmoUseData +0x01.
	AmmoCapacityOrReloadCount uint8                   // PE32 +0x31. AmmoUseData +0x00.
	Reserved50                uint16                  // PE32 +0x32.
	Next                      *respawnRecord4EC5E0    // PE32 +0x34.
	Prev                      *respawnRecord4EC5E0    // PE32 +0x38.
}
