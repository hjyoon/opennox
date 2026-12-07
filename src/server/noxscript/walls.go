package noxscript

import (
	"image"

	"github.com/opennox/libs/common"
	"github.com/opennox/noxscript/ns/asm"
	"github.com/opennox/noxscript/ns/v4"
)

func init() {
	Register(asm.BuiltinNoWallSound, setScriptWallSoundSuppression_516960)

	Register(asm.BuiltinWall, lookupScriptWall_511EB0)
	Register(asm.BuiltinWallOpen, openScriptWall_511F50)
	Register(asm.BuiltinWallClose, closeScriptWall_512040)
	Register(asm.BuiltinWallToggle, toggleScriptWall_512130)
	Register(asm.BuiltinWallBreak, nsWallBreak)

	Register(asm.BuiltinWallGroup, lookupWallGroupHandle_5149E0)
	Register(asm.BuiltinWallGroupOpen, WallGroupOpen)
	Register(asm.BuiltinWallGroupClose, WallGroupClose)
	Register(asm.BuiltinWallGroupToggle, WallGroupToggle)
	Register(asm.BuiltinWallGroupBreak, WallGroupBreak)
}

// popScriptWall sign-extends X and zero-extends Y from the packed word,
// as at GAME.EXE 00511F55 through 00511F61.
func popScriptWall(vm VM) ns.WallObj {
	wallHandle := vm.PopI32()
	return vm.NoxScript().Wall(int(wallHandle>>16), int(uint16(wallHandle)))
}

// setScriptWallSoundSuppression_516960 represents the original DWORD at
// 0081B12C by its nonzero test. GAME.EXE PE32 file offset 0x116960.
func setScriptWallSoundSuppression_516960(vm VM) int {
	suppress := vm.PopBool()
	vm.NoxScript().NoWallSound(suppress)
	return 0
}

// lookupScriptWall_511EB0 uses the qualifier DWORDs at 009795D8 and
// 009795DC. Each axis wraps before signed division by the grid step.
// GAME.EXE PE32 file offset 0x111EB0.
func lookupScriptWall_511EB0(vm VM) int {
	grid := vm.PopPoint()
	if offset := vm.DPos(); offset != (image.Point{}) {
		const gridStep = int32(common.GridStep)
		grid.X = int((gridStep*int32(grid.X) + int32(offset.X)) / gridStep)
		grid.Y = int((gridStep*int32(grid.Y) + int32(offset.Y)) / gridStep)
	}
	vm.PushHandleNS(vm.NoxScript().Wall(grid.X, grid.Y))
	return 0
}

// lookupWallGroupHandle_5149E0 resolves a qualified map group of wall kind.
// GAME.EXE PE32 file offset 0x1149E0.
func lookupWallGroupHandle_5149E0(vm VM) int {
	groupName := popQualifiedScriptName(vm)
	vm.PushHandleNS(vm.NoxScript().WallGroup(groupName))
	return 0
}

// GAME.EXE PE32 file offset 0x111F50.
func openScriptWall_511F50(vm VM) int {
	if w := popScriptWall(vm); w != nil {
		w.Enable(false)
	}
	return 0
}

// GAME.EXE PE32 file offset 0x112040.
func closeScriptWall_512040(vm VM) int {
	if w := popScriptWall(vm); w != nil {
		w.Enable(true)
	}
	return 0
}

// GAME.EXE PE32 file offset 0x112130.
func toggleScriptWall_512130(vm VM) int {
	if w := popScriptWall(vm); w != nil {
		w.Toggle()
	}
	return 0
}

func nsWallBreak(s VM) int {
	if w := popScriptWall(s); w != nil {
		w.Destroy()
	}
	return 0
}

func WallGroupOpen(s VM) int {
	if g := s.PopWallGroupNS(); g != nil {
		g.Enable(false)
	}
	return 0
}

func WallGroupClose(s VM) int {
	if g := s.PopWallGroupNS(); g != nil {
		g.Enable(true)
	}
	return 0
}

func WallGroupToggle(s VM) int {
	if g := s.PopWallGroupNS(); g != nil {
		g.Toggle()
	}
	return 0
}

func WallGroupBreak(s VM) int {
	if g := s.PopWallGroupNS(); g != nil {
		g.Destroy()
	}
	return 0
}
