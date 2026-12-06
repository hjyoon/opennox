package noxscript

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/opennox/libs/player"
	"github.com/opennox/noxscript/ns/asm"
	"github.com/opennox/noxscript/ns/v4"
)

func init() {
	Register(asm.BuiltinStopScript, nsStopScript_512C10)
	Register(asm.BuiltinIntToString, nsIntToString_512EA0)
	Register(asm.BuiltinFloatToString, nsFloatToString_512ED0)
	Register(asm.BuiltinRandom, nsRandomInt)
	Register(asm.BuiltinRandomFloat, nsRandomFloat)
	Register(asm.BuiltinDistance, nsDistance)

	Register(asm.BuiltinEndGame, nsEndGame)
	Register(asm.BuiltinImmediateBlind, nsImmediateBlind)
	Register(asm.BuiltinChangeScore, nsChangeScore)
	Register(asm.BuiltinGetScore, nsGetScore)
	Register(asm.BuiltinWideScreen, nsWideScreen)
	Register(asm.BuiltinAutoSave, nsAutoSave)
	Register(asm.BuiltinDeathScreen, nsDeathScreen)
	Register(asm.BuiltinStartupScreen, nsStartupScreen)
	Register(asm.BuiltinPrint, nsPrint)
	Register(asm.BuiltinPrintToAll, nsPrintToAll)
	Register(asm.BuiltinBlind, nsBlind)
	Register(asm.BuiltinUnBlind, nsUnBlind)
	Register(asm.BuiltinSetQuestStatus, nsSetQuestStatus)
	Register(asm.BuiltinSetQuestStatusFloat, nsSetQuestStatusFloat)
	Register(asm.BuiltinGetQuestStatus, nsGetQuestStatus)
	Register(asm.BuiltinGetQuestStatusFloat, nsGetQuestStatusFloat)
	Register(asm.BuiltinResetQuestStatus, nsResetQuestStatus)
	Register(asm.BuiltinJournalEntry, nsJournalEntry)
	Register(asm.BuiltinJournalDelete, nsJournalDelete)
	Register(asm.BuiltinJournalEdit, nsJournalEdit)
	Register(asm.BuiltinGetCharacterData, nsGetCharacterData)
	Register(asm.BuiltinSetHalberd, nsSetHalberd)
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

func nsRandomFloat(s VM) int {
	max := s.PopF32()
	min := s.PopF32()
	val := s.NoxScript().RandomFloat(min, max)
	s.PushF32(val)
	return 0
}

func nsRandomInt(s VM) int {
	max := int(s.PopU32())
	min := int(s.PopU32())
	val := s.NoxScript().Random(min, max)
	s.PushI32(int32(val))
	return 0
}

func nsEndGame(s VM) int {
	v := player.Class(s.PopI32())
	s.NoxScript().EndGame(v)
	return 0
}

func nsImmediateBlind(s VM) int {
	s.NoxScript().ImmediateBlind()
	return 0
}

func nsChangeScore(s VM) int {
	val := int(s.PopU32())
	u := s.PopObjectNS()
	if u == nil {
		return 0
	}
	u.ChangeScore(val)
	return 0
}

func nsGetScore(s VM) int {
	u := s.PopObjectNS()
	if u == nil {
		s.PushU32(0)
		return 0
	}
	v := u.GetScore()
	s.PushI32(int32(v))
	return 0
}

func nsWideScreen(s VM) int {
	s.NoxScript().WideScreen(s.PopBool())
	return 0
}

func nsAutoSave(s VM) int {
	s.NoxScript().AutoSave()
	return 0
}

func nsDistance(s VM) int {
	p2 := s.PopPointf()
	p1 := s.PopPointf()
	s.PushF32(float32(p2.Sub(p1).Len()))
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

func nsPrint(s VM) int {
	strID := s.PopString()
	s.NoxScript().Print(strID)
	return 0
}

func nsPrintToAll(s VM) int {
	strID := s.PopString()
	s.NoxScript().PrintToAll(strID)
	return 0
}

func nsUnBlind(s VM) int {
	s.NoxScript().UnBlind()
	return 0
}

func nsBlind(s VM) int {
	s.NoxScript().Blind()
	return 0
}

func nsSetQuestStatus(s VM) int {
	name := s.PopString()
	value := int(s.PopI32())
	s.NoxScript().SetQuestStatus(value, name)
	return 0
}

func nsSetQuestStatusFloat(s VM) int {
	name := s.PopString()
	value := s.PopF32()
	s.NoxScript().SetQuestStatusFloat(value, name)
	return 0
}

func nsGetQuestStatus(s VM) int {
	name := s.PopString()
	value := s.NoxScript().GetQuestStatus(name)
	s.PushI32(int32(value))
	return 0
}

func nsGetQuestStatusFloat(s VM) int {
	name := s.PopString()
	value := s.NoxScript().GetQuestStatusFloat(name)
	s.PushF32(value)
	return 0
}

func nsResetQuestStatus(s VM) int {
	name := s.PopString()
	s.NoxScript().ResetQuestStatus(name)
	return 0
}

func nsSetHalberd(s VM) int {
	upgrade := ns.HalberdLevel(s.PopI32())
	s.NoxScript().SetHalberd(upgrade)
	return 0
}

func nsJournalEntry(s VM) int {
	typ := ns.EntryType(s.PopI32())
	msg := s.PopString()
	obj := s.PopObjectNS()
	s.NoxScript().JournalEntry(obj, msg, typ)
	return 0
}

func nsJournalDelete(s VM) int {
	msg := s.PopString()
	obj := s.PopObjectNS()
	s.NoxScript().JournalDelete(obj, msg)
	return 0
}

func nsJournalEdit(s VM) int {
	typ := ns.EntryType(s.PopI32())
	msg := s.PopString()
	obj := s.PopObjectNS()
	s.NoxScript().JournalEdit(obj, msg, typ)
	return 0
}

func nsGetCharacterData(s VM) int {
	fld := int(s.PopI32())
	val := s.NoxScript().GetCharacterData(fld)
	s.PushI32(int32(val))
	return 0
}
