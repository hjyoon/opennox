package noxscript

import (
	"image"

	"github.com/opennox/libs/common"
	"github.com/opennox/noxscript/ns/asm"
	"github.com/opennox/noxscript/ns/v4"
)

func init() {
	Register(asm.BuiltinNoWallSound, setScriptWallSoundSuppression_516960)

	Register(asm.BuiltinWall, nsGetWall)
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

func nsGetWall(s VM) int {
	p := s.PopPoint()
	if dp := s.DPos(); dp != (image.Point{}) {
		p.X = (common.GridStep*p.X + dp.X) / common.GridStep
		p.Y = (common.GridStep*p.Y + dp.Y) / common.GridStep
	}
	s.PushHandleNS(s.NoxScript().Wall(p.X, p.Y))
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
