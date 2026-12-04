package legacy

import "github.com/opennox/opennox/v1/server"

var countInventoryClassNativeHooks4E7D70 = countInventoryClassHooks4E7D70[*server.Object]{
	loadFirst: func(owner *server.Object) *server.Object {
		return owner.InvFirstItem
	},
	loadClass: func(obj *server.Object) uint32 {
		return uint32(obj.ObjClass)
	},
	loadNext: func(obj *server.Object) *server.Object {
		return obj.InvNextItem
	},
}

// CountInventoryItemsByClass_4E7D70 scans the inventory head at PE32 Object
// +0x1F8 and follows each item's link at +0x1F0.
func CountInventoryItemsByClass_4E7D70(owner *server.Object, classMask uint32) int32 {
	return countInventoryClass4E7D70(owner, classMask, countInventoryClassNativeHooks4E7D70)
}
