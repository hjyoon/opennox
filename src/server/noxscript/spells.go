package noxscript

import (
	"github.com/opennox/noxscript/ns/asm"
	"github.com/opennox/noxscript/ns/v4/effect"
	nsp "github.com/opennox/noxscript/ns/v4/spell"
)

func init() {
	Register(asm.BuiltinEffect, nsEffect)
	Register(asm.BuiltinTrapSpells, nsTrapSpells)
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

func nsTrapSpells(s VM) int {
	sp3 := nsp.Spell(s.PopString())
	sp2 := nsp.Spell(s.PopString())
	sp1 := nsp.Spell(s.PopString())
	obj := s.PopObjectNS()
	if obj != nil {
		obj.TrapSpells(sp1, sp2, sp3)
	}
	return 0
}
