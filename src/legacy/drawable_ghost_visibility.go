package legacy

import (
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const ghostScreenFadeDivisorOffset_5B4478 = 0x5B4478 - 0x587000

// ghostCameraAlpha_4C4EC0 fades the sprite relative to the camera center.
func ghostCameraAlpha_4C4EC0(view *noxrender.Viewport, dr *client.Drawable) byte {
	if localPlayerDrawable_852980().HasEnchant(server.ENCHANT_INFRAVISION) {
		return 255
	}
	pos := dr.Pos()
	x := int32(pos.X) - int32(view.Size.X)/2 - int32(view.World.Min.X)
	y := int32(pos.Y) - int32(view.Size.Y)/2 - int32(view.World.Min.Y)
	divisor := int32(memmap.Uint32(0x587000, ghostScreenFadeDivisorOffset_5B4478))
	if divisor == 0 {
		return 0
	}
	alpha := 128 - ((x*x+y*y)<<7)/divisor
	return byte(min(128, max(0, alpha)))
}
