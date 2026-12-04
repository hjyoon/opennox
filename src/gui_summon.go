package opennox

import (
	"image"

	"github.com/opennox/opennox/v1/client/gui"
)

func drawSummonCommandPopup_4C26F0(window *gui.Window) int {
	pos := window.GlobalPos()
	x, y := pos.X, pos.Y
	size := window.Size()
	width, height := size.X, size.Y
	r := noxClient.r
	r.DrawRectFilledAlpha(x, y, width, height)
	r.DrawVector(
		image.Point{X: x + 1, Y: y},
		image.Point{X: width - 2, Y: 0},
		nox_color_darkBlue,
	)
	r.DrawVector(
		image.Point{X: x + 1, Y: y + height},
		image.Point{X: width - 2, Y: 0},
		nox_color_darkBlue,
	)
	r.DrawVector(
		image.Point{X: x, Y: y + 1},
		image.Point{X: 0, Y: height - 2},
		nox_color_darkBlue,
	)
	r.DrawVector(
		image.Point{X: x + width, Y: y + 1},
		image.Point{X: 0, Y: height - 2},
		nox_color_darkBlue,
	)
	window.GUI().ViewportMarginsDirty_973F78 = 1
	return 1
}
