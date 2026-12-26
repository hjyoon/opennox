package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	eliminationStartFrameOffset_5D5354          = 3520 // GAME.EXE 0x40A97B stores the start frame.
	eliminationDeathStatusReportedOffset_5D5364 = 3536 // GAME.EXE 0x40AA34 records the first death status report.
	suddenDeathPlayerThresholdOffset_5D5328     = 3476 // GAME.EXE 0x40A99C stores SuddenDeathPlayerThreshold.
	suddenDeathLifeTimeOffset_5D4B04            = 0x5D4B04 - 0x5D4594
)

// The original 32-byte body reads frame, start, then FPS. Both arithmetic
// operations wrap at DWORD width, and equality does not satisfy the comparison.
func eliminationGraceElapsedNative_40AA00() int32 {
	frame := gameFrame()
	start := *memmap.PtrUint32(0x5D4594, eliminationStartFrameOffset_5D5354)
	fps := gameFPS()
	return int32(eliminationGraceElapsed_40AA00(frame, start, fps))
}

func eliminationGraceElapsed_40AA00(frame, start, fps uint32) int {
	return bool2int(frame-start > fps*20)
}

// EliminationGraceElapsedInWorld_40AA00 uses the match's frame and tick rate.
func EliminationGraceElapsedInWorld_40AA00(world *server.Server) int {
	if usesSharedMapState(world) {
		return int(eliminationGraceElapsedNative_40AA00())
	}
	return eliminationGraceElapsed_40AA00(world.Frame(), world.Elimination.StartFrame_5D5354, world.TickRate())
}

func eliminationDeathStatusReportedNative_40AA20() int32 {
	return int32(*memmap.PtrUint32(0x5D4594, eliminationDeathStatusReportedOffset_5D5364))
}

func EliminationDeathStatusReportedInWorld_40AA20(world *server.Server) int {
	if usesSharedMapState(world) {
		return int(eliminationDeathStatusReportedNative_40AA20())
	}
	return int(int32(world.Elimination.DeathStatusReported_5D5364))
}

func setEliminationDeathStatusReportedNative_40AA30(value int32) int32 {
	*memmap.PtrUint32(0x5D4594, eliminationDeathStatusReportedOffset_5D5364) = uint32(value)
	return value
}

func SetEliminationDeathStatusReportedInWorld_40AA30(world *server.Server, value int) {
	if usesSharedMapState(world) {
		setEliminationDeathStatusReportedNative_40AA30(int32(value))
		return
	}
	world.Elimination.DeathStatusReported_5D5364 = uint32(value)
}

func suddenDeathPlayerThresholdNative_40AA40() int32 {
	return int32(*memmap.PtrUint32(0x5D4594, suddenDeathPlayerThresholdOffset_5D5328))
}

func SuddenDeathPlayerThresholdInWorld_40AA40(world *server.Server) int {
	if usesSharedMapState(world) {
		return int(suddenDeathPlayerThresholdNative_40AA40())
	}
	return int(int32(world.Elimination.PlayerThreshold_5D5328))
}

// SuddenDeathLifeTimeInWorld_40AA50 reads the lifetime used by the health drain.
func SuddenDeathLifeTimeInWorld_40AA50(world *server.Server) uint32 {
	if usesSharedMapState(world) {
		return memmap.Uint32(0x5D4594, suddenDeathLifeTimeOffset_5D4B04)
	}
	return world.Elimination.LifeTime_5D4B04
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
