package legacy

const (
	GameExGreatSwordWalkingBlock uint32 = 0x04
	GameExWeaponCycle            uint32 = 0x08
	GameExBerserkShieldBlock     uint32 = 0x10
	GameExExtensionMessages      uint32 = 0x20
)

// GameEx.dll reads and writes the extension flags at 0x0098085A in the game image.
var gameExFlags_98085A uint32 = 0x1c

func GameExFlags_98085A() uint32 {
	return gameExFlags_98085A
}

func GameExFlagsPtr_98085A() *uint32 {
	return &gameExFlags_98085A
}
