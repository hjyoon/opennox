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
	Register(asm.BuiltinGroupAggressionLevel, nsSetAggressionLevelGroup)
	Register(asm.BuiltinGroupRetreatLevel, nsSetRetreatLevelGroup)
	Register(asm.BuiltinGroupResumeLevel, nsSetResumeLevelGroup)
	Register(asm.BuiltinGroupRunAway, nsGroupRunAway)
	Register(asm.BuiltinCreatureGroupGuard, nsGroupGuard)
	Register(asm.BuiltinGroupPauseObject, nsGroupPause)
	Register(asm.BuiltinGroupHitLocation, nsGroupHitLocation)
	Register(asm.BuiltinGroupHitFarLocation, nsGroupHitFarLocation)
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

func nsSetAggressionLevelGroup(vm VM) int {
	v := vm.PopF32()
	g := vm.PopObjGroupNS()
	if g != nil {
		g.AggressionLevel(v)
	}
	return 0
}

func nsSetRetreatLevelGroup(vm VM) int {
	v := vm.PopF32()
	g := vm.PopObjGroupNS()
	if g != nil {
		g.RetreatLevel(v)
	}
	return 0
}

func nsSetResumeLevelGroup(vm VM) int {
	v := vm.PopF32()
	g := vm.PopObjGroupNS()
	if g != nil {
		g.ResumeLevel(v)
	}
	return 0
}

func nsGroupRunAway(vm VM) int {
	dt := vm.PopU32()
	targ := vm.PopObjectNS()
	g := vm.PopObjGroupNS()
	if targ != nil && g != nil {
		g.Flee(targ, ns4.Frames(int(dt)))
	}
	return 0
}

func nsGroupGuard(vm VM) int {
	dist := vm.PopF32()
	p2 := vm.PopPointf()
	p1 := vm.PopPointf()
	g := vm.PopObjGroupNS()
	if g != nil {
		g.Guard(p1, p2, dist)
	}
	return 0
}

func nsGroupPause(vm VM) int {
	dt := vm.PopU32()
	g := vm.PopObjGroupNS()
	if g != nil {
		g.Pause(ns4.Frames(int(dt)))
	}
	return 0
}

func nsGroupHitLocation(vm VM) int {
	pos := vm.PopPointf()
	g := vm.PopObjGroupNS()
	if g != nil {
		g.HitMelee(pos)
	}
	return 0
}

func nsGroupHitFarLocation(vm VM) int {
	pos := vm.PopPointf()
	g := vm.PopObjGroupNS()
	if g != nil {
		g.HitRanged(pos)
	}
	return 0
}
