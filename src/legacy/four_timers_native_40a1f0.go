package legacy

import (
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	MatchTimerEnabledOffset_588234            = 0x588234 - 0x587000 // GAME.EXE 0040A1F7 stores the enabled DWORD.
	MatchTimerDeadlineMillisOffset_5D5320     = 0x5D5320 - 0x5D4594 // 0040A28A stores the low deadline DWORD.
	matchTimerDeadlineMillisHighOffset_5D5324 = 0x5D5324 - 0x5D4594 // 0040A290 stores the high deadline DWORD.
	GameModeTimeLimitMinutesOffset_5D5340     = 0x5D5340 - 0x5D4594 // 0040A26B reads the selected mode's limit byte.
)

// These operand indices match the retained instruction trace fixtures.
const (
	matchTimerEnabledOperand = iota
	matchTimerDeadlineLowOperand
	matchTimerDeadlineHighOperand
	gameModeTimeLimitMinutesOperand
)

// Field 0 is the live active DWORD, fields 1/2 the deadline low/high DWORDs,
// and field 3 the selected live limit BYTE. The standalone ABI uses the C blobs.
// A before-read observation has no value and must not add a read.
type timerNativeOperand40A1F0 struct {
	Site       uint32
	Field      int
	Address    unsafe.Pointer
	Width      uint32
	Value      uint32
	Write      bool
	Complete   bool
	ValueValid bool
}

// These are declared service reply words, not emulated native CPU registers.
// Clock consumes EDX:EAX; other services consume the entire EAX DWORD.
// Physical native ECX/EDX equivalence is not claimed for the C int entries.
type timerNativeReply40A1F0 struct{ EAX, ECX, EDX uint32 }

type timerNativeObserver40A1F0 struct {
	Operand func(timerNativeOperand40A1F0)
	Service func(site uint32, arguments []uint32) (timerNativeReply40A1F0, bool)
}

type timerNativeObserverFrame40A1F0 struct {
	observer *timerNativeObserver40A1F0
	previous *timerNativeObserverFrame40A1F0
}

// Serial diagnostic scopes only; production has no observer. Nested scopes
// restore in LIFO order. This is not a concurrency facility.
var timerNativeObserverStack40A1F0 *timerNativeObserverFrame40A1F0

func pushTimerNativeObserver40A1F0(observer *timerNativeObserver40A1F0) func() {
	frame := &timerNativeObserverFrame40A1F0{observer: observer, previous: timerNativeObserverStack40A1F0}
	timerNativeObserverStack40A1F0 = frame
	return func() {
		if timerNativeObserverStack40A1F0 != frame {
			panic("timer observer scopes must be restored in LIFO order")
		}
		timerNativeObserverStack40A1F0 = frame.previous
	}
}

func timerNativeObserverCurrent40A1F0() *timerNativeObserver40A1F0 {
	if frame := timerNativeObserverStack40A1F0; frame != nil {
		return frame.observer
	}
	return nil
}

func timerNativeCell40A1F0(world *server.Server, field int, modeRuleIndex uint32) unsafe.Pointer {
	switch field {
	case matchTimerEnabledOperand:
		if world != nil {
			return unsafe.Pointer(&world.MatchTimer.Enabled_588234)
		}
		return memmap.PtrOff(0x587000, MatchTimerEnabledOffset_588234)
	case matchTimerDeadlineLowOperand:
		if world != nil {
			return unsafe.Pointer(&world.MatchTimer.DeadlineLow_5D5320)
		}
		return memmap.PtrOff(0x5D4594, MatchTimerDeadlineMillisOffset_5D5320)
	case matchTimerDeadlineHighOperand:
		if world != nil {
			return unsafe.Pointer(&world.MatchTimer.DeadlineHigh_5D5324)
		}
		return memmap.PtrOff(0x5D4594, matchTimerDeadlineMillisHighOffset_5D5324)
	case gameModeTimeLimitMinutesOperand:
		// Preserve DWORD offset arithmetic. The frozen independent ModeLookup
		// reply domain is indices 0..5; no new bounds guard or clamp is added.
		return memmap.PtrOff(0x5D4594, uintptr(uint32(GameModeTimeLimitMinutesOffset_5D5340)+modeRuleIndex))
	default:
		panic("unknown timer live field")
	}
}

