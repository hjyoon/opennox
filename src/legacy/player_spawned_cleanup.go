package legacy

import (
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/server"
)

type playerRemoveSpawnedStuffHooks struct {
	firstObject   func() *server.Object
	glyphTypeInd  func() int
	monitored     func(owner, unit *server.Object) bool
	pointFx       func(unit *server.Object)
	typeAllowed   func(typeInd int) bool
	delayedDelete func(unit *server.Object)
}

func defaultPlayerRemoveSpawnedStuffHooks() playerRemoveSpawnedStuffHooks {
	s := GetServer()
	return playerRemoveSpawnedStuffHooks{
		firstObject:  s.S().Objs.First,
		glyphTypeInd: s.S().Types.GlyphID,
		monitored:    server.Nox_xxx_creatureIsMonitored_500CC0,
		pointFx: func(unit *server.Object) {
			s.S().Nox_xxx_netSendPointFx_522FF0(netmsg.MSG_FX_BLUE_SPARKS, unit.Pos())
		},
		typeAllowed:   Sub_4E3B80,
		delayedDelete: s.DelayedDelete,
	}
}

func playerRemoveWizardSpawnedStuff_4E5F40(owner *server.Object, hooks playerRemoveSpawnedStuffHooks) {
	glyphTypeInd := hooks.glyphTypeInd()
	for unit := hooks.firstObject(); unit != nil; unit = unit.Next() {
		if unit.HasOwner(owner) && int(unit.TypeInd) == glyphTypeInd && !unit.Flags().Has(object.FlagDestroyed) {
			hooks.pointFx(unit)
			hooks.delayedDelete(unit)
		}
	}
}

func playerRemoveConjurerSpawnedStuff_4E5FC0(owner *server.Object, hooks playerRemoveSpawnedStuffHooks) {
	for unit := owner.FirstOwned516(); unit != nil; {
		nextUnit := unit.NextOwned512()
		if hooks.monitored(owner, unit) {
			for item := unit.FirstItem(); item != nil; {
				nextItem := item.NextItem()
				hooks.delayedDelete(item)
				item = nextItem
			}
			hooks.pointFx(unit)
			hooks.delayedDelete(unit)
		}
		unit = nextUnit
	}
}

func playerRemoveSpawnedStuff_4E5AD0(owner *server.Object, hooks playerRemoveSpawnedStuffHooks) {
	if owner.Class().Has(object.ClassPlayer) {
		switch owner.ControllingPlayer().PlayerClass() {
		case player.Wizard:
			playerRemoveWizardSpawnedStuff_4E5F40(owner, hooks)
		case player.Conjurer:
			playerRemoveConjurerSpawnedStuff_4E5FC0(owner, hooks)
		}
	}
	for unit := owner.FirstOwned516(); unit != nil; {
		nextUnit := unit.NextOwned512()
		if unit.Class().Has(object.ClassMissile) || !hooks.typeAllowed(int(unit.TypeInd)) {
			hooks.delayedDelete(unit)
		}
		unit = nextUnit
	}
}

func Nox_xxx_playerRemoveSpawnedStuff_4E5AD0(u *server.Object) {
	playerRemoveSpawnedStuff_4E5AD0(u, defaultPlayerRemoveSpawnedStuffHooks())
}
