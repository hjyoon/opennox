package opennox

import "github.com/opennox/opennox/v1/server"

type objectDeleteFinish4E5E80Hooks struct {
	transferSlaves  func(*server.Object)
	clearOwner      func(*server.Object)
	clearActivators func(*server.Object)
	decay           func(*server.Object)
	dropAllItems    func(*server.Object)
	finalize        func(*server.Object)
	free            func(*server.Object)
}

// GAME.EXE 004E5E80 (PE32 offset 0xE5E80) tears down an object before freeing it.
func objectDeleteFinish_4E5E80(deletingObject *server.Object, hooks objectDeleteFinish4E5E80Hooks) {
	hooks.transferSlaves(deletingObject)
	hooks.clearOwner(deletingObject)
	hooks.clearActivators(deletingObject)
	hooks.decay(deletingObject)
	hooks.dropAllItems(deletingObject)
	hooks.finalize(deletingObject)
	hooks.free(deletingObject)
}
