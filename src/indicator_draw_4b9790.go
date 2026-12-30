//go:build !server

package opennox

import (
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

func init() {
	legacy.Nox_thing_player_waypoint_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return drawPlayerWaypoint4B9790(noxClient.r, dr, vp, noxClient.srv.Frame)
	}
	legacy.Nox_thing_pressure_plate_draw = func(vp *noxrender.Viewport, dr *client.Drawable) int {
		return drawPressurePlate4BBB30(noxClient.r, dr, vp)
	}
}

type indicatorLine4B9790 struct {
	from image.Point
	to   image.Point
}

type indicatorDrawKind4B9790 uint8

const (
	indicatorDrawUnknown4B9790 indicatorDrawKind4B9790 = iota
	indicatorDrawPlayerWaypoint4B9790
	indicatorDrawPressurePlate4BBB30
)

func waypointScreenCenter4B9790(dr *client.Drawable, vp *noxrender.Viewport) image.Point {
	// The waypoint projects from the world origin. Its screen origin is zero.
	return image.Pt(int(int32(dr.WorldPosition.X)-int32(vp.World.Min.X)),
		int(int32(dr.WorldPosition.Y)-int32(vp.World.Min.Y)))
}

func offsetIndicatorPoint(base image.Point, x, y int) image.Point {
	return image.Pt(int(int32(base.X)+int32(x)), int(int32(base.Y)+int32(y)))
}

func waypointRingEdges4C32A0(center image.Point) [16]indicatorLine4B9790 {
	point := func(angle int) image.Point {
		dir := sincosTable16[angle]
		// GAME.EXE 004C3303 uses SAR on signed offsets.
		return offsetIndicatorPoint(center, (10*dir.X)>>4, (10*dir.Y)>>4)
	}
	var edges [16]indicatorLine4B9790
	first := point(0)
	from := first
	for i := 0; i < len(edges)-1; i++ {
		to := point((i + 1) * 16)
		edges[i] = indicatorLine4B9790{from: from, to: to}
		from = to
	}
	// GAME.EXE 004C3364 closes from the first point to the last.
	edges[len(edges)-1] = indicatorLine4B9790{from: first, to: from}
	return edges
}

func waypointStarEdges_4B97EB(center image.Point, frame uint32) [5]indicatorLine4B9790 {
	var edges [5]indicatorLine4B9790
	angle := uint8(2 * uint8(frame))
	for i := range edges {
		next := angle + 102
		dir1 := sincosTable16[angle]
		dir2 := sincosTable16[next]
		edges[i] = indicatorLine4B9790{
			from: offsetIndicatorPoint(center, 10*dir1.X/16, 10*dir1.Y/16),
			to:   offsetIndicatorPoint(center, 10*dir2.X/16, 10*dir2.Y/16),
		}
		angle = next
	}
	return edges
}

func drawIndicatorEdges(render legacy.Render2, edges []indicatorLine4B9790) {
	data := render.Data()
	for _, edge := range edges {
		render.AddPoint(edge.from)
		render.AddPoint(edge.to)
		render.DrawLineFromPointsPacked(data.Color2Packed())
	}
}

func drawPlayerWaypoint4B9790(render legacy.Render2, dr *client.Drawable, vp *noxrender.Viewport, frame func() uint32) int {
	ink := memmap.Uint32(0x85B3FC, legacy.DefaultRedColorOffset_85B7A8)
	ring := waypointRingEdges4C32A0(waypointScreenCenter4B9790(dr, vp))
	data := render.Data()
	data.SetColor2Packed(ink)
	data.SetAlphaEnabled(true)
	drawIndicatorEdges(render, ring[:])
	data.SetAlphaEnabled(false)

	// GAME.EXE 004B97BC reloads the center and frame after the ring draw.
	star := waypointStarEdges_4B97EB(waypointScreenCenter4B9790(dr, vp), frame())
	data.SetAlphaEnabled(true)
	data.SetColor2Packed(ink)
	drawIndicatorEdges(render, star[:])
	data.SetAlphaEnabled(false)
	return 1
}

func pressurePlateHasOutline4BBB30(dr *client.Drawable) bool {
	effect := dr.UnionPlateColors()
	return effect.PrimaryRGBAndSecondaryRed != 0 || uint16(effect.SecondaryGreenBlue) != 0
}

func pressurePlateOutlineColor4BBC45(dr *client.Drawable, layer int) uint32 {
	effect := dr.UnionPlateColors()
	first := effect.PrimaryRGBAndSecondaryRed
	if layer == 0 {
		return noxcolor.RGB5551Color(byte(first), byte(first>>8), byte(first>>16)).Color32()
	}
	last := effect.SecondaryGreenBlue
	return noxcolor.RGB5551Color(byte(first>>24), byte(last), byte(last>>8)).Color32()
}

func pressurePlateEdges4BBB30(dr *client.Drawable, vp *noxrender.Viewport) [2][4]indicatorLine4B9790 {
	box := dr.ScreenBoxEdges(vp)
	var layers [2][4]indicatorLine4B9790
	for layer := range layers {
		for i, edge := range box {
			layers[layer][i] = indicatorLine4B9790{
				from: offsetIndicatorPoint(edge[0], layer, 0),
				to:   offsetIndicatorPoint(edge[1], layer, 0),
			}
		}
	}
	return layers
}

func drawPressurePlate4BBB30(render legacy.Render2, dr *client.Drawable, vp *noxrender.Viewport) int {
	if !pressurePlateHasOutline4BBB30(dr) {
		return 1
	}
	data := render.Data()
	for layer, edges := range pressurePlateEdges4BBB30(dr, vp) {
		// GAME.EXE 004BBC45 reads each layer's RGB just before drawing it.
		data.SetColor2Packed(pressurePlateOutlineColor4BBC45(dr, layer))
		drawIndicatorEdges(render, edges[:])
	}
	return 1
}

func indicatorDrawKindFor4B9790(fn unsafe.Pointer) indicatorDrawKind4B9790 {
	switch fn {
	case legacy.Get_nox_thing_player_waypoint_draw():
		return indicatorDrawPlayerWaypoint4B9790
	case legacy.Get_nox_thing_pressure_plate_draw():
		return indicatorDrawPressurePlate4BBB30
	default:
		return indicatorDrawUnknown4B9790
	}
}

func (c *Client) callIndicatorDraw4B9790(dr *client.Drawable, vp *noxrender.Viewport) (int, bool) {
	switch indicatorDrawKindFor4B9790(dr.DrawFuncPtr) {
	case indicatorDrawPlayerWaypoint4B9790:
		return drawPlayerWaypoint4B9790(c.r, dr, vp, c.srv.Frame), true
	case indicatorDrawPressurePlate4BBB30:
		return drawPressurePlate4BBB30(c.r, dr, vp), true
	default:
		return 0, false
	}
}
