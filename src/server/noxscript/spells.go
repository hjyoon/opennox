package noxscript

import (
	"github.com/opennox/noxscript/ns/asm"
	"github.com/opennox/noxscript/ns/v4/effect"
)

func init() {
	Register(asm.BuiltinEffect, nsEffect)
}

func nsEffect(s VM) int {
	pos2 := s.PopPointf()
	pos := s.PopPointf()
	name := s.PopString()
	dpos := s.DPosf()
	pos = pos.Add(dpos)
	pos2 = pos2.Add(dpos)
	s.NoxScript().Effect(effect.Effect(name), pos, pos2)
	return 0
}
