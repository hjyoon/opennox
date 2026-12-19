//go:build !server

package opennox

import (
	"image"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

type projectileTailState struct {
	point, anchor image.Point
	paletteIndex  int
	remaining     int32
}

// projectileTailState_4B5E10 shares the endpoint and fade calculations of
// GAME.EXE 004B5E10, 004B5F30, 004B6050 and 004B6120. Only the magic tail
// divides the shifted lifetime as an unsigned DWORD at 004B5E7F.
func projectileTailState_4B5E10(drawable *client.Drawable, viewport *noxrender.Viewport, frame, span uint32, extraHeight int, unsignedFade bool) projectileTailState {
	remaining := int32(drawable.ExpiryFrame - frame)
	if remaining <= 0 || span == 0 {
		return projectileTailState{}
	}
	fade := remaining << 6
	var index int32
	if unsignedFade {
		index = int32(uint32(fade) / span)
	} else {
		index = fade / int32(span)
	}
	// A negative index can only come from an invalid lifetime or tick rate.
	// Keep the previous Go palette bound for those inputs.
	if index < 0 || index >= 64 {
		index = 63
	}

	height := int32(drawable.Z() + int(int16(drawable.SpriteZOffset)) + extraHeight)
	tail := drawable.UnionTrail()
	anchor := image.Pt(int(int32(tail.AnchorX)), int(int32(tail.AnchorY)))
	return projectileTailState{
		point:        projectileTailScreenPoint_4B5E34(viewport, drawable.Pos(), height),
		anchor:       projectileTailScreenPoint_4B5E34(viewport, anchor, height),
		paletteIndex: int(index),
		remaining:    remaining,
	}
}

func projectileTailScreenPoint_4B5E34(viewport *noxrender.Viewport, worldPoint image.Point, height int32) image.Point {
	point := viewport.ToScreenPos(worldPoint)
	return image.Pt(int(int32(point.X)), int(int32(point.Y)-height))
}

// drawProjectileTailSegment_4B5EDD writes the palette DWORD before drawing
// the two points with alpha 128. GAME.EXE PE32 file offset 0x0B5EDD.
func (c *Client) drawProjectileTailSegment_4B5EDD(tail projectileTailState, color uint32) {
	data := c.r.Data()
	data.SetColor2Packed(color)
	data.SetAlphaEnabled(true)
	data.SetAlpha(128)
	c.r.DrawLineFromPointsPacked(data.Color2Packed(), tail.point, tail.anchor)
	data.SetAlphaEnabled(false)
}
