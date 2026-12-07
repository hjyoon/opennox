package opennox

import (
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// guardScriptObject_515600 supplies the guard origin, facing point and sight
// range to 00515680. GAME.EXE PE32 file offset 0x115600.
func guardScriptObject_515600(vm noxscript.VM) int {
	script := vm.(*noxScript)
	sightRange := script.PopF32()
	facingPoint := script.PopPointf()
	origin := script.PopPointf()
	if unit := script.PopObject(); unit != nil {
		script.s.MonsterGoPatrol515680(unit, origin, facingPoint, sightRange)
	}
	return 0
}

// guardScriptObjectGroup_515700 visits the raw group with the same guard
// request for each member. GAME.EXE PE32 file offset 0x115700.
func guardScriptObjectGroup_515700(vm noxscript.VM) int {
	script := vm.(*noxScript)
	sightRange := script.PopF32()
	facingPoint := script.PopPointf()
	origin := script.PopPointf()
	return script.visitScriptGroupObjects_502670(script.PopGroup(), func(unit *server.Object) {
		script.s.MonsterGoPatrol515680(unit, origin, facingPoint, sightRange)
	})
}

// setScriptObjectAggression_515950 applies the script value through 00515980.
// GAME.EXE PE32 file offset 0x115950.
func setScriptObjectAggression_515950(vm noxscript.VM) int {
	script := vm.(*noxScript)
	level := script.PopF32()
	if unit := script.PopObject(); unit != nil {
		unit.SetAggression(level)
	}
	return 0
}

// setScriptObjectGroupAggression_5159B0 visits the raw group with the value
// consumed by 00515980. GAME.EXE PE32 file offset 0x1159B0.
func setScriptObjectGroupAggression_5159B0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	level := script.PopF32()
	return script.visitScriptGroupObjects_502670(script.PopGroup(), func(unit *server.Object) {
		unit.SetAggression(level)
	})
}

// scriptMeleeAttackAtPosition_5159E0 forwards the two script coordinates to
// 00515A30. GAME.EXE PE32 file offset 0x1159E0.
func scriptMeleeAttackAtPosition_5159E0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	targetPosition := script.PopPointf()
	if unit := script.PopObject(); unit != nil {
		script.s.MonsterScriptHitMelee515A30(unit, targetPosition)
	}
	return 0
}

// scriptGroupMeleeAttackAtPosition_515AE0 supplies a position to the raw
// group's melee attack callback. GAME.EXE PE32 file offset 0x115AE0.
func scriptGroupMeleeAttackAtPosition_515AE0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	targetPosition := script.PopPointf()
	return script.visitScriptGroupObjects_502670(script.PopGroup(), func(unit *server.Object) {
		script.s.MonsterScriptHitMelee515A30(unit, targetPosition)
	})
}

// scriptMissileAttackAtPosition_515B30 forwards the two script coordinates to
// 00515B80. GAME.EXE PE32 file offset 0x115B30.
func scriptMissileAttackAtPosition_515B30(vm noxscript.VM) int {
	script := vm.(*noxScript)
	targetPosition := script.PopPointf()
	if unit := script.PopObject(); unit != nil {
		script.s.MonsterScriptHitMissile515B80(unit, targetPosition)
	}
	return 0
}

// scriptGroupMissileAttackAtPosition_515BF0 supplies a position to the raw
// group's missile attack callback. GAME.EXE PE32 file offset 0x115BF0.
func scriptGroupMissileAttackAtPosition_515BF0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	targetPosition := script.PopPointf()
	return script.visitScriptGroupObjects_502670(script.PopGroup(), func(unit *server.Object) {
		script.s.MonsterScriptHitMissile515B80(unit, targetPosition)
	})
}

// setScriptObjectRetreatLevel_515DF0 supplies a health threshold to 00515E20.
// GAME.EXE PE32 file offset 0x115DF0.
func setScriptObjectRetreatLevel_515DF0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	healthFraction := script.PopF32()
	if unit := script.PopObject(); unit != nil {
		unit.SetRetreatLevel(healthFraction)
	}
	return 0
}

