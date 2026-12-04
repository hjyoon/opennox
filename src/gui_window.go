package opennox

import (
	"image"

	"github.com/opennox/libs/env"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
)

func init() {
	if env.IsDevMode() || env.IsE2E() {
		gui.AnimSpeed = 5
	}
}

func (c *Client) guiLoadBorderImages() {
	c.GUI.SetBorders(gui.Borders{
		CornerUL:        loadNamedImage_42F970("BorderCornerUL"),
		CornerUR:        loadNamedImage_42F970("BorderCornerUR"),
		CornerLL:        loadNamedImage_42F970("BorderCornerLL"),
		CornerLR:        loadNamedImage_42F970("BorderCornerLR"),
		Horizontal:      loadNamedImage_42F970("BorderHorizontal"),
		HorizontalShort: loadNamedImage_42F970("BorderHorizontalShort"),
		Vertical:        loadNamedImage_42F970("BorderVertical"),
		VerticalShort:   loadNamedImage_42F970("BorderVerticalShort"),
	})
}

func createMenuSlideAnimation_43C5B0(window *gui.Window, shownX, shownY, hiddenX, hiddenY, slideInX, slideInY, slideOutX, slideOutY int) *gui.Anim {
	animation := gui.NewAnim(window, image.Pt(shownX, shownY), image.Pt(hiddenX, hiddenY), image.Pt(slideInX, slideInY), image.Pt(slideOutX, slideOutY))
	clientPlaySoundSpecial(sound.SoundShellSlideIn, 100)
	return animation
}
