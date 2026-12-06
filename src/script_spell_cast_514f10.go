package opennox

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// castScriptSpellObjectToObject_514F10 checks the caster before resolving
// the target handle. GAME.EXE PE32 file offset 0x114F10.
func castScriptSpellObjectToObject_514F10(vm noxscript.VM) int {
	script := vm.(*noxScript)
	targetHandle := int(script.PopI32())
	casterHandle := int(script.PopI32())
	spellID := spell.ParseID(script.PopString())
	if !spellID.Valid() {
		return 0
	}
	caster := script.ScriptToObject(casterHandle)
	if caster == nil || caster.Flags().HasAny(object.FlagDestroyed|object.FlagDead) {
		return 0
	}
	target := script.ScriptToObject(targetHandle)
	if target == nil {
		return 0
	}
	targetPosition := target.WorldPosition
	caster.FacingDirection = server.ScriptSpellAimDirection_514F67(caster.WorldPosition, targetPosition)
	script.s.CastSpellByUser4FDD20(spellID, caster, &server.SpellAcceptArg{Obj: target, Pos: targetPosition})
	return 0
}

// castScriptSpellObjectToLocation_514FC0 accepts any object returned by the
// script handle resolver. GAME.EXE PE32 file offset 0x114FC0.
func castScriptSpellObjectToLocation_514FC0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	targetPosition := script.PopPointf()
	casterHandle := int(script.PopI32())
	spellID := spell.ParseID(script.PopString())
	if !spellID.Valid() {
		return 0
	}
	if caster := script.ScriptToObject(casterHandle); caster != nil {
		caster.FacingDirection = server.ScriptSpellAimDirection_514F67(caster.WorldPosition, targetPosition)
		script.s.CastSpellByUser4FDD20(spellID, caster, &server.SpellAcceptArg{Pos: targetPosition})
	}
	return 0
}

// castScriptSpellLocationToObject_515060 moves ImaginaryCaster to the supplied
// origin and aims from that coordinate. GAME.EXE PE32 file offset 0x115060.
func castScriptSpellLocationToObject_515060(vm noxscript.VM) int {
	script := vm.(*noxScript)
	targetHandle := int(script.PopI32())
	sourcePosition := script.PopPointf()
	spellID := spell.ParseID(script.PopString())
	if !spellID.Valid() {
		return 0
	}
	target := script.ScriptToObject(targetHandle)
	if target == nil {
		return 0
	}
	legacy.Nox_xxx_unitMove_4E7010(scriptSpellCaster_753914, sourcePosition)
	targetPosition := target.WorldPosition
	direction := server.ScriptSpellAimDirection_514F67(sourcePosition, targetPosition)
	caster := scriptSpellCaster_753914
	caster.FacingDirection = direction
	script.s.CastSpellByUser4FDD20(spellID, caster, &server.SpellAcceptArg{Obj: target, Pos: targetPosition})
	return 0
}

// castScriptSpellLocationToLocation_515130 moves ImaginaryCaster and aims
// from the requested origin. At 00515194 the two move arguments are still
// on the stack when the destination is loaded. GAME.EXE PE32 offset 0x115130.
func castScriptSpellLocationToLocation_515130(vm noxscript.VM) int {
	script := vm.(*noxScript)
	targetPosition := script.PopPointf()
	sourcePosition := script.PopPointf()
	spellID := spell.ParseID(script.PopString())
	if !spellID.Valid() {
		return 0
	}
	legacy.Nox_xxx_unitMove_4E7010(scriptSpellCaster_753914, sourcePosition)
	direction := server.ScriptSpellAimDirection_514F67(sourcePosition, targetPosition)
	caster := scriptSpellCaster_753914
	caster.FacingDirection = direction
	script.s.CastSpellByUser4FDD20(spellID, caster, &server.SpellAcceptArg{Pos: targetPosition})
	return 0
}
