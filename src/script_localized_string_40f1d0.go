package opennox

import (
	"strings"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/internal/legacycrt"
)

const (
	classicScriptSourceFile_5C341C = "CScrFunc.c"
	unloadedStringTableText_58D65C = "***FATAL*** String Manager failed to initilaized properly"
)

// lookupClassicScriptText_40F1D0 selects the text and optional audio filename
// using one logic RNG sample for entries with multiple variants. The
// missing-label path at 0040F2C2 returns the original string. GAME.EXE
// PE32 file offset 0x00F1D0.
func lookupClassicScriptText_40F1D0(world *Server, scriptKey string) strman.Variant {
	text := world.Strings()
	if !text.Loaded() {
		return strman.Variant{Str: unloadedStringTableText_58D65C}
	}
	scriptKey, _, _ = strings.Cut(scriptKey, "\x00")
	label := scriptKey
	if !strings.ContainsRune(label, ':') {
		label = classicScriptSourceFile_5C341C + ":" + label
	}
	entry, found := text.Get(strman.ID(label))
	if !found || len(entry.Vals) == 0 ||
		legacycrt.ASCIINameKey_407B00(label) != legacycrt.ASCIINameKey_407B00(string(entry.ID)) {
		return strman.Variant{Str: scriptKey}
	}
	variantIndex := 0
	if len(entry.Vals) > 1 {
		variantIndex = int(world.RandomInt415FA0(0, int32(len(entry.Vals)-1)))
	}
	return entry.Vals[variantIndex]
}
