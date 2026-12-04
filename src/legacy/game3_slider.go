package legacy

import (
	"image"
	"math"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// This is a scalar 16-byte record. Window, owner and thumb pointers are typed
// native fields on gui.Window, never appended to this record as DWORDs.
type game3SliderData struct {
	Min, Max int32
	Scale    float32
	Value    int32
}

func game3Slider(w *gui.Window) *game3SliderData {
	if w == nil {
		return nil
	}
	return (*game3SliderData)(w.WidgetData)
}
func sliderWidgetEvent(w *gui.Window, e int, a, b uintptr) uintptr {
	if w == nil {
		return 0
	}
	r := w.DispatchWindowMessage(gui.AsWindowEvent(e, a, b))
	if r == nil {
		return 0
	}
	return r.EventRespC()
}
func game3SliderThumb(w *gui.Window, x, y int32) {
	if w != nil && w.LastChild() != nil {
		w.LastChild().SetPos(image.Pt(int(x), int(y)))
	}
}
func game3WidgetNotify(w *gui.Window, owner *gui.Window, e int, value int32) {
	owner.DispatchWindowMessage(gui.AsWindowPointerEvent(e, unsafe.Pointer(w), uintptr(value)))
}

// Finite, representable conversion matches C truncation toward zero. The
// legacy out-of-range/NaN conversion was undefined; native policy yields the
// x86 indefinite int rather than depending on the host's int width.
func game3Trunc(v float64) int32 {
	if math.IsNaN(v) || v >= 2147483648 || v < -2147483648 {
		return math.MinInt32
	}
	return int32(v)
}
func game3SliderKey(w *gui.Window, d *game3SliderData, vertical bool, key uintptr, pressed uintptr) int32 {
	next, prev, inc, dec := uintptr(15), uintptr(200), uintptr(203), uintptr(205)
	if vertical {
		prev, inc, dec = 203, 200, 208
	}
	if key == next || (!vertical && key == 208) || (vertical && key == 205) {
		return 1
	}
	if key == prev {
		return 1
	}
	if key != inc && key != dec {
		return 0
	}
	if pressed != 2 || d == nil {
		return 1
	}
	if key == inc {
		if d.Value >= d.Max-1 {
			return 1
		}
		d.Value += 2
	} else {
		if d.Value <= d.Min+1 {
			return 1
		}
		d.Value -= 2
	}
	game3WidgetNotify(w, w.DrawData().Window, 16393, d.Value)
	if vertical {
		game3SliderThumb(w, 0, game3Trunc(float64(d.Max-d.Value)*float64(d.Scale)))
	} else {
		game3SliderThumb(w, game3Trunc(float64(d.Value-d.Min)*float64(d.Scale)), 0)
	}
	return 1
}
func game3SliderInput(w *gui.Window, vertical bool, e int, a, b uintptr) int32 {
	if w == nil {
		return 0
	}
	d := game3Slider(w)
	switch e {
	case 5:
		return 1
	case 6, 7:
		pos := w.GlobalPos()
		p := int32(uint16(a))
		origin, size := int32(pos.X), int32(w.Size().X)
		if vertical {
			p = int32(uint16(a >> 16))
			origin, size = int32(pos.Y), int32(w.Size().Y)
		}
		if p > size+origin-10 {
			p = size + origin - 10
		}
		if vertical {
			game3SliderThumb(w, 0, p-origin-5)
		} else {
			game3SliderThumb(w, p-origin-5, 0)
		}
		sliderWidgetEvent(w, 0x4000, 0, a)
		return 1
	case 8:
		if uint32(w.DrawData().Style)&0x100 != 0 {
			game3WidgetNotify(w, w.DrawData().Window, 0x4000, 0)
		}
		return 1
	case 17, 18:
		if uint32(w.DrawData().Style)&0x100 != 0 {
			color := w.DrawData().EnColorVal
			event := 16390
			if e == 17 {
				color = w.DrawData().HlColorVal
				event = 16389
			}
			w.DrawData().SetBackgroundColor(noxcolor.RGBA5551(color))
			game3WidgetNotify(w, w.DrawData().Window, event, 0)
			if e == 17 {
				w.Focus()
			}
		}
		return 1
	case 21:
		return game3SliderKey(w, d, vertical, a, b)
	}
	return 0
}

func game3SliderPre(w *gui.Window, vertical bool, e int, a, b uintptr) int32 {
	if w == nil {
		return 0
	}
	d := game3Slider(w)
	if e == 2 {
		alloc.FreeWithCRT(w.WidgetData)
		w.WidgetData = nil
		return 0
	}
	if d == nil {
		return 0
	}
	switch e {
	case 16394:
		value := int32(a)
		if value >= d.Min && value <= d.Max {
			d.Value = value
			if vertical {
				game3SliderThumb(w, 0, game3Trunc(float64(d.Max-value)*float64(d.Scale)))
			} else {
				game3SliderThumb(w, game3Trunc(float64(value)*float64(d.Scale)), 0)
			}
		}
		return 0
	case 16395:
		d.Min = int32(a)
		d.Max = int32(b)
		d.Value = d.Min
		delta := d.Max - d.Min
		d.Scale = 0
		size := int32(w.Size().X)
		if vertical {
			size = int32(w.Size().Y)
		}
		if delta != 0 {
			d.Scale = float32(size-10) / float32(delta)
		}
		if vertical {
			game3SliderThumb(w, 0, game3Trunc(float64(delta)*float64(d.Scale)))
		} else {
			game3SliderThumb(w, 0, 0)
		}
		return 0
	case 0x4007:
		if vertical {
			game3WidgetNotify(w, w.Parent(), 16396, d.Value)
		}
		return 0
	case 23:
		if a != 0 {
			w.DrawData().StateFlags |= 2
		} else {
			w.DrawData().StateFlags &^= 2
		}
		sliderWidgetEvent(w.Parent(), 16387, a, uintptr(w.ID()))
		return 1
	case 0x4000:
		pos := w.GlobalPos()
		cursor, origin, size := int32(uint16(b)), int32(pos.X), int32(w.Size().X)
		if vertical {
			cursor, origin, size = int32(b>>16), int32(pos.Y), int32(w.Size().Y)
		}
		if cursor < origin {
			game3SliderThumb(w, 0, 0)
			if vertical {
				d.Value = d.Max
			} else {
				d.Value = d.Min
			}
		} else if cursor < origin+size {
			var value int32
			if d.Scale != 0 {
				value = game3Trunc(float64(cursor-origin) / float64(d.Scale))
			} else if !vertical {
				value = d.Min
			}
			if value > d.Max {
				value = d.Max
			}
			if vertical {
				d.Value = d.Max - value
			} else {
				d.Value = value
			}
		} else {
			if vertical {
				var thumb int32
				if w.LastChild() != nil {
					thumb = int32(w.LastChild().Size().Y)
				}
				game3SliderThumb(w, 0, size-thumb)
				d.Value = d.Min
			} else {
				var thumb int32
				if w.LastChild() != nil {
					thumb = int32(w.LastChild().Size().X)
				}
				game3SliderThumb(w, size-thumb, 0)
				d.Value = d.Max
			}
		}
		game3WidgetNotify(w, w.Parent(), 16393, d.Value)
		return 0
	}
	return 0
}

func game3SliderInstall(w *gui.Window, vertical bool) int32 {
	if w == nil {
		return 0
	}
	image := uint32(w.Flags)&0x80 != 0
	var input gui.WindowFunc
	var draw gui.WindowDrawFunc
	if vertical {
		input = func(win *gui.Window, e gui.WindowEvent) gui.WindowEventResp {
			ev := e.EventCode()
			a, b := e.EventArgsC()
			return gui.RawEventResp(game3SliderInput(win, true, ev, a, b))
		}
		draw = func(win *gui.Window, d *gui.WindowData) int {
			if image {
				return 1
			}
			return int(game3SliderDraw(win, d, true, false))
		}
	} else {
		input = func(win *gui.Window, e gui.WindowEvent) gui.WindowEventResp {
			ev := e.EventCode()
			a, b := e.EventArgsC()
			return gui.RawEventResp(game3SliderInput(win, false, ev, a, b))
		}
		draw = func(win *gui.Window, d *gui.WindowData) int {
			return int(game3SliderDraw(win, d, false, image))
		}
	}
	w.SetAllFuncs(input, draw, nil)
	return 0
}

func game3SliderDraw(w *gui.Window, d *gui.WindowData, vertical, usesImage bool) int32 {
	if w == nil || d == nil {
		return 1
	}
	p := w.GlobalPos()
	x, y, width, height := int(int32(p.X)), int(int32(p.Y)), int(int32(w.Size().X)), int(int32(w.Size().Y))
	render := GetClient().R2()
	if usesImage {
		img := d.BgImageHnd
		if uint32(w.Flags)&8 == 0 {
			img = d.DisImageHnd
		}
		if img != nil {
			render.DrawImageAt(render.GetBag().AsImage(img), image.Pt(x, y))
		}
		return 1
	}
	line, bg := uint32(d.EnColorVal), uint32(d.BgColorVal)
	if uint32(w.Flags)&8 != 0 {
		if uint32(d.StateFlags)&2 != 0 {
			if vertical {
				line = uint32(d.SelColorVal)
			}
			if uint32(d.HlColorVal) != 0x80000000 {
				color := noxcolor.RGBA5551(d.HlColorVal)
				render.Data().SetColor2(color)
				render.DrawBorder(x, y, width, height, color)
			}
		}
	} else {
		bg = uint32(d.DisColorVal)
	}
	if bg != 0x80000000 {
		color := noxcolor.RGBA5551(bg)
		render.Data().SetColor2(color)
		render.DrawRectFilledOpaque(x+1, y+1, width-2, height-2, color)
	}
	if line != 0x80000000 {
		color := noxcolor.RGBA5551(line)
		render.Data().SetColor2(color)
		if vertical {
			render.DrawRectFilledOpaque(x+width/2-1, y+4, 3, height-8, color)
		} else {
			render.DrawRectFilledOpaque(x, y+height/2-1, width, 3, color)
		}
	}
	return 1
}

func createGame3SliderThumb(parent *gui.Window, flags gui.StatusFlags, src *gui.WindowData) *gui.Window {
	if parent == nil || src == nil {
		return nil
	}
	draw := gui.WindowData{TextColorVal: src.TextColorVal, Window: parent, Style: 1}
	flags = (flags &^ 0x10) | 0x0c
	if flags&0x80 == 0 {
		draw.SelColorVal, draw.EnColorVal, draw.BgColorVal = src.SelColorVal, src.BgColorVal, src.EnColorVal
	} else {
		draw.EnImageHnd, draw.DisImageHnd, draw.SelImageHnd, draw.BgImageHnd, draw.HlImageHnd =
			src.EnImageHnd, src.DisImageHnd, src.SelImageHnd, src.BgImageHnd, src.HlImageHnd
	}
	width, height := int32(parent.Size().X), int32(10)
	if src.Style&0x10 != 0 {
		width, height = 10, int32(parent.Size().Y)
	}
	return gui.NewButtonOrCheckboxRaw(parent.GUI(), parent, flags, 0, 0, int(width), int(height), &draw)
}

func newGame3Slider(parent *gui.Window, flags gui.StatusFlags, x, y, width, height int32, draw *gui.WindowData, values *game3SliderData) *gui.Window {
	if draw == nil || values == nil {
		return nil
	}
	vertical := draw.Style&0x10 == 0
	if vertical && draw.Style&8 == 0 {
		return nil
	}
	var g *gui.GUI
	if parent != nil {
		g = parent.GUI()
	} else if front := GetClient(); front != nil && front.Cli() != nil {
		g = front.Cli().GUI
	}
	if g == nil {
		return nil
	}
	pre := func(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
		a, b := event.EventArgsC()
		return gui.RawEventResp(game3SliderPre(win, vertical, event.EventCode(), a, b))
	}
	win := g.NewWindowRaw(parent, flags|0x100, int(x), int(y), int(width), int(height), pre)
	if win == nil {
		return nil
	}
	game3SliderInstall(win, vertical)
	if draw.Window == nil {
		draw.Window = win
	}
	win.CopyDrawData(draw)
	createGame3SliderThumb(win, flags|0x100, draw)
	if values.Max == values.Min {
		values.Max = values.Min + 1
	}
	extent := width - 10
	if vertical {
		extent = height - 10
	}
	values.Scale = float32(float64(extent) / float64(values.Max-values.Min))
	data, free := alloc.New(game3SliderData{})
	if data == nil {
		win.Destroy()
		return nil
	}
	*data = *values
	win.WidgetData = unsafe.Pointer(data)
	win.AddCleanup(func() {
		if win.WidgetData == unsafe.Pointer(data) {
			free()
			win.WidgetData = nil
		}
	})
	return win
}
