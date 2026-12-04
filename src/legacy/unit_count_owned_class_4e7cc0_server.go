package legacy

import "github.com/opennox/opennox/v1/server"

var countOwnedClassNativeHooks4E7CC0 = countOwnedClassHooks4E7CC0[*server.Object]{
	loadFirst: func(owner *server.Object) *server.Object {
		return owner.OwnedFirst
	},
	loadClass: func(obj *server.Object) uint32 {
		return uint32(obj.ObjClass)
	},
	loadNext: func(obj *server.Object) *server.Object {
		return obj.OwnedNext
	},
}

// CountOwnedObjectsByClass_4E7CC0 scans the owner's list at PE32 Object +0x204.
// Each owned object links to the next at +0x200.
func CountOwnedObjectsByClass_4E7CC0(owner *server.Object, classMask uint32) int32 {
	return countOwnedClass4E7CC0(owner, classMask, countOwnedClassNativeHooks4E7CC0)
}
