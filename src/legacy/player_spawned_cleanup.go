package legacy

import (
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/player"

	"github.com/opennox/opennox/v1/server"
)

type spawnedObjectCleanupHooks struct {
	firstWorldObject func() *server.Object
	initGlyphType    func()
	glyphTypeIndex   func() uint32
	isMonitored      func(owner, creature *server.Object) bool
	emitVanishSparks func(spawnedObject *server.Object)
	typeHasIcon      func(typeIndex int) bool
	delayedDelete    func(spawnedObject *server.Object)
}

func defaultSpawnedObjectCleanupHooks() spawnedObjectCleanupHooks {
	return spawnedObjectCleanupHooksForHost(GetServer())
}

func spawnedObjectCleanupHooksForHost(host Server) spawnedObjectCleanupHooks {
	world := host.S()
	typeHasIcon := ObjectTypeHasIcon_4E3B80
	if !usesSharedMapState(world) {
		typeHasIcon = world.Types.HasMapIcon_4E3B80
	}
	return spawnedObjectCleanupHooks{
		firstWorldObject: world.Objs.First,
		initGlyphType:    world.Types.InitSpawnedGlyphType_752934,
		glyphTypeIndex:   world.Types.SpawnedGlyphType_752934,
		isMonitored:      server.Nox_xxx_creatureIsMonitored_500CC0,
		emitVanishSparks: func(spawnedObject *server.Object) {
			world.SendPointFX_522FF0(netmsg.MSG_FX_BLUE_SPARKS, spawnedObject.Pos())
		},
		typeHasIcon:   typeHasIcon,
		delayedDelete: host.DelayedDelete,
	}
}

// removeWizardGlyphs_4E5F40 starts at PE32 file offset 0xE5F40.
func removeWizardGlyphs_4E5F40(owner *server.Object, hooks spawnedObjectCleanupHooks) {
	hooks.initGlyphType()
	for worldObject := hooks.firstWorldObject(); worldObject != nil; worldObject = worldObject.Next() {
		if worldObject.HasOwner(owner) && hooks.glyphTypeIndex() == uint32(worldObject.TypeInd) &&
			!worldObject.Flags().Has(object.FlagDestroyed) {
			hooks.emitVanishSparks(worldObject)
			hooks.delayedDelete(worldObject)
		}
	}
}

// removeMonitoredCreatures_4E5FC0 starts at PE32 file offset 0xE5FC0.
func removeMonitoredCreatures_4E5FC0(owner *server.Object, hooks spawnedObjectCleanupHooks) {
	for creature := owner.FirstOwned(); creature != nil; {
		nextOwnedObject := creature.NextOwned()
		if hooks.isMonitored(owner, creature) {
			for item := creature.FirstItem(); item != nil; {
				nextItem := item.NextItem()
				hooks.delayedDelete(item)
				item = nextItem
			}
			hooks.emitVanishSparks(creature)
			hooks.delayedDelete(creature)
		}
		creature = nextOwnedObject
	}
}

// removeSpawnedObjects_4E5AD0 starts at PE32 file offset 0xE5AD0.
func removeSpawnedObjects_4E5AD0(owner *server.Object, hooks spawnedObjectCleanupHooks) {
	if owner.Class().Has(object.ClassPlayer) {
		switch owner.ControllingPlayer().PlayerClass() {
		case player.Wizard:
			removeWizardGlyphs_4E5F40(owner, hooks)
		case player.Conjurer:
			removeMonitoredCreatures_4E5FC0(owner, hooks)
		}
	}
	for ownedObject := owner.FirstOwned(); ownedObject != nil; {
		nextOwnedObject := ownedObject.NextOwned()
		if ownedObject.Class().Has(object.ClassMissile) || !hooks.typeHasIcon(int(ownedObject.TypeInd)) {
			hooks.delayedDelete(ownedObject)
		}
		ownedObject = nextOwnedObject
	}
}

func Nox_xxx_playerRemoveSpawnedStuff_4E5AD0(owner *server.Object) {
	host := serverHostInWorld(owner.Server())
	if host == nil {
		host = GetServer()
	}
	removeSpawnedObjects_4E5AD0(owner, spawnedObjectCleanupHooksForHost(host))
}
