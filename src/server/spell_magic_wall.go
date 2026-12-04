package server

// MagicWall is the linked record filled by GAME.EXE 004FFE80.
type MagicWall struct {
	OverlaysExistingWall uint32     // PE32 offset 0.
	OverlayDirection     byte       // PE32 offset 4.
	Reserved5            byte       // PE32 offset 5.
	Reserved6            uint16     // PE32 offset 6.
	Wall                 *Wall      // PE32 offset 8.
	RestoreTileIndex     byte       // PE32 offset 12.
	RestoreDirection     byte       // PE32 offset 13.
	RestoreVariation     byte       // PE32 offset 14.
	Reserved15           byte       // PE32 offset 15.
	ReplicatedPlayers    uint32     // PE32 offset 16.
	Spell                *DurSpell  // PE32 offset 20.
	Next                 *MagicWall // PE32 offset 24.
	Previous             *MagicWall // PE32 offset 28.
}

// MagicWallSave is the 16-byte staging record at 00753978 in GAME.EXE.
// The original transfer at 005000B0 writes these members in save order.
type MagicWallSave struct {
	GridX                byte // PE32 offset 0.
	GridY                byte // PE32 offset 1.
	_                    [2]byte
	OverlaysExistingWall uint32 // PE32 offset 4.
	RestoreTileIndex     byte   // PE32 offset 8.
	RestoreDirection     byte   // PE32 offset 9.
	RestoreVariation     byte   // PE32 offset 10.
	TileIndex            byte   // PE32 offset 11.
	Variation            byte   // PE32 offset 12.
	Direction            byte   // PE32 offset 13.
	Health               byte   // PE32 offset 14.
}