// setScriptObjectGroupRetreatLevel_515E50 writes the retreat threshold in
// each eligible group member. GAME.EXE PE32 file offset 0x115E50.
func setScriptObjectGroupRetreatLevel_515E50(vm noxscript.VM) int {
	script := vm.(*noxScript)
	healthFraction := script.PopF32()
	return script.visitScriptGroupObjects_502670(script.PopGroup(), func(unit *server.Object) {
		unit.SetRetreatLevel(healthFraction)
	})
}

// setScriptObjectResumeLevel_515E80 supplies a health threshold to 00515EB0.
// GAME.EXE PE32 file offset 0x115E80.
func setScriptObjectResumeLevel_515E80(vm noxscript.VM) int {
	script := vm.(*noxScript)
	healthFraction := script.PopF32()
	if unit := script.PopObject(); unit != nil {
		unit.SetRegroupLevel(healthFraction)
	}
	return 0
}

// setScriptObjectGroupResumeLevel_515EE0 writes the resume threshold in each
// eligible group member. GAME.EXE PE32 file offset 0x115EE0.
func setScriptObjectGroupResumeLevel_515EE0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	healthFraction := script.PopF32()
	return script.visitScriptGroupObjects_502670(script.PopGroup(), func(unit *server.Object) {
		unit.SetRegroupLevel(healthFraction)
	})
}

// fleeScriptObjectFromTarget_515F10 resolves the threat before looking up the
// actor and forwards the original duration word. GAME.EXE PE32 0x115F10.
func fleeScriptObjectFromTarget_515F10(vm noxscript.VM) int {
	script := vm.(*noxScript)
	durationFrames := int(script.PopI32())
	threatHandle := int(script.PopI32())
	unitHandle := int(script.PopI32())
	threat := script.ScriptToObject(threatHandle)
	if threat == nil {
		return 0
	}
	if unit := script.ScriptToObject(unitHandle); unit != nil {
		script.s.MonsterScriptFleeFrom515F70(unit, threat, durationFrames)
	}
	return 0
}

// fleeScriptObjectGroupFromTarget_516000 resolves the threat before traversing
// the raw group, with the threat and duration as callback arguments. PE32 0x116000.
func fleeScriptObjectGroupFromTarget_516000(vm noxscript.VM) int {
	script := vm.(*noxScript)
	durationFrames := int(script.PopI32())
	threatHandle := int(script.PopI32())
	groupIndex := int(script.PopI32())
	threat := script.ScriptToObject(threatHandle)
	if threat == nil {
		return 0
	}
	group := script.s.MapGroups.GroupByIndex_57C0A0(groupIndex)
	return script.visitScriptGroupObjects_502670(group, func(unit *server.Object) {
		script.s.MonsterScriptFleeFrom515F70(unit, threat, durationFrames)
	})
}

// pauseScriptObject_516060 passes the duration word to 00516090.
// GAME.EXE PE32 file offset 0x116060.
func pauseScriptObject_516060(vm noxscript.VM) int {
	script := vm.(*noxScript)
	durationFrames := int(script.PopI32())
	if unit := script.PopObject(); unit != nil {
		script.s.MonsterScriptPause516090(unit, durationFrames)
	}
	return 0
}

// pauseScriptObjectGroup_5160F0 visits the raw group with the duration word
// consumed by 00516090. GAME.EXE PE32 file offset 0x1160F0.
func pauseScriptObjectGroup_5160F0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	durationFrames := int(script.PopI32())
	return script.visitScriptGroupObjects_502670(script.PopGroup(), func(unit *server.Object) {
		script.s.MonsterScriptPause516090(unit, durationFrames)
	})
}

// isScriptObjectHostileTo_5161C0 resolves the observer before the attacker.
// GAME.EXE PE32 file offset 0x1161C0.
func isScriptObjectHostileTo_5161C0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	attackerHandle := int(script.PopI32())
	observer := script.PopObject()
	attacker := script.ScriptToObject(attackerHandle)
	script.PushBool(observer != nil && attacker != nil && script.s.IsEnemyTo(observer, attacker))
	return 0
}