func timerNativeRead40A1F0(world *server.Server, site uint32, field int, modeRuleIndex uint32) uint32 {
	address := timerNativeCell40A1F0(world, field, modeRuleIndex)
	width := uint32(4)
	if field == gameModeTimeLimitMinutesOperand {
		width = 1
	}
	observer := timerNativeObserverCurrent40A1F0()
	if observer != nil && observer.Operand != nil {
		observer.Operand(timerNativeOperand40A1F0{Site: site, Field: field, Address: address, Width: width})
	}
	var value uint32
	if width == 1 {
		value = uint32(*(*byte)(address))
	} else {
		value = *(*uint32)(address)
	}
	if observer != nil && observer.Operand != nil {
		observer.Operand(timerNativeOperand40A1F0{Site: site, Field: field, Address: address, Width: width, Value: value, Complete: true, ValueValid: true})
	}
	return value
}

func timerNativeWrite40A1F0(world *server.Server, site uint32, field int, value uint32) {
	address := timerNativeCell40A1F0(world, field, 0)
	observer := timerNativeObserverCurrent40A1F0()
	if observer != nil && observer.Operand != nil {
		observer.Operand(timerNativeOperand40A1F0{Site: site, Field: field, Address: address, Width: 4, Value: value, Write: true, ValueValid: true})
	}
	*(*uint32)(address) = value
	if observer != nil && observer.Operand != nil {
		observer.Operand(timerNativeOperand40A1F0{Site: site, Field: field, Address: address, Width: 4, Value: value, Write: true, Complete: true, ValueValid: true})
	}
}

func timerNativeService40A1F0(world *server.Server, site uint32, arguments ...uint32) timerNativeReply40A1F0 {
	if observer := timerNativeObserverCurrent40A1F0(); observer != nil && observer.Service != nil {
		// Declared memory effects may change live cells, but the original
		// cached/pushed argument words do not become mutable callback inputs.
		if reply, handled := observer.Service(site, append([]uint32(nil), arguments...)); handled {
			return reply
		}
	}
	switch site {
	case 0x40A1FD:
		// The C helper canonicalizes its own bool. Handled raw replies above
		// remain unmodified, including nonzero values with a zero low byte.
		return timerNativeReply40A1F0{EAX: rawDefaultDamageGameFlagsNative4E0B30(arguments[0])}
	case 0x40A20F:
		return timerNativeReply40A1F0{EAX: uint32(sendMatchTimerStatusInWorld_4D8F50(world, gameFrame, int32(arguments[0]), int32(arguments[1])))}
	case 0x40A252:
		return timerNativeReply40A1F0{EAX: uint32(noxflags.GetGame())}
	case 0x40A258:
		// The caller's pushed DWORD is observed above before the existing
		// helper's public signed-short input conversion.
		return timerNativeReply40A1F0{EAX: uint32(gameModeRuleIndex_409A70(int16(arguments[0])))}
	case 0x40A233, 0x40A262, 0x40A311:
		// Consume the existing full-width Go clock. The old unrelated public
		// C.uint nox_platform_get_ticks export is deliberately unchanged.
		clock := PlatformTicks()
		return timerNativeReply40A1F0{EAX: uint32(clock), EDX: uint32(clock >> 32)}
	default:
		panic("unknown timer service site")
	}
}

// GAME.EXE 0040A1F0 (PE32 file offset 0xA1F0) stores the enabled word and sends a host report.
func setMatchTimerEnabledNative_40A1F0(enabled int32) int32 {
	return setMatchTimerEnabledInWorld_40A1F0(activeGameSettingsWorld(), true, enabled)
}

