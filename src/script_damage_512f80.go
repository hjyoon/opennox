package opennox

import (
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// popScriptDamageOperands reads the four PE32 stack words in the order used
// at GAME.EXE 00512F87 and 00513017.
func popScriptDamageOperands(vm noxscript.VM) (targetID, sourceID, amount int, damageType object.DamageType) {
	damageType = object.DamageType(vm.PopI32())
	amount = int(vm.PopI32())
	sourceID = int(vm.PopI32())
	targetID = int(vm.PopI32())
	return targetID, sourceID, amount, damageType
}

// nsDamage_512F80 resolves the target before looking up the attacking object.
// GAME.EXE PE32 file offset 0x112F80.
func nsDamage_512F80(vm noxscript.VM) int {
	script := vm.(*noxScript)
	targetID, sourceID, amount, damageType := popScriptDamageOperands(vm)
	if target := script.ScriptToObject(targetID); target != nil {
		attackingObject := script.ScriptToObject(sourceID)
		asObjectS(target).DoDamage(attackingObject, amount, damageType)
	}
	return 0
}

// nsGroupDamage_513010 resolves the attacking object once and passes the raw
// group index to the original group walker. GAME.EXE PE32 file offset 0x113010.
func nsGroupDamage_513010(vm noxscript.VM) int {
	script := vm.(*noxScript)
	groupIndex, sourceID, amount, damageType := popScriptDamageOperands(vm)
	attackingObject := script.ScriptToObject(sourceID)
	group := script.s.MapGroups.GroupByIndex_57C0A0(groupIndex)
	script.s.ForEachGroup502670(group, server.MapGroupObjects, func(value any) {
		target := value.(*server.Object)
		asObjectS(target).DoDamage(attackingObject, amount, damageType)
	})
	return 0
}
