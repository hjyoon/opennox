package opennox

import (
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/server/noxscript"
)

// setScriptBomberSpells_516B40 resolves the target and checks its bomber
// subclass before looking up the three names. GAME.EXE PE32 offset 0x116B40.
func setScriptBomberSpells_516B40(vm noxscript.VM) int {
	script := vm.(*noxScript)
	thirdName := script.PopU32()
	secondName := script.PopU32()
	firstName := script.PopU32()
	bomber := script.ScriptToObject(int(script.PopI32()))
	if !isScriptBomber_516B69(bomber) {
		return 0
	}
	spellSlots := [...]spell.ID{
		spell.ParseID(script.GetString(firstName)),
		spell.ParseID(script.GetString(secondName)),
		spell.ParseID(script.GetString(thirdName)),
	}
	script.s.replaceBomberGlyph_516A80(bomber, spellSlots[:])
	return 0
}
