package opennox

import (
	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

const lesserHealAmountKey52DD50 = "LesserHealAmount"

type lesserHealHooks52DD50[O comparable, A any] struct {
	loadTarget    func(A) O
	getHP         func(O) uint16
	getMaxHP      func(O) uint16
	manaCost      func(spell.ID, int) int
	refundMana    func(O, int)
	balance       func(string) float32
	loadClassLow  func(O) uint8
	loadPlayerCls func(O) uint8
	classHealth   func(uint8) float32
	floatToInt    func(float32) int32
	adjustHP      func(O, int32)
	audio         func(spell.ID, O)
}

// lesserHeal52DD50 preserves GAME.EXE 0052DD50 while allowing object handles
// to use the host pointer width. In particular, SpellAcceptArg.Obj must never
// be decoded through the original PE32 uint32 slot on a 64-bit host.
func lesserHeal52DD50[O comparable, A any](
	spellID spell.ID,
	second, third O,
	arg A,
	hooks lesserHealHooks52DD50[O, A],
) int {
	var nilObject O

	// The original function caches the first target load for MaxHP, but then
	// tests that cached pointer for nil, then reloads the live SpellAcceptArg
	// target for every later use.
	maxTarget := hooks.loadTarget(arg)
	if maxTarget == nilObject {
		return 0
	}
	current := hooks.getHP(hooks.loadTarget(arg))
	if current == hooks.getMaxHP(maxTarget) && second == hooks.loadTarget(arg) {
		hooks.refundMana(third, hooks.manaCost(spellID, 1))
		return 1
	}

	amount := hooks.balance(lesserHealAmountKey52DD50)
	if third != nilObject && hooks.loadClassLow(third)&0x04 != 0 {
		class := hooks.loadPlayerCls(third)
		if class <= uint8(player.Conjurer) {
			// Both operands originate as float32. The x87 multiply is exact at
			// double precision before the original toward-zero binary32 store.
			amount = fireballSpill32_52C790(float64(amount) * float64(hooks.classHealth(class)))
		}
	}

	converted := hooks.floatToInt(amount)
	hooks.adjustHP(hooks.loadTarget(arg), converted)
	hooks.audio(spellID, hooks.loadTarget(arg))
	return 1
}

func castLesserHeal52DD50(
	spellID spell.ID,
	second, third, _ *server.Object,
	arg *server.SpellAcceptArg,
	_ int,
) int {
	s := noxServer
	return lesserHeal52DD50(spellID, second, third, arg, lesserHealHooks52DD50[*server.Object, *server.SpellAcceptArg]{
		loadTarget: func(arg *server.SpellAcceptArg) *server.Object {
			return arg.Obj
		},
		getHP:    server.UnitGetHP4EE780,
		getMaxHP: server.UnitGetMaxHP4EE7A0,
		manaCost: func(id spell.ID, level int) int {
			return s.Spells.ManaCost(id, level)
		},
		refundMana: func(unit *server.Object, amount int) {
			rechargePlayerMana_4FD030(unit, amount)
		},
		balance: s.Balance.Float32,
		loadClassLow: func(unit *server.Object) uint8 {
			return uint8(unit.ObjClass)
		},
		loadPlayerCls: func(unit *server.Object) uint8 {
			return uint8(unit.UpdateDataPlayer().Player.PlayerClass())
		},
		classHealth: func(class uint8) float32 {
			return s.Players.ClassStatsMult(player.Class(class)).Health
		},
		floatToInt: server.X87TruncateSignedDWORD419A70,
		adjustHP: func(target *server.Object, amount int32) {
			legacy.AdjustUnitHP_4EE460(target, int(amount))
		},
		audio: func(id spell.ID, target *server.Object) {
			s.Audio.EventObj(s.Spells.DefByInd(id).GetOnSound(), target, 0, 0)
		},
	})
}
