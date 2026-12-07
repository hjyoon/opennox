package noxscript

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/opennox/libs/player"
	"github.com/opennox/noxscript/ns/asm"
)

func init() {
	Register(asm.BuiltinStopScript, nsStopScript_512C10)
	Register(asm.BuiltinIntToString, nsIntToString_512EA0)
	Register(asm.BuiltinFloatToString, nsFloatToString_512ED0)

	Register(asm.BuiltinEndGame, nsEndGame)
	Register(asm.BuiltinImmediateBlind, showScriptBlackScreen_516C20)
	Register(asm.BuiltinWideScreen, nsWideScreen)
	Register(asm.BuiltinAutoSave, queueClassicCoopAutosave_516400)
	Register(asm.BuiltinDeathScreen, nsDeathScreen)
	Register(asm.BuiltinStartupScreen, nsStartupScreen)
	Register(asm.BuiltinBlind, fadeScriptScreenToBlack_515220)
	Register(asm.BuiltinUnBlind, fadeScriptScreenFromBlack_515200)
	Register(asm.BuiltinSetQuestStatus, storeScriptQuestInteger_514BE0)
	Register(asm.BuiltinSetQuestStatusFloat, storeScriptQuestFloat_514C10)
	Register(asm.BuiltinGetQuestStatus, readScriptQuestInteger_514C40)
	Register(asm.BuiltinGetQuestStatusFloat, readScriptQuestFloat_514C60)
	Register(asm.BuiltinResetQuestStatus, resetScriptQuestStatus_514C90)
}

// GAME.EXE PE32 file offset 0x112C10. The interpreter exits the current
// function when a builtin returns one.
func nsStopScript_512C10(_ VM) int { return 1 }

// nsIntToString_512EA0 formats a signed DWORD in base ten. GAME.EXE PE32 file
// offset 0x112EA0.
func nsIntToString_512EA0(s VM) int {
	value := s.PopI32()
	s.PushString(strconv.FormatInt(int64(value), 10))
	return 0
}

// nsFloatToString_512ED0 promotes a binary32 and passes it to the original
// CRT's %f formatter. GAME.EXE PE32 file offset 0x112ED0.
func nsFloatToString_512ED0(s VM) int {
	s.PushString(formatClassicScriptFloat(s.PopU32()))
	return 0
}

func formatClassicScriptFloat(word uint32) string {
	const infinity = 0x7f800000
	absWord := word & 0x7fffffff
	sign := ""
	if absWord != word {
		sign = "-"
	}
	switch {
	case absWord == 0:
		return "0.000000"
	case absWord == infinity:
		return sign + "1.#INF00"
	case word == 0xffc00000:
		return "-1.#IND00"
	case absWord > infinity:
		// The x87 load quiets signaling NaNs before the CRT sees them.
		return sign + "1.#QNAN0"
	}

	value := float64(math.Float32frombits(absWord))
	if value < 1<<23 {
		// Scaling a binary32 by one million is exact in binary64. The
		// original CRT rounds decimal ties away from zero.
		const decimalScale = 1_000_000
		scaled := uint64(math.Round(value * decimalScale))
		return fmt.Sprintf("%s%d.%06d", sign, scaled/decimalScale, scaled%decimalScale)
	}
	if value < 1e17 {
		// Binary32 values at or above 2^23 have no fractional part.
		return sign + strconv.FormatUint(uint64(value), 10) + ".000000"
	}
	// The CRT produces at most 17 significant decimal digits, then pads
	// the rest of the integer and fractional places with zeroes.
	const fractionalDigits = 16
	scientific := strconv.FormatFloat(value, 'e', fractionalDigits, 64)
	mantissa, exponentText, _ := strings.Cut(scientific, "e+")
	exponent, _ := strconv.Atoi(exponentText)
	whole, fraction, _ := strings.Cut(mantissa, ".")
	return sign + whole + fraction + strings.Repeat("0", exponent-fractionalDigits) + ".000000"
}

func nsEndGame(s VM) int {
	v := player.Class(s.PopI32())
	s.NoxScript().EndGame(v)
	return 0
}

// showScriptBlackScreen_516C20 calls the menu-layer blackout at
// GAME.EXE 0044E0B0. PE32 file offset 0x116C20.
func showScriptBlackScreen_516C20(s VM) int {
	s.NoxScript().ImmediateBlind()
	return 0
}

func nsWideScreen(s VM) int {
	s.NoxScript().WideScreen(s.PopBool())
	return 0
}

// queueClassicCoopAutosave_516400 requests the AUTOSAVE slot when
// cooperative mode is active. GAME.EXE PE32 file offset 0x116400.
func queueClassicCoopAutosave_516400(s VM) int {
	s.NoxScript().AutoSave()
	return 0
}

func nsDeathScreen(s VM) int {
	s.NoxScript().DeathScreen(int(s.PopU32()))
	return 0
}

func nsStartupScreen(s VM) int {
	s.NoxScript().StartupScreen(int(s.PopU32()))
	return 0
}

// fadeScriptScreenFromBlack_515200 enables world drawing before starting
// a 25-frame gameplay fade. PE32 file offset 0x115200.
func fadeScriptScreenFromBlack_515200(s VM) int {
	s.NoxScript().UnBlind()
	return 0
}

// fadeScriptScreenToBlack_515220 schedules a 25-frame gameplay fade and
// suppresses the world when it ends. PE32 file offset 0x115220.
func fadeScriptScreenToBlack_515220(s VM) int {
	s.NoxScript().Blind()
	return 0
}

// storeScriptQuestInteger_514BE0 forwards the signed DWORD at GAME.EXE
// 00514BF6 to the integer setter. PE32 file offset 0x114BE0.
func storeScriptQuestInteger_514BE0(vm VM) int {
	key := vm.PopString()
	value := vm.PopI32()
	vm.NoxScript().SetQuestStatus(int(value), key)
	return 0
}

// storeScriptQuestFloat_514C10 passes the binary32 operand word to
// 005006B0. GAME.EXE PE32 file offset 0x114C10.
func storeScriptQuestFloat_514C10(vm VM) int {
	key := vm.PopString()
	value := vm.PopF32()
	vm.NoxScript().SetQuestStatusFloat(value, key)
	return 0
}

// readScriptQuestInteger_514C40 pushes the stored DWORD returned by
// 00500750. GAME.EXE PE32 file offset 0x114C40.
func readScriptQuestInteger_514C40(vm VM) int {
	key := vm.PopString()
	value := vm.NoxScript().GetQuestStatus(key)
	vm.PushI32(int32(value))
	return 0
}

// readScriptQuestFloat_514C60 pushes the binary32 result of the original
// x87 load and spill. GAME.EXE PE32 file offset 0x114C60.
func readScriptQuestFloat_514C60(vm VM) int {
	key := vm.PopString()
	value := vm.NoxScript().GetQuestStatusFloat(key)
	vm.PushF32(value)
	return 0
}

// resetScriptQuestStatus_514C90 passes the key or wildcard pattern to
// 005007E0. GAME.EXE PE32 file offset 0x114C90.
func resetScriptQuestStatus_514C90(vm VM) int {
	pattern := vm.PopString()
	vm.NoxScript().ResetQuestStatus(pattern)
	return 0
}
