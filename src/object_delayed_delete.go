package opennox

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/server"
)

type delayedDeleteObject4E5CC0Hooks struct {
	isCreatureMonitored    func(owner, creature *server.Object) bool
	removeMonsterMonitors  func(owner, monster *server.Object)
	removeFromInventory    func(holder, item *server.Object)
	cancelPlayerSpells     func(caster *server.Object)
	questMode              func() bool
	questDeleteMonster     func(monster *server.Object)
	removePlayerVotes      func(player *server.Object)
	getPendingDeletionHead func() *server.Object
	setPendingDeletionHead func(head *server.Object)
	frame                  func() uint32
	changeTeam             func(team *server.ObjectTeam, netCode uint32)
}

func delayedDeleteObject_4E5CC0(deletingObject *server.Object, hooks delayedDeleteObject4E5CC0Hooks) {
	if deletingObject == nil || deletingObject.Flags().Has(object.FlagDestroyed) {
		return
	}
	if owner := deletingObject.Owner(); owner != nil && owner.Class().Has(object.ClassPlayer) {
		if deletingObject.Class().Has(object.ClassMonster) && !hooks.isCreatureMonitored(owner, deletingObject) &&
			deletingObject.SubClass().AsMonster().Has(object.MonsterMigrate) {
			hooks.removeMonsterMonitors(deletingObject.Owner(), deletingObject)
		}
	}

	if holder := deletingObject.InvHolder; holder != nil {
		hooks.removeFromInventory(holder, deletingObject)
	}
	hooks.cancelPlayerSpells(deletingObject)
	if hooks.questMode() && deletingObject.Class().Has(object.ClassMonster) {
		hooks.questDeleteMonster(deletingObject)
	}
	if deletingObject.Class().Has(object.ClassPlayer) {
		hooks.removePlayerVotes(deletingObject)
	}

	deletingObject.ObjFlags |= object.FlagDestroyed
	deletingObject.NextPendingDeletion = hooks.getPendingDeletionHead()
	markedFrame := hooks.frame()
	hooks.setPendingDeletionHead(deletingObject)
	deletingObject.DeletionMarkedFrame = markedFrame
	if deletingObject.HasTeam() {
		hooks.changeTeam(deletingObject.TeamPtr(), deletingObject.NetCode)
	}
}