func setMatchTimerEnabledInWorld_40A1F0(world *server.Server, active bool, enabled int32) int32 {
	const remoteRecipients = server.ImportantExcludeRecipient | server.HostPlayerIndex
	enabledWord := uint32(enabled)
	timerNativeWrite40A1F0(world, 0x40A1F7, matchTimerEnabledOperand, enabledWord)
	if !active {
		if world.NetStr.IsListening() {
			return sendMatchTimerStatusInWorld_4D8F50(world, world.Frame, remoteRecipients, enabled)
		}
		return 0
	}
	result := timerNativeService40A1F0(world, 0x40A1FD, uint32(noxflags.GameHost)).EAX
	if result != 0 {
		result = timerNativeService40A1F0(world, 0x40A20F, remoteRecipients, enabledWord).EAX
	}
	return int32(result)
}

// GAME.EXE 0040A230 (PE32 file offset 0xA230) subtracts the low clock DWORD from the low deadline DWORD.
func matchTimerRemainingMillisNative_40A230() int32 {
	return MatchTimerRemainingMillisInWorld_40A230(activeGameSettingsWorld())
}

// MatchTimerRemainingMillisInWorld_40A230 reads the given world's deadline.
func MatchTimerRemainingMillisInWorld_40A230(world *server.Server) int32 {
	clock := timerNativeService40A1F0(world, 0x40A233)
	deadlineLow := timerNativeRead40A1F0(world, 0x40A23A, matchTimerDeadlineLowOperand, 0)
	return int32(deadlineLow - clock.EAX)
}

// GAME.EXE 0040A250 (PE32 file offset 0xA250) resets the deadline from the selected mode's minute limit.
func resetMatchTimerDeadlineFromModeLimitNative_40A250() int64 {
	return resetMatchTimerDeadlineFromModeLimitInWorld_40A250(activeGameSettingsWorld())
}

func resetMatchTimerDeadlineFromModeLimitInWorld_40A250(world *server.Server) int64 {
	gameFlags := timerNativeService40A1F0(world, 0x40A252).EAX
	modeRuleIndex := timerNativeService40A1F0(world, 0x40A258, gameFlags).EAX
	clock := timerNativeService40A1F0(world, 0x40A262)
	limitMinutes := timerNativeRead40A1F0(world, 0x40A26B, gameModeTimeLimitMinutesOperand, modeRuleIndex)
	// Original LEA/SHL operations are DWORD arithmetic followed by CDQ.
	durationMillis := int64(int32(limitMinutes * 60_000))
	deadlineMillis := (uint64(clock.EDX)<<32 | uint64(clock.EAX)) + uint64(durationMillis)
	timerNativeWrite40A1F0(world, 0x40A28A, matchTimerDeadlineLowOperand, uint32(deadlineMillis))
	timerNativeWrite40A1F0(world, 0x40A290, matchTimerDeadlineHighOperand, uint32(deadlineMillis>>32))
	return durationMillis
}

// GAME.EXE 0040A310 (PE32 file offset 0xA310) applies the signed time remaining to the local clock.
func setMatchTimerDeadlineFromRemainingMillisNative_40A310(remainingMillis int32) int64 {
	return setMatchTimerDeadlineFromRemainingMillisInWorld_40A310(activeGameSettingsWorld(), remainingMillis)
}

func setMatchTimerDeadlineFromRemainingMillisInWorld_40A310(world *server.Server, remainingMillis int32) int64 {
	clock := timerNativeService40A1F0(world, 0x40A311)
	// Original CDQ sign-extends the raw input DWORD before ADD/ADC.
	durationMillis := int64(remainingMillis)
	deadlineMillis := (uint64(clock.EDX)<<32 | uint64(clock.EAX)) + uint64(durationMillis)
	timerNativeWrite40A1F0(world, 0x40A323, matchTimerDeadlineLowOperand, uint32(deadlineMillis))
	timerNativeWrite40A1F0(world, 0x40A329, matchTimerDeadlineHighOperand, uint32(deadlineMillis>>32))
	return durationMillis
}
