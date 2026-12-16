package server

import (
	"github.com/opennox/libs/object"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/unit/ai"
)

// IsEnemyTo checks the relationship from this object to the target.
func (obj *Object) IsEnemyTo(target *Object) bool {
	if obj == nil || target == nil || obj == target {
		return false
	}
	return obj.Server().IsEnemyTo(obj, target)
}

// IsEnemyTo evaluates GAME.EXE 005330C0, PE32 file offset 0x1330C0.
func (s *Server) IsEnemyTo(observer, target *Object) bool {
	// The original uses the CarnivorousPlant index to decide when to resolve
	// all three types, before examining either object.
	if s.Types.fast.enemyPlantType_833E54 == 0 {
		s.Types.fast.enemyPlantType_833E54 = uint32(s.Types.IndByID("CarnivorousPlant"))
		s.Types.fast.enemyPolypType_833E58 = uint32(s.Types.IndByID("Polyp"))
		s.Types.fast.enemyWispType_833E5C = uint32(s.Types.IndByID("WillOWisp"))
	}
	if observer == nil || target == nil || observer == target {
		return false
	}
	targetClass := target.Class()
	if targetClass.Has(object.ClassMonster) && target.UpdateDataMonster().StatusFlags.Has(object.MonStatusMorphed) {
		return false
	}
	observerClass := observer.Class()
	if observerClass.Has(object.ClassPlayer) && uint32(target.TypeInd) == s.Types.fast.enemyPolypType_833E58 {
		return true
	}
	if targetClass.Has(object.ClassMonsterGenerator) {
		if observerClass.Has(object.ClassPlayer) {
			return true
		}
		if observerClass.Has(object.ClassMonster) {
			return false
		}
	}
	if observerClass.Has(object.ClassPlayer) && targetClass.Has(object.ClassMonster) && target.SubClass().AsMonster().Has(object.MonsterFemaleNPC) {
		return false
	}
	if observerClass.Has(object.ClassMonster) && targetClass.Has(object.ClassPlayer) && observer.SubClass().AsMonster().Has(object.MonsterFemaleNPC) {
		return false
	}
	if s.IsFish(observer) || s.IsFrog(observer) {
		return !s.IsFish(target) && !s.IsFrog(target)
	}
	if s.IsRat(observer) {
		return !s.IsRat(target)
	}
	if s.IsFish(target) {
		return false
	}
	if targetClass.Has(object.ClassMonster) && target.SubClass().AsMonster().Has(object.MonsterShopkeeper) {
		return false
	}
	if observerClass.Has(object.ClassMonster) && observer.SubClass().AsMonster().Has(object.MonsterShopkeeper) {
		return false
	}
	if observer.HasEnchant(ENCHANT_CHARMING) || target.HasEnchant(ENCHANT_CHARMING) {
		return false
	}
	if targetClass.Has(object.ClassPlayer) {
		if player := target.ControllingPlayer(); player.StatusFlags&PlayerStatusObserver != 0 {
			return false
		}
	}
	// GAME.EXE 00533264 resolves both owner chains after the Charming and
	// observer gates. The effective controllers determine team affiliation.
	observerController := observer.FindOwnerChainPlayer()
	targetController := target.FindOwnerChainPlayer()
	if observerController == targetController || observerController.TeamPtr().SameAs(targetController.TeamPtr()) {
		return false
	}
	observerControllerClass, targetControllerClass := observerController.Class(), targetController.Class()
	if targetControllerClass.Has(object.ClassMonsterGenerator) {
		if observerControllerClass.Has(object.ClassPlayer) {
			return true
		}
		if observerControllerClass.Has(object.ClassMonster) {
			return false
		}
	}
	if !noxflags.HasGame(noxflags.GameModeQuest) && observerClass.Has(object.ClassMonster) && uint32(target.TypeInd) == s.Types.fast.enemyWispType_833E5C {
		return target.UpdateDataMonster().HasAction(ai.ACTION_FIGHT)
	}
	if observerController.HasTeam() || targetController.HasTeam() {
		return true
	}
	if observerControllerClass.Has(object.ClassMonster) && targetControllerClass.Has(object.ClassMonster) {
		return false
	}
	return true
}

func (obj *Object) IsAttackedBy(attacker *Object) bool {
	if attacker == nil {
		return false
	}
	return obj.Server().IsEnemyTo(obj, attacker)
}
