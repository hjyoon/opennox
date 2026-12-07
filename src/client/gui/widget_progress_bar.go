package gui

import (
	"fmt"
	"image"
	"unsafe"

	noxcolor "github.com/opennox/libs/color"
)

const (
	progressBarSetValueEvent        = 0x4020 // GAME.EXE 004CAF80.
	progressBarPercentFormat_5B4C54 = "%d%%" // GAME.EXE uses the equivalent %i%%.
)

type progressBarData struct {
	percent int32 // PE32 Window +0x20. GAME.EXE 004CAF9B stores the accepted percent.
}

func (d *progressBarData) CWidgetData() unsafe.Pointer {
	return unsafe.Pointer(d)
}

// NewProgressBarRaw constructs the progress window at GAME.EXE 004CAF10,
// PE32 file offset 0x0CAF10, using native-width handles for the owner and window.
func NewProgressBarRaw(g *GUI, parent *Window, status StatusFlags, x, y, width, height int, draw *WindowData) *Window {
	if g == nil || draw == nil || !draw.Style.IsProgressBar() {
		return nil
	}
	win := g.NewWindowRaw(parent, status&^StatusEnabled, x, y, width, height, setProgressBarPercent_4CAF80)
	if win == nil {
		return nil
	}
	data, release := newGUIData(g, progressBarData{})
	win.WidgetData = unsafe.Pointer(data)
	win.AddCleanup(func() {
		win.WidgetData = nil
		release()
	})
	setProgressBarDrawProcedure_4CAFB0(win)
	if draw.Window == nil {
		draw.Window = win
	}
	win.CopyDrawData(draw)
	return win
}

// setProgressBarDrawProcedure_4CAFB0 selects the image or rectangle drawing
// procedure. GAME.EXE PE32 file offset 0x0CAFB0.
func setProgressBarDrawProcedure_4CAFB0(win *Window) {
	if win.GetFlags().Has(StatusImage) {
		win.SetAllFuncs(nil, drawImageProgressBar_4CB1A0, nil)
	} else {
		win.SetAllFuncs(nil, drawPlainProgressBar_4CAFF0, nil)
	}
}

func progressBarState(win *Window) *progressBarData {
	if win == nil || win.WidgetData == nil {
		return nil
	}
	return (*progressBarData)(win.WidgetData)
}

func progressBarPercent(win *Window) int32 {
	data := progressBarState(win)
	if data == nil {
		return 0
	}
	return data.percent
}

// setProgressBarPercent_4CAF80 accepts the signed PE32 message word in
// 0..100. GAME.EXE PE32 file offset 0x0CAF80.
func setProgressBarPercent_4CAF80(win *Window, ev WindowEvent) WindowEventResp {
	if ev == nil || uint32(ev.EventCode()) != progressBarSetValueEvent {
		return nil
	}
	rawPercent, _ := ev.EventArgsC()
	percent := int32(rawPercent)
	if percent >= 0 && percent <= 100 {
		if data := progressBarState(win); data != nil {
			data.percent = percent
		}
	}
	return nil
}

// progressBarFillWidth_4CB067 uses the signed DWORD product that the plain
// and image paths divide by 100 at GAME.EXE 004CB067 and 004CB1CE.
func progressBarFillWidth_4CB067(width, percent int32) int32 {
	return width * percent / 100
}

// drawPlainProgressBar_4CAFF0 paints the background, fill, label, and border.
// GAME.EXE PE32 file offset 0x0CAFF0.
func drawPlainProgressBar_4CAFF0(win *Window, draw *WindowData) int {
	r := win.GUI().Render()
	if r == nil {
		return 1
	}
	position, size := win.GlobalPos(), win.Size()
	x, y := int32(position.X), int32(position.Y)
	width, height := int32(size.X), int32(size.Y)
	percent := progressBarPercent(win)
	if background := draw.BackgroundColor(); background.Color32() != noxcolor.Transparent32RGBA5551 {
		r.Data().SetColor2(background)
		r.DrawRectFilledOpaque(int(x), int(y), int(width), int(height), background)
	}
	if fill := draw.HighlightColor(); fill.Color32() != noxcolor.Transparent32RGBA5551 {
		r.Data().SetColor2(fill)
		fillWidth := progressBarFillWidth_4CB067(width, percent)
		r.DrawRectFilledOpaque(int(x), int(y), int(fillWidth), int(height), fill)
	}
	if textColor := draw.TextColor(); textColor.Color32() != noxcolor.Transparent32RGBA5551 {
		if win.GetFlags().Has(StatusSmoothText) {
			r.SetTextSmooting(true)
		}
		text := fmt.Sprintf(progressBarPercentFormat_5B4C54, percent)
		font := draw.Font()
		textSize := r.GetStringSizeWrapped(font, text, 64)
		textX := x + width/2 - int32(textSize.X)/2
		textY := y + height/2 - int32(textSize.Y)/2 + 1
		r.Data().SetTextColor(textColor)
		r.DrawStringWrapped(font, text, image.Rectangle{
			Min: image.Pt(int(textX), int(textY)),
			Max: image.Pt(int(textX+width), int(textY)),
		})
		r.SetTextSmooting(false)
	}
	if border := draw.EnabledColor(); border.Color32() != noxcolor.Transparent32RGBA5551 {
		r.Data().SetColor2(border)
		r.DrawBorder(int(x), int(y), int(width), int(height), border)
	}
	return 1
}

// drawImageProgressBar_4CB1A0 draws the meter with the current clipping mode.
// GAME.EXE PE32 file offset 0x0CB1A0.
func drawImageProgressBar_4CB1A0(win *Window, draw *WindowData) int {
	r := win.GUI().Render()
	if r == nil {
		return 1
	}
	size := win.Size()
	fillWidth := progressBarFillWidth_4CB067(int32(size.X), progressBarPercent(win))
	img := r.Bag.AsImage(draw.BgImageHnd)
	if img == nil || fillWidth <= 0 {
		return 1
	}

	data := r.Data()
	oldUseClip := data.Clip()
	position := win.GlobalPos()
	x, y := int32(position.X), int32(position.Y)
	origin := image.Pt(int(x), int(y))
	frame := r.PixBuffer()
	if frame == nil {
		return 1
	}
	// Even with clipping disabled, keep writes inside the backing surface.
	clip := frame.Rect
	if oldUseClip {
		requested := image.Rectangle{
			Min: origin,
			Max: image.Pt(int(x+fillWidth), int(y+int32(size.Y))),
		}
		clip = clip.Intersect(data.RenderBounds()).Intersect(requested)
	}
	if clip.Empty() {
		return 1
	}
	oldImageClip, oldPrimitiveClip := data.ImageClipBounds(), data.PrimitiveClipBounds()
	defer func() {
		data.SetClip(oldUseClip)
		data.SetImageClipBounds(oldImageClip)
		data.SetPrimitiveClipBounds(oldPrimitiveClip)
	}()
	data.SetClip(true)
	data.SetImageClipBounds(clip)
	data.SetPrimitiveClipBounds(image.Rectangle{Min: clip.Min, Max: clip.Max.Sub(image.Pt(1, 1))})
	r.DrawImage16(img, origin)
	return 1
}
