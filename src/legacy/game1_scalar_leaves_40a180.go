package legacy

import (
	"encoding/binary"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	defaultServerPortOffset_58822C                = 4652 // GAME.EXE 0040A439 reads the fallback port.
	latencyCompensationReportPendingOffset_5D5398 = 3588 // GAME.EXE 0x40A6A4 stores the pending report word.
	serverConnectionRateTableOffset_588238        = 0x588238 - 0x587000
)

// GAME.EXE 0040A180 (PE32 file offset 0xA180) loads the mode's time-limit minute byte.
func gameModeTimeLimitMinutes_40A180(modeFlags int16) uint8 {
	return gameModeTimeLimitMinutesInWorld_40A180(activeGameSettingsWorld(), modeFlags)
}

func gameModeTimeLimitMinutesInWorld_40A180(world *server.Server, modeFlags int16) uint8 {
	return *GameModeTimeLimitCellInWorld_5D5340(world, modeFlags)
}

// GameModeTimeLimitCellInWorld_5D5340 resolves the mode's writable minute byte.
func GameModeTimeLimitCellInWorld_5D5340(world *server.Server, modeFlags int16) *uint8 {
	return gameModeTimeLimitSlotInWorld_5D5340(world, uint32(gameModeRuleIndex_409A70(modeFlags)))
}

func gameModeTimeLimitSlotInWorld_5D5340(world *server.Server, index uint32) *uint8 {
	if rules := world.ServerRuleWords(); rules != nil {
		return &rules.TimeLimitMinutes_5D5340[index]
	}
	return memmap.PtrUint8(0x5D4594, uintptr(uint32(GameModeTimeLimitMinutesOffset_5D5340)+index))
}

// GAME.EXE 0040A220 (PE32 file offset 0xA220) returns the raw timer enabled word.
func matchTimerEnabledNative_40A220() int32 {
	return matchTimerEnabledInWorld_40A220(activeGameSettingsWorld())
}

func matchTimerEnabledInWorld_40A220(world *server.Server) int32 {
	if world != nil {
		return int32(world.MatchTimer.Enabled_588234)
	}
	return memmap.Int32(0x587000, MatchTimerEnabledOffset_588234)
}

func setDefaultServerPort_40A3C0(value uint32) uint32 {
	if value > 0x800 && value < 0x8000 {
		*(*uint32)(memmap.PtrOff(0x587000, defaultServerPortOffset_58822C)) = value
	}
	return value
}

func setLatencyCompensationReportPendingNative_40A6A0(value int32) int32 {
	*(*uint32)(memmap.PtrOff(0x5D4594, latencyCompensationReportPendingOffset_5D5398)) = uint32(value)
	return value
}

func latencyCompensationReportPendingNative_40A6B0() int32 {
	return int32(*(*uint32)(memmap.PtrOff(0x5D4594, latencyCompensationReportPendingOffset_5D5398)))
}

// GAME.EXE 0040A710 checks the five live key/value pairs in order.
func defaultServerUpdateRate_40A710(connectionType int32) int32 {
	table := memmap.PtrT[[5][8]byte](0x587000, serverConnectionRateTableOffset_588238)
	for _, row := range table {
		if binary.LittleEndian.Uint32(row[:4]) == uint32(connectionType) {
			return int32(binary.LittleEndian.Uint32(row[4:]))
		}
	}
	return 1
}

func DefaultServerUpdateRate_40A710(connectionType int) uint32 {
	return uint32(defaultServerUpdateRate_40A710(int32(connectionType)))
}
