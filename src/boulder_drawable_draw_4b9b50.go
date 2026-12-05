//go:build !server

package opennox

import (
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

func init() {
	legacy.Nox_thing_boulder_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return noxClient.drawBoulder4B9B50(dr, vp)
	}
}

// boulderDrawFrame4B9B50 advances the 32-frame rolling animation and returns
// the image index. Keeping this state access in Go avoids interpreting the
// native Drawable through the original PE32 byte offsets.
func boulderDrawFrame4B9B50(dr *client.Drawable) int {
	effect := dr.UnionBoulder()
	if effect.LastRollX == 0 && effect.LastRollY == 0 {
		effect.LastRollX = uint32(dr.WorldPosition.X)
		effect.LastRollY = uint32(dr.WorldPosition.Y)
	}

	dx := int32(uint32(dr.WorldPosition.X) - effect.LastRollX)
	dy := int32(uint32(dr.WorldPosition.Y) - effect.LastRollY)
	if int64(dx)*int64(dx)+int64(dy)*int64(dy) < 100 {
		return int(effect.RollFrame + effect.OrientationFrameBase)
	}

	if dx <= 0 {
		if dy > 0 {
			effect.OrientationFrameBase = 0
			advanceBoulderFrame4B9B50(effect)
		} else {
			effect.OrientationFrameBase = 16
			retreatBoulderFrame4B9B50(effect)
		}
	} else if dy > 0 {
		effect.OrientationFrameBase = 16
		advanceBoulderFrame4B9B50(effect)
	} else {
		effect.OrientationFrameBase = 0
		retreatBoulderFrame4B9B50(effect)
	}

	effect.LastRollX = uint32(dr.WorldPosition.X)
	effect.LastRollY = uint32(dr.WorldPosition.Y)
	return int(effect.RollFrame + effect.OrientationFrameBase)
}

func advanceBoulderFrame4B9B50(effect *client.DrawableUnionBoulder) {
	effect.RollFrame++
	if effect.RollFrame >= 16 {
		effect.RollFrame = 0
	}
}

func retreatBoulderFrame4B9B50(effect *client.DrawableUnionBoulder) {
	if effect.RollFrame != 0 {
		effect.RollFrame--
	} else {
		effect.RollFrame = 15
	}
}

func (c *Client) drawBoulder4B9B50(dr *client.Drawable, vp *noxrender.Viewport) int {
	if dr == nil {
		return 0
	}
	frame := boulderDrawFrame4B9B50(dr)
	if img, ok := staticRandomDrawImage(dr.DrawData, frame); ok {
		legacy.Nox_xxx_drawObject_4C4770_draw(vp, dr, img)
	}
	return 1
}

func (c *Client) callBoulderDraw4B9B50(dr *client.Drawable, vp *noxrender.Viewport) (int, bool) {
	if dr == nil || dr.DrawFuncPtr != legacy.Get_nox_thing_boulder_draw() {
		return 0, false
	}
	return c.drawBoulder4B9B50(dr, vp), true
}
