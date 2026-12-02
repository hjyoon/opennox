package gui

import "image"

type CanvasAnchor int

const (
	CanvasStart CanvasAnchor = iota
	CanvasCenter
	CanvasEnd
)

// OnCanvasResize registers a root window layout update for game canvas changes.
func (win *Window) OnCanvasResize(layout func(previous, current image.Point)) {
	if ext := win.ext(); ext != nil && layout != nil && !win.isNilOrDead() {
		ext.canvasResize = append(ext.canvasResize, layout)
	}
}

// AnchorToCanvas keeps the window's offset from the selected canvas edges or center.
func (win *Window) AnchorToCanvas(x, y CanvasAnchor) {
	win.OnCanvasResize(func(previous, current image.Point) {
		dx := int(x)*current.X/2 - int(x)*previous.X/2
		dy := int(y)*current.Y/2 - int(y)*previous.Y/2
		win.SetPos(win.Offs().Add(image.Pt(dx, dy)))
	})
}

// ResizeCanvas updates root geometry. Children follow their parent's position.
func (g *GUI) ResizeCanvas(previous, current image.Point) {
	for win := g.head; win != nil; win = win.Next() {
		if ext := win.ext(); ext != nil && !win.isNilOrDead() {
			for _, layout := range ext.canvasResize {
				layout(previous, current)
			}
		}
	}
}
