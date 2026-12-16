package legacy

import (
	"runtime"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type playerAttackDeadline538960 uint8

const (
	attackKeepDeadline538960 playerAttackDeadline538960 = iota
	attackFullDeadline538960
	attackImmediateDeadline538960
)

type meleeAnimation538960 struct {
	mask      uint32
	animation int
	missSound sound.ID
	damage    uint8
	disabled  uint32
	hammer    bool
}

var meleeAnimations538960 = [...]meleeAnimation538960{
	{0x200, 28, 880, 0, 0, false},
	{0x100, 27, 881, 0, 0, false},
	{0x400, 37, 881, 0, 0, false},
	{0x4000, 39, 882, 2, 1, true},
	{0x800, 26, 884, 2, 1, false},
	{0x3000, 35, 883, 0, 1, false},
}

type playerMeleeAttack538960 struct {
	unit     *server.Object
	weapon   *server.Object
	modifier *server.Modifier
	update   *server.PlayerUpdateData
	stored   *uint8
	previous uint8
	strength int32
}

func (a *playerMeleeAttack538960) prepare() bool {
	if a.weapon == nil {
		return true
	}
	a.modifier = GetServer().S().Modif.WeaponDefinitionByType_413250(int(a.weapon.TypeInd))
	if a.modifier == nil {
		return false
	}
	a.weapon.WorldPosition = a.unit.WorldPosition
	a.weapon.PreviousPosition = a.unit.WorldPosition
	return true
}

func (a *playerMeleeAttack538960) frame(animation int, schedule playerAttackDeadline538960) (current uint8, count int) {
	count, duration := playerAnimFrames4F9F90(animation)
	if a.update != nil && a.update.NextAttackFrame == 0 && schedule != attackKeepDeadline538960 {
		deadline := gameFrame()
		if schedule == attackFullDeadline538960 {
			deadline += uint32(count * (duration + 1))
		}
		a.update.NextAttackFrame = deadline
	}
	return uint8((gameFrame() - a.unit.StateFrame) / uint32(duration+1)), count
}

func (a *playerMeleeAttack538960) finish(current uint8, count int) int {
	return playerAttackProjectileFinish538960(current, count, a.stored)
}

func (a *playerMeleeAttack538960) newMiddleFrame(current uint8, count int) bool {
	return int(current) == count/2 && current > a.previous
}

func (a *playerMeleeAttack538960) ability() (result int, handled bool) {
	unit := a.unit
	if GetServer().S().Abils.HasAbilityExecution_4FC250(unit, 2) && GetServer().S().Abils.AbilityEffectActiveFlag_4FC3E0(unit, 2) != 0 {
		current, frames := a.frame(46, attackKeepDeadline538960)
		if a.previous == 2 && current == 3 {
			playerAttackWarcryNative538960(unit)
		}
		if int(current) >= frames {
			GetServer().S().Abils.DeactivateAbilityEffect_4FC440(unit, 2)
		}
		return a.finish(current, frames), true
	}
	if GetServer().S().Abils.HasAbilityExecution_4FC250(unit, 1) {
		if unitBuffTestLegacy4FF350(unit, 25) != 0 || unitBuffTestLegacy4FF350(unit, 5) != 0 {
			return 0, true
		}
		current, frames := a.frame(45, attackKeepDeadline538960)
		playerAttackBerserkNative538960(unit)
		if int(current) >= frames-1 {
			current = 0
		}
		return a.finish(current, frames), true
	}
	return 0, false
}

func traceMeleeAttack538960(attack server.PlayerAttackData538330) bool {
	// Modifiers receive this temporary record through legacy callbacks.
	// Keep the record in native memory and pin any Go-owned arguments.
	var pinned runtime.Pinner
	pinned.Pin(attack.Owner)
	if attack.Weapon != nil {
		pinned.Pin(attack.Weapon)
	}
	defer pinned.Unpin()
	record, free := alloc.New(server.PlayerAttackData538330{})
	defer free()
	*record = attack
	if attack.Weapon != nil && attack.Weapon.InitData != nil {
		GetServer().S().ItemApplyAttackEffect538840(attack.Weapon, attack.Owner, unsafe.Pointer(record))
	}
	var trace server.PlayerAttackTraceState538330
	return trace.Trace(attack.Owner, record, playerAttackTraceRuntime538330()) != 0
}

func (a *playerMeleeAttack538960) sound(id sound.ID) {
	GetServer().S().Audio.EventObj(id, a.unit, 0, 0)
}

func (a *playerMeleeAttack538960) punch(animation uint8) int {
	current, frames := a.frame(int(animation), attackFullDeadline538960)
	if int(current) >= frames {
		var damage server.BoltDamageModifierValues4EF1E0
		if animation >= 23 {
			damage.Minimum = 5
		}
		if animation >= 23 && animation <= 25 {
			damage.Coefficient = 0.04
		}
		if animation == 25 {
			damage.Minimum = 10
		}
		value := GetServer().S().CalcBoltDamageValues4EF1E0(a.strength, damage)
		if !traceMeleeAttack538960(server.PlayerAttackData538330{
			Damage: float32(value), DamageType: 10, Radius: a.unit.Shape.Circle.Radius + 20,
			Owner: a.unit, Position: a.unit.WorldPosition, DirectionMask: 1,
		}) {
			a.sound(879)
		}
	}
	return a.finish(current, frames)
}

func (a *playerMeleeAttack538960) hit(damageType uint8, allowOverlapTargets uint32, miss sound.ID) {
	damage := GetServer().S().CalcBoltDamage4EF1E0(a.strength, a.modifier)
	if !traceMeleeAttack538960(server.PlayerAttackData538330{
		Damage: float32(damage), DamageType: damageType, Radius: a.unit.Shape.Circle.Radius + a.modifier.Range,
		Owner: a.unit, Position: a.unit.WorldPosition, AllowOverlapTargets: allowOverlapTargets, Weapon: a.weapon, DirectionMask: 1,
	}) {
		a.sound(miss)
	}
}

func (a *playerMeleeAttack538960) hammer() {
	const hammerDirectionsOffset_5B6658 = 0x5B6658 - 0x587000
	direction := uintptr(hammerDirectionsOffset_5B6658 + 8*int(int16(a.unit.FacingDirection)))
	cosine := memmap.Float32(0x587000, direction)
	sine := memmap.Float32(0x587000, direction+4)
	impact := hammerImpactPoint_539703(a.unit.WorldPosition, cosine, sine)
	damage := GetServer().S().CalcBoltDamage4EF1E0(a.strength, a.modifier)
	traceMeleeAttack538960(server.PlayerAttackData538330{
		Damage: legacycrt.Float32TowardZero(damage), DamageType: 2, Radius: a.modifier.Range,
		Owner: a.unit, Position: impact,
		AllowOverlapTargets: 1, Weapon: a.weapon, DirectionMask: 1,
	})
	GetServer().S().EarthquakeFromNative4D9110(&a.unit.WorldPosition, hammerQuakeMagnitude_539767(a.strength))
	a.sound(882)
}

// hammerImpactPoint_539703 keeps the direction product and the world position
// in x87 precision until the coordinate store. PE32 file offset 0x139703.
func hammerImpactPoint_539703(origin types.Pointf, cosine, sine float32) types.Pointf {
	const reach = 35 // GAME.EXE binary32 at 00583BB4.
	x := legacycrt.Add53TowardZero(float64(cosine)*reach, float64(origin.X))
	y := legacycrt.Add53TowardZero(float64(sine)*reach, float64(origin.Y))
	return types.Ptf(legacycrt.Float32TowardZero(x), legacycrt.Float32TowardZero(y))
}

// 00539774 stores the scaled strength as binary32 for the gameplay FISTP.
func hammerQuakeMagnitude_539767(strength int32) int32 {
	const scale = float32(0.1) // GAME.EXE binary32 at 00583BB0.
	scaled := legacycrt.Mul53TowardZero(float64(strength), float64(scale))
	return server.X87TruncateSignedDWORD419A70(legacycrt.Float32TowardZero(scaled))
}

func (a *playerMeleeAttack538960) staff(equipment uint32) int {
	data := a.weapon.UseData.AsWand()
	animation := 29
	if equipment&0x8000 == 0 {
		if data == nil {
			return 0
		}
		if data.Flags&2 == 0 {
			animation = 31
		}
	}
	schedule := attackFullDeadline538960
	if animation == 31 {
		schedule = attackImmediateDeadline538960
	}
	current, frames := a.frame(animation, schedule)
	if int(current) >= frames {
		if equipment&0x047f0000 != 0 && data != nil {
			data.Flags &^= 2
		}
	} else if animation == 29 && a.newMiddleFrame(current, frames) {
		a.hit(0, 0, 879)
	} else if a.update == nil && animation == 31 && a.previous == 0 && current == 1 {
		GetServer().S().UseByNetCode53F8E0(a.unit, a.weapon)
		if data != nil && data.Charge == 0 && data.MaxCharge != 0 {
			npcWeaponDequipNative53A030(a.unit, a.weapon)
		}
	}
	return a.finish(current, frames)
}

func (a *playerMeleeAttack538960) run(animation uint8, player *server.Player, equipment uint32) int {
	a.strength = int32(a.unit.Strength())
	if result, handled := a.ability(); handled {
		return result
	}
	if a.weapon == nil {
		return a.punch(animation)
	}
	if player != nil {
		equipment = player.WeaponEquip
	}
	if equipment&0x047f8000 != 0 {
		return a.staff(equipment)
	}
	if equipment&0x07800000 != 0 {
		animation := 31
		if equipment&0x03800000 != 0 {
			animation = 32
		}
		current, frames := a.frame(animation, attackFullDeadline538960)
		if animation == 32 && a.newMiddleFrame(current, frames) {
			a.hit(0, 0, 879)
		}
		return a.finish(current, frames)
	}
	if a.update != nil && equipment&0xC0 != 0 {
		return playerAttackThrownNative538960(a.unit, a.weapon, a.update, equipment, a.previous, playerAttackThrownRuntimeFactory538960())
	}
	for _, swing := range meleeAnimations538960 {
		if equipment&swing.mask == 0 {
			continue
		}
		current, frames := a.frame(swing.animation, attackFullDeadline538960)
		if a.newMiddleFrame(current, frames) {
			if swing.hammer {
				a.hammer()
			} else {
				a.hit(swing.damage, swing.disabled, swing.missSound)
			}
		}
		return a.finish(current, frames)
	}
	if a.update == nil {
		return playerAttackNPCProjectileNative538960(a.unit, a.weapon, equipment, a.previous, a.stored, playerAttackProjectileRuntimeFactory538960())
	}
	if equipment&0xC != 0 {
		return playerAttackBowNative538960(a.unit, a.weapon, a.update, equipment, a.previous, playerAttackBowRuntimeFactory538960())
	}
	return 0
}

func playerMeleeUpdate538960(unit *server.Object, update *server.PlayerUpdateData, player *server.Player) int {
	if unit == nil || update == nil || player == nil {
		return 0
	}
	a := playerMeleeAttack538960{
		unit: unit, weapon: update.EquippedWeapon, update: update,
		previous: update.AnimationFrame, stored: &update.AnimationFrame,
	}
	animation := uint8(player.UnarmedAttackAnimationWord)
	if !a.prepare() {
		return 0
	}
	if a.weapon == nil && animation == 0 {
		animation = uint8(commonRandomInt(23, 24))
		if player.PlayerClass() == 0 && commonRandomInt(0, 100) >= 75 {
			animation = 25
		}
		player.UnarmedAttackAnimationWord = player.UnarmedAttackAnimationWord&0xff00 | uint16(animation)
	}
	return a.run(animation, player, 0)
}

func npcMeleeUpdate538960(unit, weapon *server.Object, equipment uint32, previous, animation uint8, stored, storedAnimation *uint8) int {
	if unit == nil || stored == nil || storedAnimation == nil {
		return 0
	}
	a := playerMeleeAttack538960{unit: unit, weapon: weapon, previous: previous, stored: stored}
	if !a.prepare() {
		return 0
	}
	if weapon == nil && animation == 0 {
		animation = uint8(commonRandomInt(23, 24))
		*storedAnimation = animation
	}
	return a.run(animation, nil, equipment)
}

func UpdateWeaponAttack_538960(unit *server.Object) int {
	return updateWeaponAttack_538960(unit)
}

func updateWeaponAttack_538960(unit *server.Object) int {
	if unit == nil {
		return 0
	}
	if unit.Class().Has(object.ClassMonster) && unit.MonsterClass().Has(object.MonsterNPC) {
		return playerAttackNativeNPCData538960(unit)
	}
	if !unit.Class().Has(object.ClassPlayer) {
		return 0
	}
	update := unit.UpdateDataPlayer()
	if update == nil || update.Player == nil {
		return 0
	}
	return playerMeleeUpdate538960(unit, update, update.Player)
}

func playerAttackNativeNPCData538960(unit *server.Object) int {
	update := unit.UpdateDataMonster()
	if update == nil {
		return 0
	}
	// GAME.EXE 005389BB reads the animation frame byte at PE32 +0x1E1.
	// This same native byte is sent in complex NPC animation packets.
	storedFrame := update.AnimationFrame
	originalAnimation := uint8(update.UnarmedAttackAnimationWord)
	storedAnimation := originalAnimation
	result := npcMeleeUpdate538960(unit, unit.NPCEquippedWeapon538960(), update.WeaponEquipFlags,
		storedFrame, storedAnimation, &storedFrame, &storedAnimation)
	update.AnimationFrame = storedFrame
	if storedAnimation != originalAnimation {
		update.UnarmedAttackAnimationWord = update.UnarmedAttackAnimationWord&^0xff | uint32(storedAnimation)
	}
	return result
}

func playerAttackWarcryStunnable538960(target *server.Object) bool {
	return target != nil &&
		target.Class().Has(object.ClassMonster) &&
		target.MonsterClass().Has(object.MonsterWarcryStun) &&
		!target.Flags().HasAny(object.FlagDead|object.FlagDestroyed)
}

func playerAttackWarcryStun539B90(target, source *server.Object, apply func(*server.Object, int32, int16, int8)) {
	if source != nil && playerAttackWarcryStunnable538960(target) {
		apply(target, int32(server.ENCHANT_HELD), 90, 3)
	}
}

func playerAttackWarcryNative538960(unit *server.Object) {
	if unit == nil {
		return
	}
	srv := GetServer().S()
	pos := unit.Pos()
	srv.Nox_xxx_earthquakeSend_4D9110(pos, 15)
	srv.Map.EachObjInCircle(pos, 300, func(target *server.Object) bool {
		playerAttackWarcryStun539B90(target, unit, buffApplyLegacy4FF380)
		return true
	})
	CastCounterspell_52BBB0(spell.SPELL_COUNTERSPELL, unit, unit, unit, nil, 0)
}

func playerAttackBerserkNative538960(unit *server.Object) {
	if unit == nil {
		return
	}
	speed := float64(unit.BaseMovementSpeed) * 6.0
	cosine, sine := server.SinCosDir(byte(unit.FacingDirection))
	unit.MovementSpeed = float32(speed)
	unit.MovementForce.X = float32(speed*float64(cosine) + float64(unit.MovementForce.X))
	unit.MovementForce.Y = float32(speed*float64(sine) + float64(unit.MovementForce.Y))
}
