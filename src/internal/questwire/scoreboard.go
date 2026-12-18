package questwire

// Scoreboard is the F0/0C Quest results packet from GAME.EXE 004D6770.
// The client reads the six slots at 00450770. Packet fields are little endian.
const (
	Scoreboard = 0x0c

	ScoreboardPreviousRegionCountOffset = 2 // WORD, shown as total secrets
	ScoreboardStageOffset               = 4 // WORD, from the recipient
	ScoreboardRowsOffset                = 6
	ScoreboardSlots                     = 6
	ScoreboardRowSize                   = 14
	ScoreboardSize                      = ScoreboardRowsOffset + ScoreboardSlots*ScoreboardRowSize
)

// Row offsets are relative to the start of a scoreboard slot.
const (
	RowNetCodeOffset     = 0  // WORD
	RowGeneratorsOffset  = 2  // WORD
	RowSecretsOffset     = 4  // WORD
	RowCoopSecretsOffset = 6  // WORD
	RowKillsOffset       = 8  // WORD
	RowScoreOffset       = 10 // DWORD
)
