package legacy

import (
	"runtime"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	defaultServerPortOffset_58822C                = 4652 // GAME.EXE 0040A439 reads the fallback port.
	latencyCompensationReportPendingOffset_5D5398 = 3588 // GAME.EXE 0x40A6A4 stores the pending report word.
)

// GAME.EXE 0040A180 (PE32 file offset 0xA180) loads the mode's time-limit minute byte.
func gameModeTimeLimitMinutes_40A180(modeFlags int16) uint8 {
	modeRuleIndex := gameModeRuleIndex_409A70(modeFlags)
	return memmap.Uint8(0x5D4594, GameModeTimeLimitMinutesOffset_5D5340+uintptr(modeRuleIndex))
}

// GAME.EXE 0040A220 (PE32 file offset 0xA220) returns the raw timer enabled word.
func matchTimerEnabledNative_40A220() int32 {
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

// The sealed original checks five live key/value pairs in order. A duplicate
// key returns the first payload; an absent key returns the raw DWORD 1.
func findConnectionTypeUpdateRate_40A710(connectionType int32, table unsafe.Pointer) int32 {
	for index := 0; index < 5; index++ {
		if *(*uint32)(unsafe.Add(table, 8*index)) == uint32(connectionType) {
			rate := *(*uint32)(unsafe.Add(table, 8*index+4))
			runtime.KeepAlive(table)
			return int32(rate)
		}
	}
	runtime.KeepAlive(table)
	return 1
}

func defaultServerUpdateRate_40A710(connectionType int32) int32 {
	return findConnectionTypeUpdateRate_40A710(connectionType, memmap.PtrOff(0x587000, 4664))
}

func DefaultServerUpdateRate_40A710(connectionType int) uint32 {
	return uint32(defaultServerUpdateRate_40A710(int32(connectionType)))
}
