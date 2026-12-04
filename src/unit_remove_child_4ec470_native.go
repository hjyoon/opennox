package opennox

import "github.com/opennox/opennox/v1/server"

func unitRemoveChild4EC470(parent *server.Object) {
	unitRemoveChildContract4EC470(parent, unitRemoveChildHooks4EC470[*server.Object]{
		loadFirstOwned: func(parent *server.Object) *server.Object {
			return parent.OwnedFirst
		},
		loadNextOwned: func(child *server.Object) *server.Object {
			return child.OwnedNext
		},
		storeOwner: func(child, owner *server.Object) {
			child.ObjOwner = owner
		},
		storeNextOwned: func(child, next *server.Object) {
			child.OwnedNext = next
		},
		storeFirstOwned: func(parent, first *server.Object) {
			parent.OwnedFirst = first
		},
	})
}
