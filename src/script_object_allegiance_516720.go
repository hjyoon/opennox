package opennox

import (
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// readScriptHostHandle_513460 reads the script ID of the unit in player slot
// 31. GAME.EXE PE32 file offset 0x113460.
func readScriptHostHandle_513460(vm noxscript.VM) int {
	script := vm.(*noxScript)
	var hostHandle int32
	if host := script.s.Players.ByInd(server.HostPlayerIndex); host != nil && host.PlayerUnit != nil {
		hostHandle = host.PlayerUnit.ScriptIDVal
	}
	script.PushI32(hostHandle)
	return 0
}

// makeScriptObjectFriendly_516720 resolves the host record before the target.
// GAME.EXE PE32 file offset 0x116720.
func makeScriptObjectFriendly_516720(vm noxscript.VM) int {
	script := vm.(*noxScript)
	host := script.s.Players.ByInd(server.HostPlayerIndex)
	target := script.PopObject()
	if target == nil {
		return 0
	}
	var hostUnit *server.Object
	if host != nil {
		hostUnit = host.PlayerUnit
	}
	script.s.ScriptMakeFriendly516720(hostUnit, target)
	return 0
}

// makeScriptObjectEnemy_516760 clears the target's migration bit and owner.
// GAME.EXE PE32 file offset 0x116760.
func makeScriptObjectEnemy_516760(vm noxscript.VM) int {
	script := vm.(*noxScript)
	script.s.ScriptMakeEnemy516760(script.PopObject())
	return 0
}

// becomeScriptPet_5167D0 assigns the unit to the active host and marks it
// for creature monitoring. GAME.EXE PE32 file offset 0x1167D0.
func becomeScriptPet_5167D0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	host := script.s.Players.ByInd(server.HostPlayerIndex)
	pet := script.PopObject()
	if pet != nil && host != nil && host.PlayerUnit != nil {
		legacy.Nox_xxx_unitBecomePet_4E7B00(host.PlayerUnit, pet)
	}
	return 0
}

// releaseScriptPet_516810 removes monitoring and ownership for the target.
// GAME.EXE PE32 file offset 0x116810.
func releaseScriptPet_516810(vm noxscript.VM) int {
	script := vm.(*noxScript)
	host := script.s.Players.ByInd(server.HostPlayerIndex)
	pet := script.PopObject()
	if pet != nil && host != nil && host.PlayerUnit != nil {
		legacy.UnitBecomeEnemy_4E7B60(host.PlayerUnit, pet)
	}
	return 0
}

// isScriptObjectSummoned_516C30 reads the Summoned bit in monster update data
// at PE32 +0x5A0. GAME.EXE PE32 file offset 0x116C30.
func isScriptObjectSummoned_516C30(vm noxscript.VM) int {
	script := vm.(*noxScript)
	unit := script.PopObject()
	script.PushBool(unit != nil && unit.Class().Has(object.ClassMonster) &&
		unit.UpdateDataMonster().StatusFlags.Has(object.MonStatusSummoned))
	return 0
}
