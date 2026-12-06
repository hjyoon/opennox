//go:build !server

package opennox

import (
	"github.com/opennox/opennox/v1/client"
)

// DrawableInSight_4984B0 keeps the local player visible after checking the
// draw callback. GAME.EXE PE32 file offset 0x0984B0 reads the local drawable
// from 0x852980 before following the bounds path.
func (c *Client) DrawableInSight_4984B0(drawable *client.Drawable) bool {
	if drawable.DrawFuncPtr == nil {
		return false
	}
	if drawable == c.ClientPlayerUnit() {
		return true
	}
	return c.Sight.DrawableBoundsInSight_4984B0(c.Viewport(), drawable)
}

func (c *Client) drawSightMask_496150() {
	vertices := c.Sight.SightMaskPolygon_496150()
	if len(vertices) == 0 {
		return
	}
	c.buildSightScanlines_4C52E0(vertices)
}
