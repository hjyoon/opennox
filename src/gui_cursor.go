package opennox

import (
	"image"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

const cursorSize = 64

func (c *Client) getCursorAnimFrame(ref *legacy.ImageRef, dt int) *noxrender.Image {
	if ref == nil {
		return nil
	}
	anim := ref.Field24ptr()
	ts := int(c.GetInputSeq()) + dt
	imgs := anim.Images()
	switch anim.AnimType {
	case 0: // OneShot
		ind := (ts - int(anim.Field_3)) / (int(anim.Field_2_1) + 1)
		if ind+1 >= len(imgs) {
			ind = len(imgs) - 1
			legacy.CallImageRefAnimationEnd(ref)
		}
		return c.r.Bag.AsImage(imgs[ind])
	case 2: // Loop
		ind := ts / (int(anim.Field_2_1) + 1)
		ind %= len(imgs)
		return c.r.Bag.AsImage(imgs[ind])
	default:
		return nil
	}
}

func (c *Client) drawImageAnimationFrame_4BE710(ref *legacy.ImageRef, pos image.Point, frameIndex int) {
	anim := ref.Field24ptr()
	imgs := anim.Images()
	img := c.r.Bag.AsImage(imgs[frameIndex])
	if c.drawingCursor_973C5C {
		c.r.drawSoftwareCursor_48B3F0(img, pos)
	} else {
		c.r.DrawImageAt(img, pos)
	}
}
