package legacy

import (
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func ghostVisibility4C4EC0(view *noxrender.Viewport, dr *client.Drawable) byte {
	observer := AsDrawableP(*memmap.PtrPtr(0x852978, 8))
	if observer.HasEnchant(server.ENCHANT_INFRAVISION) {
		return 255
	}
	pos := dr.Pos()
	x := int32(pos.X) - int32(view.Size.X)/2 - int32(view.World.Min.X)
	y := int32(pos.Y) - int32(view.Size.Y)/2 - int32(view.World.Min.Y)
	divisor := int32(memmap.Uint32(0x587000, 185464))
	if divisor == 0 {
		return 0
	}
	alpha := 128 - ((x*x+y*y)<<7)/divisor
	return byte(min(128, max(0, alpha)))
}
