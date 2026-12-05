package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/opennox/v1/client"
)

func DrawableImmobileMinimapMarker_459DB0(drawable *client.Drawable) int {
	const immobileMinimapMarker = 0x08 // GAME.EXE 00459DBD tests the subclass at drawable +0x74.
	return bool2int(drawable != nil && drawable.ObjClass.Has(object.ClassImmobile) && drawable.ObjSubClass&immobileMinimapMarker != 0)
}
