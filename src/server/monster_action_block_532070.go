package server

import (
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/common/unit/ai"
)

// MonsterActionBlockRuntime532070 supplies the remaining shield query above
// the server package without narrowing the unit pointer to the PE32 ABI.
type MonsterActionBlockRuntime532070 struct {
	TestShield func(*Object) int
}

type monsterActionBlockHooks532070 struct {
	frame      func() uint32
	tickRate   func() uint32
	testShield func(*Object) int
	pop        func() int
	push       func(ai.ActionType, ...any) *AIStackItem
}

// monsterActionBlockAttack532070 restores GAME.EXE 00532070. The current
// stack item is intentionally cached across TestShield, while the subclass is
// read after Pop: both details are observable in the original instruction
// order. Frame arithmetic and expiry comparison retain uint32 wrap semantics.
func monsterActionBlockAttack532070(unit *Object, hooks monsterActionBlockHooks532070) bool {
	if unit == nil || unit.UpdateData == nil || !unit.Class().Has(object.ClassMonster) ||
		hooks.frame == nil || hooks.tickRate == nil || hooks.testShield == nil || hooks.pop == nil || hooks.push == nil {
		return false
	}
	update := unit.UpdateDataMonster()
	index := int(update.AIStackIndex)
	if index < 0 || index >= len(update.AIStack) {
		return false
	}
	head := &update.AIStack[index]
	monsterActionBlockAttackRaw532070(unit, head, hooks)
	return true
}

func monsterActionBlockAttackRaw532070(unit *Object, head *AIStackItem, hooks monsterActionBlockHooks532070) uint8 {
	if hooks.testShield(unit) != 0 {
		halfRate := hooks.tickRate() >> 1
		head.Args[0] = uintptr(hooks.frame() + halfRate)
	}
	frame := hooks.frame()
	deadline := head.ArgU32(0)
	if frame > deadline {
		hooks.pop()
		subclass := unit.ObjSubClass
		if !subclass.AsMonster().Has(object.MonsterNPC) {
			return uint8(uintptr(unsafe.Pointer(hooks.push(ai.ACTION_BLOCK_FINISH))))
		}
		return uint8(subclass)
	}
	return uint8(deadline)
}

// MonsterActionBlockAttack532070 binds the restored shield-block action to
// the live frame clock and native-width action stack.
func (s *Server) MonsterActionBlockAttack532070(unit *Object, runtime MonsterActionBlockRuntime532070) bool {
	return monsterActionBlockAttack532070(unit, s.monsterActionBlockHooks532070(unit, runtime))
}

// MonsterActionBlockAttackRaw532070 preserves the original public char return
// for valid native action records: deadline, live subclass, or push pointer low
// byte. The ordinary handled-bool API keeps its existing preflight guards.
func (s *Server) MonsterActionBlockAttackRaw532070(unit *Object, runtime MonsterActionBlockRuntime532070) uint8 {
	update := unit.UpdateDataMonster()
	head := &update.AIStack[int(update.AIStackIndex)]
	return monsterActionBlockAttackRaw532070(unit, head, s.monsterActionBlockHooks532070(unit, runtime))
}

func (s *Server) monsterActionBlockHooks532070(unit *Object, runtime MonsterActionBlockRuntime532070) monsterActionBlockHooks532070 {
	return monsterActionBlockHooks532070{
		frame:      s.Frame,
		tickRate:   s.TickRate,
		testShield: runtime.TestShield,
		pop:        unit.MonsterPopAction,
		push:       unit.MonsterPushAction,
	}
}

func monsterActionBlockTerminal5320E0(unit *Object, pop func() int) bool {
	if unit == nil || unit.UpdateData == nil || !unit.Class().Has(object.ClassMonster) || pop == nil {
		return false
	}
	monsterActionTerminal5320E0(unit, pop)
	return true
}

// The three terminal callbacks return the unit's low byte while waiting and
// PopAction's low byte after completion. Ordinary dispatch discards that char,
// but public C callers retain the original ABI. No pointer used for a read is
// narrowed to the original PE32 width.
func monsterActionTerminal5320E0(unit *Object, pop func() int) uint8 {
	if unit.UpdateDataMonster().AnimationFinished != 0 {
		return uint8(pop())
	}
	return uint8(uintptr(unit.CObj()))
}

// MonsterActionTerminal5320E0 implements the identical original shield-finish,
// weapon-block and dying-update roots through their native object records.
func MonsterActionTerminal5320E0(unit *Object) uint8 {
	return monsterActionTerminal5320E0(unit, unit.MonsterPopAction)
}

// MonsterActionBlockFinish5320E0 restores GAME.EXE 005320E0.
func (s *Server) MonsterActionBlockFinish5320E0(unit *Object) bool {
	return monsterActionBlockTerminal5320E0(unit, unit.MonsterPopAction)
}

// MonsterActionWeaponBlock532110 restores GAME.EXE 00532110, whose behavior
// is identical to the shield-block finish action.
func (s *Server) MonsterActionWeaponBlock532110(unit *Object) bool {
	return monsterActionBlockTerminal5320E0(unit, unit.MonsterPopAction)
}
