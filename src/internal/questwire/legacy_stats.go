package questwire

// The legacy reports are unsequenced. Only the summary includes the
// reserved word at player offset 0x1230, immediately after stages cleared.
const (
	StagesCleared       = 0x05
	AnkhsUsed           = 0x06
	MonsterKills        = 0x07
	GeneratorsDestroyed = 0x08
	SecretsFound        = 0x09
	BonusPoints         = 0x0a
	StatSummary         = 0x0b
	PlayerDetails       = 0x15

	StatSize          = 4
	StatSummarySize   = 16
	PlayerDetailsSize = 8
)
