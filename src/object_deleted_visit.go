package opennox

import "github.com/opennox/opennox/v1/server"

type deletedObjectVisit4E5F00 func(*server.Object, int32) int32

// GAME.EXE 004E5F00 (PE32 offset 0xE5F00) visits objects marked in other frames.
// The successor is read after the visitor returns.
func visitDeletedObjects_4E5F00(deletionHead *server.Object, frame func() uint32, visit deletedObjectVisit4E5F00, visitorArg int32) {
	for deletingObject := deletionHead; deletingObject != nil; deletingObject = deletingObject.NextPendingDeletion {
		markedFrame := deletingObject.DeletionMarkedFrame
		currentFrame := frame()
		if markedFrame != currentFrame {
			visit(deletingObject, visitorArg)
		}
	}
}
