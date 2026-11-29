package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

func init() {
	client.ThingDrawDefault = clientDefaultDrawID
	client.BindDrawGo(clientDefaultDrawID, drawDefaultThing)
}

func Get_nox_thing_debug_draw() unsafe.Pointer {
	return clientDefaultDrawID
}

func drawDefaultThing(vp *noxrender.Viewport, drawable *client.Drawable) int32 {
	return int32(Nox_thing_debug_draw(vp, drawable))
}
