package opennox

import (
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

type clientDrawInfo struct {
	c     *Client
	skull *client.Drawable
	crown *client.Drawable
	flag  *client.Drawable
}

func (c *clientDrawInfo) Init(cl *Client) {
	c.c = cl
}

func (c *clientDrawInfo) Free() {
	if c.skull != nil {
		c.c.FreeDrawable_45A4B0(c.skull)
	}
	if c.crown != nil {
		c.c.FreeDrawable_45A4B0(c.crown)
	}
	if c.flag != nil {
		c.c.FreeDrawable_45A4B0(c.flag)
	}
	c.skull = nil
	c.crown = nil
	c.flag = nil
}

func (c *Client) DrawSpinningSkull(vp *noxrender.Viewport, dr *client.Drawable) {
	var vp2 noxrender.Viewport
	vp2.Screen.Max = videoCanvasSize()
	vp2.Size = videoCanvasSize()
	obj := c.info.skull
	if obj == nil {
		obj = c.NewDrawableForThing_45A240(c.Things.TypeByID("SpinningSkull").Index())
		obj.ObjFlags |= 0x1000000
		c.info.skull = obj
	}
	if obj == nil {
		return
	}
	obj.WorldPosition.X = dr.WorldPosition.X + vp.Screen.Min.X - vp.World.Min.X
	obj.WorldPosition.Y = dr.WorldPosition.Y + vp.Screen.Min.Y - vp.World.Min.Y - 50
	obj.CallDraw(&vp2)
}

func (c *Client) DrawSpinningCrown(vp *noxrender.Viewport, dr *client.Drawable) {
	var vp2 noxrender.Viewport
	vp2.Screen.Max = videoCanvasSize()
	vp2.Size = videoCanvasSize()
	obj := c.info.crown
	if obj == nil {
		obj = c.NewDrawableForThing_45A240(c.Things.TypeByID("SpinningCrown").Index())
		obj.ObjFlags |= 0x1000000
		c.info.crown = obj
	}
	if obj == nil {
		return
	}
	obj.WorldPosition.X = dr.WorldPosition.X - vp.World.Min.X + vp.Screen.Min.X
	obj.WorldPosition.Y = dr.WorldPosition.Y - vp.World.Min.Y + vp.Screen.Min.Y - 50
	obj.CallDraw(&vp2)
}

func (c *Client) DrawFlagOn(vp *noxrender.Viewport, dr *client.Drawable, weapons *server.EquipWeaponData) {
	var vp2 noxrender.Viewport
	vp2.Screen.Max = videoCanvasSize()
	vp2.Size = videoCanvasSize()
	obj := c.info.flag
	if obj == nil {
		obj = c.NewDrawableForThing_45A240(c.Things.TypeByID("Flag").Index())
		c.info.flag = obj
	}
	if obj == nil {
		return
	}
	if weapons != nil {
		for i := range weapons {
			flagEntry := &weapons[i]
			if flagEntry.AppearanceBit == 1 {
				obj.Union = *(*client.DrawableUnion)(unsafe.Pointer(&flagEntry.ModifierEffects))
				break
			}
		}
	}
	obj.WorldPosition.X = dr.WorldPosition.X - vp.World.Min.X + vp.Screen.Min.X + 15
	obj.WorldPosition.Y = dr.WorldPosition.Y - vp.World.Min.Y + vp.Screen.Min.Y - 25
	obj.CallDraw(&vp2)
}

func (c *Client) flashingSpriteMaterial() uint32 {
	if c.Server.Frame()&1 != 0 {
		return legacy.Get_nox_color_white_2523948()
	}
	return legacy.Get_nox_color_blue_2650684()
}

func (c *Client) setSpriteMaterialColor(packed uint32) {
	for slot := 1; slot <= 6; slot++ {
		legacy.SetPackedMaterial_4341D0(c.r.Data(), slot, packed)
	}
}

func (c *Client) setSpriteBodyMaterials(drawable *client.Drawable, poisoned bool, colors [6]uint32) {
	if drawable.HasEnchant(server.ENCHANT_INVULNERABLE) {
		c.setSpriteMaterialColor(c.flashingSpriteMaterial())
		return
	}
	if drawable.HasEnchant(server.ENCHANT_FREEZE) {
		c.setSpriteMaterialColor(legacy.Get_nox_color_blue_2650684())
		return
	}
	for i, packed := range colors {
		if poisoned {
			rgb := noxrender.SplitColor16(uint16(packed))
			green := min(rgb.G+100, 255)
			packed = noxcolor.RGB5551Color(byte(rgb.R), byte(green), byte(rgb.B)).Color32()
		}
		legacy.SetPackedMaterial_4341D0(c.r.Data(), i+1, packed)
	}
}

func (c *Client) DrawEnchantsTop(vp *noxrender.Viewport, dr *client.Drawable) {
	if dr.HasEnchant(server.ENCHANT_DEATH) {
		c.DrawSpinningSkull(vp, dr)
	}
	if dr.HasEnchant(server.ENCHANT_CROWN) {
		c.DrawSpinningCrown(vp, dr)
	}
}
