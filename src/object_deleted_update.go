package opennox

import "github.com/opennox/opennox/v1/server"

type deletedObjectsUpdate4E5E20Hooks struct {
	getPendingDeletionHead func() *server.Object
	setPendingDeletionHead func(*server.Object)
	frame                  func() uint32
	removeFromUpdatable    func(*server.Object)
	finish                 func(*server.Object)
}

// GAME.EXE 004E5E20 (PE32 offset 0xE5E20) defers objects marked in this frame.
func deletedObjectsUpdate_4E5E20(hooks deletedObjectsUpdate4E5E20Hooks) {
	var retainedHead *server.Object
	for deletingObject := hooks.getPendingDeletionHead(); deletingObject != nil; {
		markedFrame := deletingObject.DeletionMarkedFrame
		currentFrame := hooks.frame()
		nextDeletion := deletingObject.NextPendingDeletion
		if markedFrame == currentFrame {
			deletingObject.NextPendingDeletion = retainedHead
			retainedHead = deletingObject
			hooks.removeFromUpdatable(deletingObject)
		} else {
			hooks.finish(deletingObject)
		}
		deletingObject = nextDeletion
	}
	hooks.setPendingDeletionHead(retainedHead)
}
