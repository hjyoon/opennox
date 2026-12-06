package opennox

import (
	"image"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

const cursorSize = 64

func (c *Client) currentImageAnimationFrame_4BE640(ref *legacy.ImageRef, inputTickOffset int) *noxrender.Image {
	inputTick := uint32(c.GetInputSeq()) + uint32(inputTickOffset)
	handle := ref.FrameAtInputTick_4BE640(inputTick, legacy.CallImageRefAnimationEnd)
	return c.r.Bag.AsImage(handle)
}

// drawImageAnimationFrame_4BE710 dispatches a specified frame to the standard
// blitter or software cursor. GAME.EXE PE32 file offset 0x0BE710.
func (c *Client) drawImageAnimationFrame_4BE710(ref *legacy.ImageRef, pos image.Point, frameIndex int) {
	handle := ref.Animation().Frame(frameIndex)
	if handle == nil {
		return
	}
	img := c.r.Bag.AsImage(handle)
	if c.drawingCursor_973C5C {
		c.r.drawSoftwareCursor_48B3F0(img, pos)
	} else {
		c.r.DrawImageAt(img, pos)
	}
}
