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

// rasterizeSightMask_497103 compacts the polygon, then rebuilds the scanlines
// even for an empty polygon. GAME.EXE PE32 file offset 0x097103.
func (c *Client) rasterizeSightMask_497103() {
	c.buildSightScanlines_4C52E0(c.Sight.SightMaskPolygon_496150())
}
