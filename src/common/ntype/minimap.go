package ntype

// Minimap marker reasons occupy one byte in a drawable and in
// MSG_INTERESTING_ID. GAME.EXE 004933A0 and 004933B9 pass the reason byte
// from the packet to the drawable's list operations.
const (
	// MinimapMarkerObject covers map objects, summons, and Tag.
	MinimapMarkerObject  uint8 = 0x01 // GAME.EXE 0048EA27, 004917DD, and 0053020B.
	MinimapMarkerCamping uint8 = 0x02 // GAME.EXE 004D7B89 sends the camping marker reason.
)

// MSG_INTERESTING_ID action values sent by GAME.EXE. The receiver adds the
// given reasons for action 1 and removes them for any other action (00493383).
const (
	MinimapMarkerAdd    uint8 = 1
	MinimapMarkerRemove uint8 = 2
)
