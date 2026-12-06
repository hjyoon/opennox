package client

import (
	"image"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func (c *Client) DebugSightAdd() {
	c.Debug.showSightData = append(c.Debug.showSightData, c.Sight.GetSightPoints())
}

func (c *Client) drawDebugSight(arr []image.Point, gen int) {
	if len(arr) == 0 {
		return
	}
	prev := arr[len(arr)-1]
	colors := []noxcolor.Color16{
		noxcolor.RGB5551Color(0, 128, 0), // final
		noxcolor.RGB5551Color(255, 0, 0),
		noxcolor.RGB5551Color(255, 128, 0),
		noxcolor.RGB5551Color(255, 255, 0),
		noxcolor.RGB5551Color(255, 0, 255),
	}
	cl := colors[gen%len(colors)]
	for _, v := range arr {
		c.r.DrawLine(prev, v, cl)
		prev = v
	}
}

func (c *Client) DrawDebugSight(vp *noxrender.Viewport) {
	draw := c.r.Data()
	oldAlpha, oldEnabled := draw.Alpha(), draw.IsAlphaEnabled()
	defer func() {
		draw.SetAlpha(oldAlpha)
		draw.SetAlphaEnabled(oldEnabled)
	}()
	c.drawDebugSightFinal()
	c.drawDebugSightObjs(vp)
}

func (c *Client) drawDebugSightObjs(viewport *noxrender.Viewport) {
	draw := c.r.Data()
	draw.SetAlpha(255)
	draw.SetAlphaEnabled(false)
	for _, span := range c.Sight.getSightObjs() {
		worldStart, worldEnd := c.Sight.projectSightSpan_49642C(viewport, span)
		edgeColor := noxcolor.RGB5551Color(255, 0, 0)
		switch span.Kind {
		case sightKindWall:
			edgeColor = noxcolor.RGB5551Color(0, 255, 0)
		case sightKindCircle:
			edgeColor = noxcolor.RGB5551Color(0, 0, 255)
		case sightKindDoor:
			edgeColor = noxcolor.RGB5551Color(255, 0, 255)
		case sightKindBoxNorthWest, sightKindBoxNorthEast, sightKindBoxSouthWest, sightKindBoxSouthEast, sightKindBoxNorthSouth, sightKindBoxWestEast:
			edgeColor = noxcolor.RGB5551Color(0, 255, 255)
		case sightKindSoftEdge:
			edgeColor = noxcolor.RGB5551Color(255, 255, 255)
		}
		screenStart := viewport.ToScreenPos(worldStart.Point())
		screenEnd := viewport.ToScreenPos(worldEnd.Point())
		c.r.DrawLine(screenStart, screenEnd, edgeColor)
	}
}

func (c *Client) drawDebugSightFinal() {
	draw := c.r.Data()
	draw.SetAlpha(256 / 3)
	draw.SetAlphaEnabled(true)
	arrs := c.Debug.showSightData
	c.Debug.showSightData = nil
	for i, arr := range arrs {
		c.drawDebugSight(arr, i+1)
	}
	c.drawDebugSight(c.Sight.GetSightPoints(), 0)
}
