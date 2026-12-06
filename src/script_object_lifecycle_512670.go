package opennox

import (
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// The classic group operations pass the raw group from 0057C0A0 to the
// walker at 00502670, which checks the kind at each visited group.
func (s *noxScript) applyScriptObjectGroupOperation(visit func(*server.Object)) int {
	group := s.PopGroup()
	s.s.ForEachGroup502670(group, server.MapGroupObjects, func(member any) {
		visit(member.(*server.Object))
	})
	return 0
}

// enableScriptObjectGroup_512690 uses the enable callback at 005126C0.
// GAME.EXE PE32 file offset 0x112690.
func enableScriptObjectGroup_512690(vm noxscript.VM) int {
	return vm.(*noxScript).applyScriptObjectGroupOperation(legacy.TurnObjectOn_4E75B0)
}

// disableScriptObjectGroup_512750 uses the disable callback at 00512780.
// GAME.EXE PE32 file offset 0x112750.
func disableScriptObjectGroup_512750(vm noxscript.VM) int {
	return vm.(*noxScript).applyScriptObjectGroupOperation(legacy.TurnObjectOff_4E7600)
}

// toggleScriptObjectGroup_512810 uses the toggle callback at 00512840.
// GAME.EXE PE32 file offset 0x112810.
func toggleScriptObjectGroup_512810(vm noxscript.VM) int {
	return vm.(*noxScript).applyScriptObjectGroupOperation(func(target *server.Object) {
		legacy.ToggleObject_4E7650(target)
	})
}

// deleteScriptObjectGroup_5128D0 queues each visited member through the
// callback at 00512900. GAME.EXE PE32 file offset 0x1128D0.
func deleteScriptObjectGroup_5128D0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	return script.applyScriptObjectGroupOperation(script.s.DelayedDelete)
}
