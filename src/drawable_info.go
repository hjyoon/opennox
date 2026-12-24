package opennox

import (
	"image"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

type clientDrawInfo struct {
	skull *client.Drawable
	crown *client.Drawable
	flag  *client.Drawable
}

// freeMapOverlayDrawables_4B8220 returns the flag, skull and crown to the
// front of the drawable pool in the order used by GAME.EXE.
func (c *Client) freeMapOverlayDrawables_4B8220() {
	if flag := c.info.flag; flag != nil {
		c.FreeDrawable_45A4B0(flag)
	}
	skull := c.info.skull
	c.info.flag = nil
	if skull != nil {
		c.FreeDrawable_45A4B0(skull)
	}
	if crown := c.info.crown; crown != nil {
		c.FreeDrawable_45A4B0(crown)
	}
	c.info.skull = nil
	c.info.crown = nil
}

func (c *Client) DrawSpinningSkull(vp *noxrender.Viewport, dr *client.Drawable) {
	c.drawSpinningStatus_4B87B3(vp, nil, dr, &c.info.skull, "SpinningSkull")
}

func (c *Client) DrawSpinningCrown(vp *noxrender.Viewport, dr *client.Drawable) {
	c.drawSpinningStatus_4B87B3(vp, nil, dr, &c.info.crown, "SpinningCrown")
}

func canvasOverlayViewport_4B835D() noxrender.Viewport {
	size := videoCanvasSize()
	return noxrender.Viewport{Screen: image.Rectangle{Max: size}, Size: size}
}

func carriedOverlayPosition_4B83E7(vp *noxrender.Viewport, worldPos image.Point, dx, dy int32) image.Point {
	screenPos := vp.ToScreenPos(worldPos)
	return image.Pt(int(int32(screenPos.X)+dx), int(int32(screenPos.Y)+dy))
}

func (c *Client) drawSpinningStatus_4B87B3(vp, drawViewport *noxrender.Viewport, dr *client.Drawable, cached **client.Drawable, thingID string) {
	if drawViewport == nil {
		// Player overlays use a temporary viewport for the whole game canvas.
		canvas := canvasOverlayViewport_4B835D()
		drawViewport = &canvas
	}
	if *cached == nil {
		*cached = c.NewDrawableForThing_45A240(c.Things.TypeByID(thingID).Index())
		(*cached).ObjFlags |= object.FlagEnabled
	}
	obj := *cached
	obj.WorldPosition = carriedOverlayPosition_4B83E7(vp, dr.WorldPosition, 0, -50)
	obj.CallDraw(drawViewport)
}

func (c *Client) DrawFlagOn(vp *noxrender.Viewport, dr *client.Drawable, weapons *server.EquipWeaponData) {
	canvas := canvasOverlayViewport_4B835D()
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
				obj.CopyCarriedFlagAppearance_4B83DC(flagEntry)
				break
			}
		}
	}
	obj.WorldPosition = carriedOverlayPosition_4B83E7(vp, dr.WorldPosition, 15, -25)
	obj.CallDraw(&canvas)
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
	c.drawEnchantsTop(vp, nil, dr)
}

func (c *Client) drawEnchantsTop(vp, drawViewport *noxrender.Viewport, dr *client.Drawable) {
	if dr.HasEnchant(server.ENCHANT_DEATH) {
		c.drawSpinningStatus_4B87B3(vp, drawViewport, dr, &c.info.skull, "SpinningSkull")
	}
	if dr.HasEnchant(server.ENCHANT_CROWN) {
		c.drawSpinningStatus_4B87B3(vp, drawViewport, dr, &c.info.crown, "SpinningCrown")
	}
}
