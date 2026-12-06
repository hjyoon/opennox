package noxscript

import (
	"github.com/opennox/noxscript/ns/asm"
	ns4 "github.com/opennox/noxscript/ns/v4"
	"github.com/opennox/noxscript/ns/v4/enchant"
	"github.com/opennox/noxscript/ns/v4/spell"
)

func init() {
	Register(asm.BuiltinObjectGroup, lookupObjectGroupHandle_514940)
	Register(asm.BuiltinGroupCreateMover, nsGroupCreateMover)
	Register(asm.BuiltinRaiseZombieGroup, nsRaiseZombieGroup)
	Register(asm.BuiltinZombieGroupStayDown, nsZombieStayDownGroup)
	Register(asm.BuiltinGroupEnchant, nsGroupEnchant)
	Register(asm.BuiltinGroupAwardSpell, nsGroupAwardSpell)
}

// lookupObjectGroupHandle_514940 resolves a qualified map group of object kind.
// GAME.EXE PE32 file offset 0x114940.
func lookupObjectGroupHandle_514940(vm VM) int {
	groupName := popQualifiedScriptName(vm)
	vm.PushHandleNS(vm.NoxScript().ObjectGroup(groupName))
	return 0
}

func nsGroupCreateMover(s VM) int {
	speed := s.PopF32()
	wp := s.PopWaypointNS()
	g := s.PopObjGroupNS()
	if g != nil {
		g.CreateMover(wp, speed)
	}
	return 0
}

func nsRaiseZombieGroup(s VM) int {
	if g := s.PopObjGroupNS(); g != nil {
		g.RaiseZombie()
	}
	return 0
}

func nsZombieStayDownGroup(s VM) int {
	if g := s.PopObjGroupNS(); g != nil {
		g.ZombieStayDown()
	}
	return 0
}

func nsGroupEnchant(s VM) int {
	sec := float64(s.PopF32())
	name := s.PopString()
	g := s.PopObjGroupNS()
	if g != nil {
		g.Enchant(enchant.Enchant(name), ns4.Seconds(sec))
	}
	return 0
}

func nsGroupAwardSpell(s VM) int {
	name := s.PopString()
	g := s.PopObjGroupNS()
	if g != nil {
		g.AwardSpell(spell.Spell(name))
	}
	return 0
}
