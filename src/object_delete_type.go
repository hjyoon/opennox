package opennox

import "github.com/opennox/opennox/v1/server"

// GAME.EXE 004E5DB0 (PE32 offset 0xE5DB0) scans each object's inventory before
// testing the object itself. Deletion may unlink the object or item being visited.
func deleteAllObjectsOfType_4E5DB0(worldListHead *server.Object, typeIndex int, delayedDelete func(*server.Object)) {
	targetTypeIndex := uint32(typeIndex)
	for worldObject := worldListHead; worldObject != nil; {
		nextWorldObject := worldObject.Next()
		for item := worldObject.FirstItem(); item != nil; {
			nextItem := item.NextItem()
			if uint32(item.TypeInd) == targetTypeIndex {
				delayedDelete(item)
			}
			item = nextItem
		}
		if uint32(worldObject.TypeInd) == targetTypeIndex {
			delayedDelete(worldObject)
		}
		worldObject = nextWorldObject
	}
}
