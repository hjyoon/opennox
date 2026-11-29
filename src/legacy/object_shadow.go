package legacy

import (
	"container/list"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/server"
)

var shadowObjects = list.New()

func Nox_xxx_unitNewAddShadow_4DA9A0(obj *server.Object) {
	if obj.ObjFlags.HasAny(object.FlagShadow | object.FlagTransient) {
		return
	}
	shadowObjects.PushFront(obj)
	obj.Field117, obj.Field118 = 0, 0
	obj.ObjFlags |= object.FlagShadow
}

func Nox_xxx_action_4DA9F0(obj *server.Object) {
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
	obj.Field117, obj.Field118 = 0, 0
}
