package server

import (
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/internal/legacycrt"
)

// ReactToRecentDamage_545E60 handles each recent hit once and schedules the
// original pursuit, plant attack, or search actions.
func (unit *Object) ReactToRecentDamage_545E60() int {
	s := unit.Server()
	update := unit.UpdateDataMonster()
	damageFrame := unit.DamageFrame
	if update.HandledDamageFrame >= damageFrame {
		return 0
	}
	maximumDamageAge := s.SecToFrames(10)
	if s.Frame()-damageFrame >= maximumDamageAge {
		return 0
	}
	update.HandledDamageFrame = damageFrame

	attacker := unit.DamageSource.GetOwnerUnit()
	if attacker == nil {
		if unit.UpdateDataMonster().HasAction(ai.ACTION_ROAM) {
			return 0
		}
		if timer := unit.MonsterPushAction(ai.DEPENDENCY_TIME); timer != nil {
			timer.SetArgs(s.SecToFrames(5))
		}
		unit.MonsterPushAction(ai.DEPENDENCY_NO_VISIBLE_ENEMY)
		if unit.Nox_xxx_monsterCanAttackAtWill_534390() {
			unit.MonsterPushAction(ai.DEPENDENCY_NO_INTERESTING_SOUND)
		}
		if roam := unit.MonsterPushAction(ai.ACTION_ROAM); roam != nil {
			roam.Args[0] = 0
			roam.Args[2] = roam.Args[2]&^0xff | 0x80 // 00546000 writes only the waypoint mask byte.
		}
		return 0
	}

	if !s.IsEnemyTo(unit, attacker) {
		return 0
	}
	canInteract := s.CanInteract(unit, attacker, 0)
	if s.IsPlant(unit) {
		if !canInteract {
			return 0
		}
		if closer := unit.MonsterPushAction(ai.DEPENDENCY_ENEMY_CLOSER_THAN); closer != nil {
			const plantSightRangeScale_583D84 = float32(1.05)
			closer.SetArgs(legacycrt.Float32TowardZero(float64(update.SightRange) * float64(plantSightRangeScale_583D84)))
		}
	} else if underAttack := unit.MonsterPushAction(ai.DEPENDENCY_UNDER_ATTACK); underAttack != nil {
		underAttack.SetArgs(s.Frame())
	}
	if fight := unit.MonsterPushAction(ai.ACTION_FIGHT); fight != nil {
		fight.SetArgs(attacker.Pos(), s.Frame())
	}
	if !canInteract {
		unit.MonsterPushAction(ai.DEPENDENCY_NO_VISIBLE_ENEMY)
		if unit.Nox_xxx_monsterCanAttackAtWill_534390() {
			unit.MonsterPushAction(ai.DEPENDENCY_NO_INTERESTING_SOUND)
		}
		if pursue := unit.MonsterPushAction(ai.ACTION_MOVE_TO); pursue != nil {
			pursue.SetArgs(attacker.Pos(), uint32(0))
		}
	}
	return 1
}
