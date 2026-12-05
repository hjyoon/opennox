package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	eliminationStartFrameOffset_5D5354          = 3520 // GAME.EXE 0x40A97B stores the start frame.
	eliminationDeathStatusReportedOffset_5D5364 = 3536 // GAME.EXE 0x40AA34 records the first death status report.
	suddenDeathPlayerThresholdOffset_5D5328     = 3476 // GAME.EXE 0x40A99C stores SuddenDeathPlayerThreshold.
)

// The original 32-byte body reads frame, start, then FPS. Both arithmetic
// operations wrap at DWORD width, and equality does not satisfy the comparison.
func eliminationGraceElapsedNative_40AA00() int32 {
	frame := gameFrame()
	start := *memmap.PtrUint32(0x5D4594, eliminationStartFrameOffset_5D5354)
	fps := gameFPS()
	if frame-start > fps*20 {
		return 1
	}
	return 0
}

func eliminationDeathStatusReportedNative_40AA20() int32 {
	return int32(*memmap.PtrUint32(0x5D4594, eliminationDeathStatusReportedOffset_5D5364))
}

func setEliminationDeathStatusReportedNative_40AA30(value int32) int32 {
	*memmap.PtrUint32(0x5D4594, eliminationDeathStatusReportedOffset_5D5364) = uint32(value)
	return value
}

func suddenDeathPlayerThresholdNative_40AA40() int32 {
	return int32(*memmap.PtrUint32(0x5D4594, suddenDeathPlayerThresholdOffset_5D5328))
}

// GAME.EXE 0040AAB3 checks this word for players with status bit 0x100.
const matchReentryAllowedOffset_5D5348 = 3508

func setMatchReentryAllowed_40AA60(value int32) int32 {
	*memmap.PtrUint32(0x5D4594, matchReentryAllowedOffset_5D5348) = uint32(value)
	return value
}

func wolServiceCallsDisabledWord_5D707C() unsafe.Pointer {
	return unsafe.Pointer(&worldWordStorage.wolServiceCallsDisabled_5D707C)
}

func enableWOLServiceCalls_40E090() {
	worldWordStorage.wolServiceCallsDisabled_5D707C = 0
}
