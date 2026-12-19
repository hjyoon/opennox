package opennox

import (
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

const (
	worldHealthBarWidth               = 2 // GAME.EXE 004B8F26 and 004BC133.
	otherPlayerHealthBarHeight_4B8EF3 = 48
	otherPlayerHealthBarOutlineMargin = 1
	teamHealthPercentScale            = 100
	monsterHealthBarMinHeight_4BC0D6  = 30
)

func worldHealthBarAnchor(viewport *noxrender.Viewport, drawable *client.Drawable) (x, y int32) {
	projected := viewport.ToScreenPos(drawable.Pos())
	radius := legacycrt.Float32TowardZero(2 * float64(drawable.Shape.Circle.Radius))
	return int32(projected.X) + server.X87TruncateSignedDWORD419A70(radius),
		int32(projected.Y) - int32(drawable.Z())
}

func drawWorldHealthBarFill(render legacy.Render2, left, top, height, fill int32, poisoned bool) {
	data := render.Data()
	background := legacy.Get_nox_color_black_2650656()
	data.SetColor2Packed(background)
	render.DrawRectFilledOpaquePacked(int(left), int(top), worldHealthBarWidth, int(height), background)

	var ink uint32
	if poisoned {
		ink = legacy.ClientHighlightColor_853BAC()
	} else {
		ink = memmap.Uint32(0x85B3FC, legacy.DefaultRedColorOffset_85B7A8)
	}
	data.SetColor2Packed(ink)
	render.DrawRectFilledOpaquePacked(int(left), int(top+height-fill), worldHealthBarWidth, int(fill), ink)
}

// drawOtherPlayerHealthBar_4B8EB0 uses the Quest health report and draws the
// poison-dependent outline after the fill.
func drawOtherPlayerHealthBar_4B8EB0(render legacy.Render2, viewport *noxrender.Viewport, drawable *client.Drawable, healthPercent int, poisoned bool) {
	if drawable == nil {
		return
	}
	const height = otherPlayerHealthBarHeight_4B8EF3
	left, anchorY := worldHealthBarAnchor(viewport, drawable)
	top := anchorY - height
	fill := int32(uint16(healthPercent)) * height / teamHealthPercentScale
	drawWorldHealthBarFill(render, left, top, height, fill, poisoned)

	var outline uint32
	if poisoned {
		outline = memmap.Uint32(0x85B3FC, legacy.DefaultDarkGreenColorOffset_85B7D4)
	} else {
		outline = legacy.Get_nox_color_violet_2598268()
	}
	const margin = otherPlayerHealthBarOutlineMargin
	render.Data().SetColor2Packed(outline)
	render.DrawBorderPacked(int(left-margin), int(top-margin), worldHealthBarWidth+2*margin, height+2*margin, outline)
}

// drawMonsterHealthBar_4BC080 centers the bar on the drawable's vertical
// bounds and scales its fill by the reported health and maximum.
func drawMonsterHealthBar_4BC080(render legacy.Render2, viewport *noxrender.Viewport, drawable *client.Drawable, currentHP, maximumHP int, poisoned bool) {
	if drawable == nil {
		return
	}
	left, anchorY := worldHealthBarAnchor(viewport, drawable)
	lowerZ, upperZ := float64(drawable.ZSizeMin), float64(drawable.ZSizeMax)
	extent := legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(upperZ, -lowerZ))
	height := max(monsterHealthBarMinHeight_4BC0D6, server.X87TruncateSignedDWORD419A70(extent))
	boundsSum := legacycrt.Float32TowardZero(legacycrt.Add53TowardZero(lowerZ, upperZ))
	top := anchorY - server.X87TruncateSignedDWORD419A70(boundsSum)/2 - height/2
	maximum := int32(uint16(maximumHP))
	if maximum == 0 {
		return
	}
	fill := height * int32(uint16(currentHP)) / maximum
	drawWorldHealthBarFill(render, left, top, height, fill, poisoned)
}
