package opennox

import (
	noxcolor "github.com/opennox/libs/color"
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
	hostile := target.Class().Has(object.MaskUnits) && legacy.ClientFriendListed_495A80(target.NetCode32) == 0
	maxRoll := 2
	if hostile {
		maxRoll = 1
	}
	colorWord := legacy.SelectionRingColor_4773C0(hostile, c.srv.Rand.Other.Int(0, maxRoll))
	// GAME.EXE reloads the highlighted drawable at 0047744C.
	target = legacy.CursorHighlight_6E0154()
	if target != nil && !target.Class().Has(object.ClassTrigger) {
		c.drawSelectionRing_477470(viewport, colorWord, target)
	}
}

// drawSelectionRing_477470 follows the collision shape at Drawable +0x2C.
// GAME.EXE at PE32 file offset 0x077470 draws the two translucent edges before
// drawing the opaque ring between them.
func (c *Client) drawSelectionRing_477470(viewport *noxrender.Viewport, colorWord uint32, target *client.Drawable) {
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
	drawState.SetColor2Packed(colorWord)
	ringColor := noxcolor.RGBA5551(colorWord)
	drawState.SetAlphaEnabled(true)
	drawState.SetAlpha(selectionRingEdgeAlpha_4774EC)
	c.r.DrawCircle(screenX, screenY, int(ringRadius-1), ringColor)
	c.r.DrawCircle(screenX, screenY, int(ringRadius+1), ringColor)
	drawState.SetAlphaEnabled(false)
	c.r.DrawCircle(screenX, screenY, int(ringRadius), ringColor)
}
