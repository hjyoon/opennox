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
		CornerUL:        nox_xxx_gLoadImg("BorderCornerUL"),
		CornerUR:        nox_xxx_gLoadImg("BorderCornerUR"),
		CornerLL:        nox_xxx_gLoadImg("BorderCornerLL"),
		CornerLR:        nox_xxx_gLoadImg("BorderCornerLR"),
		Horizontal:      nox_xxx_gLoadImg("BorderHorizontal"),
		HorizontalShort: nox_xxx_gLoadImg("BorderHorizontalShort"),
		Vertical:        nox_xxx_gLoadImg("BorderVertical"),
		VerticalShort:   nox_xxx_gLoadImg("BorderVerticalShort"),
	})
}

func createMenuSlideAnimation_43C5B0(window *gui.Window, shownX, shownY, hiddenX, hiddenY, slideInX, slideInY, slideOutX, slideOutY int) *gui.Anim {
	animation := gui.NewAnim(window, image.Pt(shownX, shownY), image.Pt(hiddenX, hiddenY), image.Pt(slideInX, slideInY), image.Pt(slideOutX, slideOutY))
	clientPlaySoundSpecial(sound.SoundShellSlideIn, 100)
	return animation
}
