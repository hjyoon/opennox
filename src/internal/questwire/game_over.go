package questwire

const (
	GameOver            = 0x02 // GAME.EXE 0054D6DB sends the final-life results.
	Continue            = 0x03 // 0049B465 sends the request accepted at 0051CE00.
	SaveAcknowledgement = 0x1b // 0041D183 sends the request accepted at 0051CE04.
	SaveTransferStatus  = 0x1c // 004DCF80 reports the transfer state.
	RequestSize         = 2
	SaveTransferSize    = 3
)

// Game-over results use little-endian WORDs followed by a zero DWORD.
// The results window reads the three counters at 0049B536, 0049B564 and 0049B592.
const (
	GameOverGeneratorsOffset = 2
	GameOverSecretsOffset    = 4
	GameOverKillsOffset      = 6
	GameOverStageOffset      = 8
	GameOverSize             = 14
)
