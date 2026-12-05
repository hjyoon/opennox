package legacy

import (
	"image"

	"github.com/opennox/libs/noximage"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
)

var inventoryAlternateIconBuffer *noximage.Image16

func drawInventoryAlternatePair(win *gui.Window, weapon, shield *client.Drawable) {
	r := win.GUI().Render()
	if r == nil {
		return
	}
	pos, size := win.GlobalPos(), win.Size()
	mid := size.X / 2
	// The original shortcut label occupies the bottom of the slot.
	drawInventoryAlternateMiniature(r, weapon, image.Rect(2, 2, mid-1, size.Y-14).Add(pos))
	drawInventoryAlternateMiniature(r, shield, image.Rect(mid+1, 2, size.X-2, size.Y-14).Add(pos))
}

func drawInventoryAlternateMiniature(r *noxrender.NoxRender, item *client.Drawable, area image.Rectangle) {
	if item.DrawFuncPtr == nil || area.Empty() {
		return
	}
	if inventoryAlternateIconBuffer == nil {
		inventoryAlternateIconBuffer = noximage.NewImage16(image.Rect(0, 0, 64, 64))
	}
	source := inventoryAlternateIconBuffer
	clear(source.Pix)
	live, data := r.PixBuffer(), r.Data()
	previous, previousPos := *data, item.WorldPosition
	defer func() {
		r.SetPixBuffer(live)
		*data = previous
		item.WorldPosition = previousPos
	}()
	r.SetPixBuffer(source)
	data.SetRenderBounds(source.Rect)
	data.SetClip(true)
	data.SetImageClipBounds(source.Rect)
	data.SetPrimitiveClipBounds(image.Rectangle{Max: source.Rect.Max.Sub(image.Pt(1, 1))})
	data.SetAlphaEnabled(false)
	item.WorldPosition = source.Rect.Size().Div(2)
	view := noxrender.Viewport{Screen: source.Rect, World: source.Rect, Size: source.Rect.Size()}
	item.CallDrawUnchecked(&view)

	var icon image.Rectangle
	for y := 0; y < source.Rect.Dy(); y++ {
		for x := 0; x < source.Rect.Dx(); x++ {
			if source.Pix[source.PixOffset(x, y)] != 0 {
				icon = icon.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if icon.Empty() {
		return
	}
	w, h := min(area.Dx(), icon.Dx()), min(area.Dy(), icon.Dy())
	if w*icon.Dy() > h*icon.Dx() {
		w = max(1, h*icon.Dx()/icon.Dy())
	} else {
		h = max(1, w*icon.Dy()/icon.Dx())
	}
	origin := area.Min.Add(area.Size().Sub(image.Pt(w, h)).Div(2))
	dest := image.Rectangle{Min: origin, Max: origin.Add(image.Pt(w, h))}.Intersect(live.Rect)
	if previous.Clip() {
		dest = dest.Intersect(previous.ImageClipBounds())
	}
	for y := dest.Min.Y; y < dest.Max.Y; y++ {
		sy := icon.Min.Y + (y-origin.Y)*icon.Dy()/h
		for x := dest.Min.X; x < dest.Max.X; x++ {
			sx := icon.Min.X + (x-origin.X)*icon.Dx()/w
			if pixel := source.Pix[source.PixOffset(sx, sy)]; pixel != 0 {
				live.Pix[live.PixOffset(x, y)] = pixel
			}
		}
	}
}
