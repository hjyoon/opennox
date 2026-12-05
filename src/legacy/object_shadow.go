package legacy

import (
	"container/list"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

// GAME.EXE 004DA9DE stores the shadow list head at 0075070C.
var shadowObjectList_75070C = list.New()

// AddObjectShadow_4DA9A0 registers a shadow at PE32 offset 0xDA9A0.
func AddObjectShadow_4DA9A0(shadowObject *server.Object) {
	if shadowObject.ObjFlags.HasAny(object.FlagShadow | object.FlagTransient) {
		return
	}
	shadowObjectList_75070C.PushFront(shadowObject)
	shadowObject.ShadowNextPE32, shadowObject.ShadowPrevPE32 = 0, 0
	shadowObject.ObjFlags |= object.FlagShadow
}

// RemoveObjectShadow_4DA9F0 unlinks a shadow at PE32 offset 0xDA9F0. The
// departing object's PE32 link words are left as stored by the caller.
func RemoveObjectShadow_4DA9F0(shadowObject *server.Object) {
	if !shadowObject.ObjFlags.Has(object.FlagShadow) {
		return
	}
	shadowObject.ObjFlags &^= object.FlagShadow
	for entry := shadowObjectList_75070C.Front(); entry != nil; entry = entry.Next() {
		if entry.Value == shadowObject {
			shadowObjectList_75070C.Remove(entry)
			return
		}
	}
}
