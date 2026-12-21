package opennox

import "github.com/opennox/libs/strman"

const classicScriptSourceFile_5C341C = "CScrFunc.c"

// lookupClassicScriptText_40F1D0 selects the text and optional audio filename
// using one logic RNG sample for entries with multiple variants. The
// missing-label path at 0040F2C2 returns the original string. GAME.EXE
// PE32 file offset 0x00F1D0.
func lookupClassicScriptText_40F1D0(world *Server, scriptKey string) strman.Variant {
	return world.OriginalLocalizedVariant_40F1D0(scriptKey, classicScriptSourceFile_5C341C)
}
