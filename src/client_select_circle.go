package opennox

import (
	"image/color"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

const (
	selectionRingClearance_47748B = 6
	selectionRingEdgeAlpha_4774EC = 128
)

// drawSelection_4773C0 loads the highlighted drawable from 006E0154. GAME.EXE
// at PE32 file offset 0x0773C0 selects a palette color before checking
// the trigger class bit at 00477455.
func (c *Client) drawSelection_4773C0(viewport *noxrender.Viewport) {
	target := legacy.CursorHighlight_6E0154()
	if target == nil {
		return
	}
	var ringColor color.Color
	if target.Class().Has(object.MaskUnits) && legacy.ClientFriendListed_495A80(target.NetCode32) == 0 {
		switch c.srv.Rand.Other.Int(0, 1) {
		case 0:
			ringColor = nox_color_violet_2598268
		case 1:
			ringColor = nox_color_red
		}
	} else {
		switch c.srv.Rand.Other.Int(0, 2) {
		case 0:
			ringColor = nox_color_white_2523948
		case 1:
			ringColor = nox_color_blue_2650684
		case 2:
			ringColor = nox_color_cyan_2649820
		}
	}
	if !target.Class().Has(object.ClassTrigger) {
		c.drawSelectionRing_477470(viewport, ringColor, target)
	}
}

// drawSelectionRing_477470 follows the collision shape at Drawable +0x2C.
// GAME.EXE at PE32 file offset 0x077470 draws the two translucent edges before
// drawing the opaque ring between them.
func (c *Client) drawSelectionRing_477470(viewport *noxrender.Viewport, ringColor color.Color, target *client.Drawable) {
	if target == nil {
		return
	}
	ringRadius := selectionRingClearance_47748B
	switch target.Shape.Kind {
	case server.ShapeKindCircle:
		ringRadius += int(target.Shape.Circle.Radius)
	case server.ShapeKindBox:
		ringRadius += int(target.Shape.Box.Height+target.Shape.Box.Width) / 2
	}
	screenCenter := viewport.ToScreenPos(target.WorldPosition)
	drawState := c.r.Data()
	drawState.SetColor2(ringColor)
	drawState.SetAlphaEnabled(true)
	drawState.SetAlpha(selectionRingEdgeAlpha_4774EC)
	c.r.DrawCircle(screenCenter.X, screenCenter.Y, ringRadius-1, ringColor)
	c.r.DrawCircle(screenCenter.X, screenCenter.Y, ringRadius+1, ringColor)
	drawState.SetAlphaEnabled(false)
	c.r.DrawCircle(screenCenter.X, screenCenter.Y, ringRadius, ringColor)
}
