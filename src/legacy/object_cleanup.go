package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/server"
)

type objectCleanup4E5BF0Hooks struct {
	moonglowTypeInd           func() int
	firstObject               func() *server.Object
	nextObject                func(*server.Object) *server.Object
	firstMissile              func() *server.Object
	nextMissile               func(*server.Object) *server.Object
	isOfflineMigratingMonster func(*server.Object) bool
	isCoopPlayerPixie         func(*server.Object) bool
	delayedDelete             func(*server.Object)
}

func cleanupObjectsForMapLoad_4E5BF0(preservationMode int, hooks objectCleanup4E5BF0Hooks) {
	moonglowTypeInd := hooks.moonglowTypeInd()
	for worldObject := hooks.firstObject(); worldObject != nil; {
		nextObject := hooks.nextObject(worldObject) // GAME.EXE 004E5C21 reads the successor before deletion.
		keepObject := false
		if preservationMode != MapCleanupDiscardPlayerState {
			if worldObject.Class().Has(object.ClassPlayer) {
				keepObject = true
			} else if holder := worldObject.InvHolder; holder != nil && holder.Class().Has(object.ClassPlayer) {
				keepObject = true
			} else if int(worldObject.TypeInd) == moonglowTypeInd && worldObject.ObjOwner != nil &&
				worldObject.ObjOwner.Class().Has(object.ClassPlayer) {
				keepObject = true
			} else if hooks.isOfflineMigratingMonster(worldObject) {
				keepObject = true
			}
		}
		if !keepObject {
			hooks.delayedDelete(worldObject)
		}
		worldObject = nextObject
	}

	for missile := hooks.firstMissile(); missile != nil; {
		nextMissile := hooks.nextMissile(missile)
		if preservationMode != MapCleanupPreservePlayerState || !hooks.isCoopPlayerPixie(missile) {
			hooks.delayedDelete(missile)
		}
		missile = nextMissile
	}
}
