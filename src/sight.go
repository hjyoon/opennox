//go:build !server

package opennox

import (
	"github.com/opennox/opennox/v1/client"
)

func (c *Client) DrawableInSight_4984B0(dr *client.Drawable) bool {
	if dr.DrawFuncPtr == nil {
		return false
	}
	if dr == c.ClientPlayerUnit() {
		return true
	}
	return c.Sight.DrawableBoundsInSight_4984B0(c.Viewport(), dr)
}

func (c *Client) drawSightMask_496150() {
	vertices := c.Sight.SightMaskPolygon_496150()
	if len(vertices) == 0 {
		return
	}
	c.buildSightScanlines_4C52E0(vertices)
}
