package opennox

import (
	"github.com/opennox/opennox/v1/server"
	"github.com/opennox/opennox/v1/server/noxscript"
)

// visitScriptGroupWalls_50271D walks the supplied group as walls. The PE32
// wall branch visits its grid entries before resolving their X words as groups.
func (s *noxScript) visitScriptGroupWalls_50271D(group *server.MapGroup, visit func(scriptWall)) int {
	s.s.ForEachGroup502670(group, server.MapGroupWalls, func(member any) {
		visit(s.s.wallForScript(member.(*server.Wall)))
	})
	return 0
}

// GAME.EXE PE32 file offset 0x112010. Uses the open callback at 00511F80.
func openScriptWallGroup_512010(vm noxscript.VM) int {
	script := vm.(*noxScript)
	return script.visitScriptGroupWalls_50271D(script.PopGroup(), scriptWall.openScriptedSecretWall_511F80)
}

// GAME.EXE PE32 file offset 0x112100. Uses the close callback at 00512070.
func closeScriptWallGroup_512100(vm noxscript.VM) int {
	script := vm.(*noxScript)
	return script.visitScriptGroupWalls_50271D(script.PopGroup(), scriptWall.closeScriptedSecretWall_512070)
}

// GAME.EXE PE32 file offset 0x112260. Uses the toggle callback at 00512160.
func toggleScriptWallGroup_512260(vm noxscript.VM) int {
	script := vm.(*noxScript)
	return script.visitScriptGroupWalls_50271D(script.PopGroup(), scriptWall.toggleScriptedSecretWall_512160)
}

// GAME.EXE PE32 file offset 0x1122F0. Uses the break callback at 005122C0.
func breakScriptWallGroup_5122F0(vm noxscript.VM) int {
	script := vm.(*noxScript)
	return script.visitScriptGroupWalls_50271D(script.PopGroup(), scriptWall.Destroy)
}
