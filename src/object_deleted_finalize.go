package opennox

import "github.com/opennox/opennox/v1/server"

type finalizeDeletingObjects4E5EC0Hooks struct {
	getPendingDeletionHead func() *server.Object
	setPendingDeletionHead func(*server.Object)
	finish                 func(*server.Object)
}

// finalizeDeletingObjects_4E5EC0 saves each successor before completely
// deleting the current object, then clears the global list after traversal.
func finalizeDeletingObjects_4E5EC0(hooks finalizeDeletingObjects4E5EC0Hooks) {
	for deletingObject := hooks.getPendingDeletionHead(); deletingObject != nil; {
		nextDeletion := deletingObject.NextPendingDeletion
		hooks.finish(deletingObject)
		deletingObject = nextDeletion
	}
	hooks.setPendingDeletionHead(nil)
}
