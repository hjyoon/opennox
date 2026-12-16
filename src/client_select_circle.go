package opennox

import (
	"image/color"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/legacycrt"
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
			ringColor = defaultDarkRed_84EB10
		case 1:
			ringColor = nox_color_red
		}
	} else {
		switch c.srv.Rand.Other.Int(0, 2) {
		case 0:
			ringColor = nox_color_white_2523948
		case 1:
			ringColor = defaultSkyBlue_85B7D0
		case 2:
			ringColor = defaultBlue_85B470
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
	ringRadius := int32(selectionRingClearance_47748B)
	switch target.Shape.Kind {
	case server.ShapeKindCircle:
		ringRadius += server.X87TruncateSignedDWORD419A70(target.Shape.Circle.Radius)
	case server.ShapeKindBox:
		dimensions := legacycrt.Add53TowardZero(float64(target.Shape.Box.Height), float64(target.Shape.Box.Width))
		ringRadius += server.X87TruncateSignedDWORD419A70(legacycrt.Float32TowardZero(dimensions)) / 2
	}
	screenCenter := viewport.ToScreenPos(target.WorldPosition)
	// 004774CD through 004774DE translate the center with DWORD arithmetic.
	screenX, screenY := int(int32(screenCenter.X)), int(int32(screenCenter.Y))
	drawState := c.r.Data()
	drawState.SetColor2(ringColor)
	drawState.SetAlphaEnabled(true)
	drawState.SetAlpha(selectionRingEdgeAlpha_4774EC)
	c.r.DrawCircle(screenX, screenY, int(ringRadius-1), ringColor)
	c.r.DrawCircle(screenX, screenY, int(ringRadius+1), ringColor)
	drawState.SetAlphaEnabled(false)
	c.r.DrawCircle(screenX, screenY, int(ringRadius), ringColor)
}
