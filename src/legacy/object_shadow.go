package legacy

import (
	"container/list"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

// shadowObjects tracks the list headed by GAME.EXE global 0075070C.
var shadowObjects = list.New()

func AddObjectShadow_4DA9A0(obj *server.Object) {
	if obj.ObjFlags.HasAny(object.FlagShadow | object.FlagTransient) {
		return
	}
	shadowObjects.PushFront(obj)
	obj.ShadowNextPE32, obj.ShadowPrevPE32 = 0, 0
	obj.ObjFlags |= object.FlagShadow
}

func RemoveObjectShadow_4DA9F0(obj *server.Object) {
	if !obj.ObjFlags.Has(object.FlagShadow) {
		return
	}
	obj.ObjFlags &^= object.FlagShadow
	for link := shadowObjects.Front(); link != nil; link = link.Next() {
		if link.Value == obj {
			shadowObjects.Remove(link)
			break
		}
	}
	obj.ShadowNextPE32, obj.ShadowPrevPE32 = 0, 0
}
