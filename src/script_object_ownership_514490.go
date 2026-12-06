package opennox

import (
	"iter"

	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// ownershipGroupMembers reads the direct item list at GAME.EXE 005144E3 and
// 00514533. Each item word is resolved as a live object extent, for any group kind.
func (s *noxScript) ownershipGroupMembers(group *server.MapGroup) iter.Seq[*server.Object] {
	return func(yield func(*server.Object) bool) {
		for item := group.First(); item != nil; item = item.Next() {
			if member := s.s.Objs.GetObjectByInd(item.IndexOrWallX()); member != nil && !yield(member) {
				return
			}
		}
	}
}

// setScriptObjectOwner_514490 resolves the owner before the target and invokes
// 004EC290 even for an absent owner. GAME.EXE PE32 file offset 0x114490.
func setScriptObjectOwner_514490(vm noxscript.VM) int {
	script := vm.(*noxScript)
	targetHandle := int(script.PopI32())
	owner := script.PopObject()
	target := script.ScriptToObject(targetHandle)
	script.s.ObjSetOwner(owner, target)
	return 0
}

// setScriptObjectGroupOwner_5144C0 sets the owner of each live direct member.
// GAME.EXE PE32 file offset 0x1144C0.
func setScriptObjectGroupOwner_5144C0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	groupIndex := int(script.PopI32())
	owner := script.PopObject()
	targets := script.s.MapGroups.GroupByIndex_57C0A0(groupIndex)
	for target := range script.ownershipGroupMembers(targets) {
		script.s.ObjSetOwner(owner, target)
	}
	return 0
}

// setScriptObjectOwners_514510 resolves the owner group before looking up the
// target. GAME.EXE PE32 file offset 0x114510.
func setScriptObjectOwners_514510(vm noxscript.VM) int {
	script := vm.(*noxScript)
	targetHandle := int(script.PopI32())
	owners := script.PopGroup()
	if owners == nil {
		return 0
	}
	target := script.ScriptToObject(targetHandle)
	for owner := range script.ownershipGroupMembers(owners) {
		script.s.ObjSetOwner(owner, target)
	}
	return 0
}

// setScriptObjectGroupOwners_514570 walks owners first and targets second.
// GAME.EXE PE32 file offset 0x114570.
func setScriptObjectGroupOwners_514570(vm noxscript.VM) int {
	script := vm.(*noxScript)
	targetGroupIndex := int(script.PopI32())
	owners := script.PopGroup()
	targets := script.s.MapGroups.GroupByIndex_57C0A0(targetGroupIndex)
	if owners == nil || targets == nil {
		return 0
	}
	for owner := range script.ownershipGroupMembers(owners) {
		for target := range script.ownershipGroupMembers(targets) {
			script.s.ObjSetOwner(owner, target)
		}
	}
	return 0
}

// isScriptObjectOwnedBy_5145F0 tests the lower operand's chain against the
// parent handle at the top of the stack. GAME.EXE PE32 file offset 0x1145F0.
func isScriptObjectOwnedBy_5145F0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	ownerHandle := int(script.PopI32())
	targetHandle := int(script.PopI32())
	owner := script.ScriptToObject(ownerHandle)
	target := script.ScriptToObject(targetHandle)
	script.PushBool(target.HasOwner(owner))
	return 0
}

// isScriptObjectGroupOwnedBy_514630 tests the single subject against every
// live group member as an owner. GAME.EXE PE32 file offset 0x114630.
func isScriptObjectGroupOwnedBy_514630(vm noxscript.VM) int {
	script := vm.(*noxScript)
	groupIndex := int(script.PopI32())
	targetHandle := int(script.PopI32())
	owners := script.s.MapGroups.GroupByIndex_57C0A0(groupIndex)
	if owners == nil {
		return 0
	}
	target := script.ScriptToObject(targetHandle)
	for owner := range script.ownershipGroupMembers(owners) {
		if !target.HasOwner(owner) {
			script.PushBool(false)
			return 0
		}
	}
	script.PushBool(true)
	return 0
}

// isScriptObjectOwnedByAny_5146B0 verifies the same owner for every live
// member of the lower operand's group. GAME.EXE PE32 file offset 0x1146B0.
func isScriptObjectOwnedByAny_5146B0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	ownerHandle := int(script.PopI32())
	targets := script.PopGroup()
	if targets == nil {
		return 0
	}
	owner := script.ScriptToObject(ownerHandle)
	for target := range script.ownershipGroupMembers(targets) {
		if !target.HasOwner(owner) {
			script.PushBool(false)
			return 0
		}
	}
	script.PushBool(true)
	return 0
}

// isScriptObjectGroupOwnedByAny_514730 checks every live target-owner pair
// until a check fails. GAME.EXE PE32 file offset 0x114730.
func isScriptObjectGroupOwnedByAny_514730(vm noxscript.VM) int {
	script := vm.(*noxScript)
	ownerGroupIndex := int(script.PopI32())
	targetGroupIndex := int(script.PopI32())
	owners := script.s.MapGroups.GroupByIndex_57C0A0(ownerGroupIndex)
	targets := script.s.MapGroups.GroupByIndex_57C0A0(targetGroupIndex)
	if targets == nil || owners == nil {
		return 0
	}
	for owner := range script.ownershipGroupMembers(owners) {
		for target := range script.ownershipGroupMembers(targets) {
			if !target.HasOwner(owner) {
				script.PushBool(false)
				return 0
			}
		}
	}
	script.PushBool(true)
	return 0
}

// clearScriptObjectOwner_5147E0 resolves the handle and invokes 004EC300.
// GAME.EXE PE32 file offset 0x1147E0.
func clearScriptObjectOwner_5147E0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	script.s.ObjClearOwner(script.PopObject())
	return 0
}
