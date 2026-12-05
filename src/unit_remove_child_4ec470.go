package opennox

type clearOwnedObjectLinksHooks[O comparable] struct {
	loadFirstOwned  func(O) O
	loadNextOwned   func(O) O
	storeOwner      func(O, O)
	storeNextOwned  func(O, O)
	storeFirstOwned func(O, O)
}

// clearOwnedObjectLinks implements GAME.EXE 004EC470 (PE32 offset 0xEC470). Each child's
// next-owned link is cached before its owner and next-owned fields are cleared.
// The parent's first-owned field is cleared last, including for an empty list.
func clearOwnedObjectLinks[O comparable](parent O, hooks clearOwnedObjectLinksHooks[O]) {
	var zero O
	if parent == zero {
		return
	}
	child := hooks.loadFirstOwned(parent)
	for child != zero {
		next := hooks.loadNextOwned(child)
		hooks.storeOwner(child, zero)
		hooks.storeNextOwned(child, zero)
		child = next
	}
	hooks.storeFirstOwned(parent, zero)
}
