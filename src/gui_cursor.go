package opennox

import (
	"image"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

const cursorSize = 64

func (c *Client) currentImageAnimationFrame_4BE640(ref *legacy.ImageRef, inputTickOffset int) *noxrender.Image {
	if ref == nil {
		return nil
	}
	anim := ref.Animation()
	inputTick := int(c.GetInputSeq()) + inputTickOffset
	frames := anim.Images()
	switch anim.PlaybackMode {
	case legacy.ImageAnimationOneShot:
		frameIndex := (inputTick - int(anim.StartInputTick)) / (int(anim.FrameDelay) + 1)
		if frameIndex+1 >= len(frames) {
			frameIndex = len(frames) - 1
			legacy.CallImageRefAnimationEnd(ref)
		}
		return c.r.Bag.AsImage(frames[frameIndex])
	case legacy.ImageAnimationLoop:
		frameIndex := inputTick / (int(anim.FrameDelay) + 1)
		frameIndex %= len(frames)
		return c.r.Bag.AsImage(frames[frameIndex])
	default:
		return nil
	}
}

func (c *Client) drawImageAnimationFrame_4BE710(ref *legacy.ImageRef, pos image.Point, frameIndex int) {
	anim := ref.Animation()
	frames := anim.Images()
	img := c.r.Bag.AsImage(frames[frameIndex])
	if c.drawingCursor_973C5C {
		c.r.drawSoftwareCursor_48B3F0(img, pos)
	} else {
		c.r.DrawImageAt(img, pos)
	}
}
