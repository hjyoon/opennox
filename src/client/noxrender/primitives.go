package noxrender

import (
	"image"
	"image/color"

	noxcolor "github.com/opennox/libs/color"
)

func fillPackedPixels(dst []uint16, color uint16) {
	if color == 0 {
		clear(dst)
		return
	}
	for i := range dst {
		dst[i] = color
	}
}

func (r *NoxRender) DrawPixel(pos image.Point, cl color.Color) {
	data := r.Data()
	if data.Clip() {
		// GAME.EXE 0049F010 uses inclusive primitive bounds on all four sides.
		clip := data.PrimitiveClipBounds()
		if pos.X < clip.Min.X || pos.X > clip.Max.X || pos.Y < clip.Min.Y || pos.Y > clip.Max.Y {
			return
		}
	}
	cl16 := noxcolor.ToRGBA5551Color(cl)
	r.PixBuffer().SetRGBA5551(pos.X, pos.Y, cl16)
}

func (r *NoxRender) DrawLineHorizontal(x1, y, x2 int, cl color.Color) {
	xmin, xmax := x1, x2
	if xmin > xmax {
		xmin, xmax = xmax, xmin
	}
	d := r.Data()
	if d.Clip() {
		rect := d.PrimitiveClipBounds()
		if xmin > rect.Max.X {
			return
		}
		if xmax < rect.Min.X {
			return
		}
		if y < rect.Min.Y || y > rect.Max.Y {
			return
		}
		if xmin < rect.Min.X {
			xmin = rect.Min.X
		}
		if xmax > rect.Max.X {
			xmax = rect.Max.X
		}
	}
	pix := r.PixBuffer()
	cl16 := noxcolor.ToRGBA5551Color(cl)
	if r.Data().IsAlphaEnabled() {
		bc := SplitColor(cl16)
		alpha := uint16(r.Data().Alpha())
		for x := xmin; x <= xmax; x++ {
			ind := pix.PixOffset(x, y)
			c := SplitColor16(pix.Pix[ind])
			pix.Pix[ind] = bc.OverAlpha(alpha, c).Make16()
		}
		return
	}
	row := pix.Row(y)
	if len(row) == 0 {
		return
	}
	first := max(xmin, pix.Rect.Min.X) - pix.Rect.Min.X
	last := min(xmax, pix.Rect.Max.X-1) - pix.Rect.Min.X
	if first <= last {
		fillPackedPixels(row[first:last+1], uint16(cl16))
	}
}

func (r *NoxRender) drawLineVertical(x, y1, y2 int, cl color.Color) {
	ymin, ymax := y1, y2
	if ymin > ymax {
		ymin, ymax = ymax, ymin
	}
	d := r.Data()
	if d.Clip() {
		rect := d.PrimitiveClipBounds()
		if ymin > rect.Max.Y {
			return
		}
		if ymax < rect.Min.Y {
			return
		}
		if x < rect.Min.X || x > rect.Max.X {
			return
		}
		if ymin < rect.Min.Y {
			ymin = rect.Min.Y
		}
		if ymax > rect.Max.Y {
			ymax = rect.Max.Y
		}
	}
	pix := r.PixBuffer()
	cl16 := noxcolor.ToRGBA5551Color(cl)
	for y := ymin; y <= ymax; y++ {
		pix.SetRGBA5551(x, y, cl16)
	}
}

func (r *NoxRender) DrawPointRad(p image.Point, rad int, cl color.Color) {
	r.DrawLineHorizontal(p.X, p.Y+rad, p.X, cl)
	r.DrawLineHorizontal(p.X-rad, p.Y, p.X+rad, cl)
	r.DrawLineHorizontal(p.X-rad, p.Y, p.X+rad, cl)
	r.DrawLineHorizontal(p.X, p.Y-rad, p.X, cl)
	if rad <= 0 {
		return
	}
	x2 := p.X
	x1 := p.X
	xr2 := p.X + rad
	xr1 := p.X - rad
	v := 1 - rad
	dv1 := 5 - 2*rad
	dv2 := 3
	cr := rad
	for i := 0; i < cr; i++ {
		if v >= 0 {
			v += dv1
			dv1 += 4
			cr--
			xr2--
			xr1++
		} else {
			v += dv2
			dv1 += 2
		}
		x2++
		x1--
		dv2 += 2
		r.DrawLineHorizontal(x1, p.Y+(xr2-p.X), x2, cl)
		r.DrawLineHorizontal(xr1, p.Y+(x2-p.X), xr2, cl)
		r.DrawLineHorizontal(xr1, p.Y+(x1-p.X), xr2, cl)
		r.DrawLineHorizontal(x1, p.Y+(xr1-p.X), x2, cl)
	}
}

func (r *NoxRender) DrawBorder(x, y, w, h int, cl color.Color) {
	if w == 0 || h == 0 {
		return
	}
	d := r.Data()
	if d.Clip() {
		rc := image.Rect(x, y, x+w, y+h).Intersect(d.ImageClipBounds())
		if rc.Empty() {
			return
		}
	}
	x2 := x + w - 1
	y2 := y + h - 1
	r.DrawLineHorizontal(x, y, x2, cl)
	r.drawLineVertical(x2, y+1, y2, cl)
	r.DrawLineHorizontal(x, y2, x+w-2, cl)
	r.drawLineVertical(x, y+1, y+h-2, cl)
}

func (r *NoxRender) ClearPoints() {
	r.points = r.points[:0]
}

func (r *NoxRender) AddPoint(pos image.Point) {
	r.points = append(r.points, pos)
}

func (r *NoxRender) AddPointRel(pos image.Point) {
	if len(r.points) == 0 {
		return
	}
	r.AddPoint(pos.Add(r.points[len(r.points)-1]))
}

func (r *NoxRender) LastPoint(keep bool) (image.Point, bool) {
	if len(r.points) == 0 {
		return image.Point{}, false
	}
	n := len(r.points)
	pos := r.points[n-1]
	if !keep {
		r.points = r.points[:n-1]
	}
	return pos, true
}

func (r *NoxRender) DrawLineFromPoints(cl color.Color, arr ...image.Point) bool {
	for _, p := range arr {
		r.AddPoint(p)
	}
	p2, ok := r.LastPoint(false)
	if !ok {
		return false
	}
	p1, ok := r.LastPoint(false)
	if !ok {
		return false
	}
	r.DrawLine(p1, p2, cl)
	return true
}

func (r *NoxRender) DrawVector(base, vec image.Point, cl color.Color) {
	r.DrawLine(base, base.Add(vec), cl)
}

func (r *NoxRender) DrawLine(p1, p2 image.Point, cl color.Color) {
	d := r.Data()
	if d.IsAlphaEnabled() {
		r.DrawLineAlpha(p1, p2, cl)
		return
	}

	if d.Clip() && !r.clipToRect2(&p1, &p2) {
		return
	}
	if p1.X == p2.X {
		r.drawLineVertical(p1.X, p1.Y, p2.Y, cl)
		return
	} else if p1.Y == p2.Y {
		r.DrawLineHorizontal(p1.X, p1.Y, p2.X, cl)
		return
	}
	pix := r.PixBuffer()
	cl16 := noxcolor.ToRGBA5551Color(cl)

	y := p1.Y
	w := p2.X - p1.X
	dx := +2
	if p2.X < p1.X {
		dx = -2
		w = p1.X - p2.X
	}
	h := p2.Y - p1.Y
	dy := +1
	if p2.Y < p1.Y {
		dy = -1
		h = p1.Y - p2.Y
	}

	x := 2 * p1.X
	if w < h {
		dv := 2*w - h
		for i := 0; i <= h; i++ {
			pix.SetRGBA5551(x/2, y, cl16)
			y += dy
			if dv >= 0 {
				dv += 2 * (w - h)
				x += dx
			} else {
				dv += 2 * w
			}
		}
	} else {
		dv := 2*h - w
		for i := 0; i <= w; i++ {
			pix.SetRGBA5551(x/2, y, cl16)
			x += dx
			if dv >= 0 {
				dv += 2 * (h - w)
				y += dy
			} else {
				dv += 2 * h
			}
		}
	}
}

func (r *NoxRender) DrawLineAlpha(p1, p2 image.Point, cl color.Color) {
	d := r.Data()
	if d.Clip() && !r.clipToRect2(&p1, &p2) {
		return
	}
	pix := r.PixBuffer()
	alpha := uint16(d.Alpha())
	bc := SplitColor(noxcolor.ToRGBA5551Color(cl))

	width := p2.X - p1.X
	dx := 1
	if p2.X < p1.X {
		dx = -1
		width = -width
	}
	height := p2.Y - p1.Y
	dy := 1
	if p2.Y < p1.Y {
		dy = -1
		height = -height
	}
	// GAME.EXE 0049EC84 and 0049ED6D draw through the terminal point.
	// Keep that extra sample within the framebuffer when clipping is off.
	pixelCount := max(width, height)
	if p2.In(pix.Rect) {
		pixelCount++
	}
	p := p1
	if width < height {
		v := 2*width - height
		for range pixelCount {
			ind := pix.PixOffset(p.X, p.Y)
			c := SplitColor16(pix.Pix[ind])
			pix.Pix[ind] = c.OverAlpha(alpha, bc).Make16()
			p.Y += dy
			if v >= 0 {
				p.X += dx
				v += 2 * (width - height)
			} else {
				v += 2 * width
			}
		}
	} else {
		v := 2*height - width
		for range pixelCount {
			ind := pix.PixOffset(p.X, p.Y)
			c := SplitColor16(pix.Pix[ind])
			pix.Pix[ind] = c.OverAlpha(alpha, bc).Make16()
			p.X += dx
			if v >= 0 {
				v += 2 * (height - width)
				p.Y += dy
			} else {
				v += 2 * height
			}
		}
	}
}

func clipFlags(p image.Point, r image.Rectangle) int {
	flags := 0
	if p.X >= r.Min.X {
		if p.X > r.Max.X {
			flags |= 0x2
		}
	} else {
		flags |= 0x1
	}
	if p.Y >= r.Min.Y {
		if p.Y > r.Max.Y {
			flags |= 0x4
		}
	} else {
		flags |= 0x8
	}
	return flags
}

func clipToRect(r image.Rectangle, p1 *image.Point, p2 image.Point, side bool) bool {
	ds := +1
	if side {
		ds = -1
	}
	if p1.Y < r.Min.Y {
		if p1.Y == p2.Y {
			return false
		}
		dx := (r.Min.Y - p1.Y) * (ds * (p2.X - p1.X)) / (ds * (p2.Y - p1.Y))
		p1.Y = r.Min.Y
		p1.X += dx
	} else if p1.Y > r.Max.Y {
		if p1.Y == p2.Y {
			return false
		}
		dx := (r.Max.Y - p1.Y) * (ds * (p2.X - p1.X)) / (ds * (p2.Y - p1.Y))
		p1.Y = r.Max.Y
		p1.X += dx
	}
	if p1.X > r.Max.X {
		if p1.X == p2.X {
			return false
		}
		dy := (r.Max.X - p1.X) * (ds * (p2.Y - p1.Y)) / (ds * (p2.X - p1.X))
		p1.X = r.Max.X
		p1.Y += dy
	} else if p1.X < r.Min.X {
		if p1.X == p2.X {
			return false
		}
		dy := (r.Min.X - p1.X) * (ds * (p2.Y - p1.Y)) / (ds * (p2.X - p1.X))
		p1.X = r.Min.X
		p1.Y += dy
	}
	return true
}

func (r *NoxRender) clipToRect2(p1, p2 *image.Point) bool {
	d := r.Data()
	rect := d.PrimitiveClipBounds()
	flag1 := clipFlags(*p1, rect)
	flag2 := clipFlags(*p2, rect)
	if flag1|flag2 == 0 {
		return true
	}
	if flag1&flag2 != 0 {
		return false
	}
	if flag1 != 0 {
		if !clipToRect(rect, p1, *p2, false) {
			return false
		}
	}
	if flag2 != 0 {
		if !clipToRect(rect, p2, *p1, true) {
			return false
		}
	}
	return p1.X >= rect.Min.X && p1.X <= rect.Max.X && p1.Y >= rect.Min.Y && p1.Y <= rect.Max.Y &&
		p2.X >= rect.Min.X && p2.X <= rect.Max.X && p2.Y >= rect.Min.Y && p2.Y <= rect.Max.Y
}

func (r *NoxRender) DrawRectFilledOpaque(x, y, w, h int, cl color.Color) {
	if w <= 0 || h <= 0 {
		return
	}
	d := r.Data()
	rx, ry := x, y
	rw, rh := w, h
	if d.Clip() {
		rc := image.Rect(x, y, x+w, y+h)
		out := rc.Intersect(d.ImageClipBounds())
		if out.Empty() {
			return
		}
		ry = out.Min.Y
		rx = out.Min.X
		rw = out.Dx()
		rh = out.Dy()
	}
	sz := r.PixBuffer().Rect
	if rx == 0 && ry == 0 && rw == sz.Dx() && rh == sz.Dy() {
		r.ClearScreen(cl)
	} else {
		r.drawRectFilledOpaque(rx, ry, rw, rh, cl)
	}
}

func (r *NoxRender) drawRectFilledOpaque(x, y, w, h int, cl color.Color) {
	pix := r.PixBuffer()
	rect := image.Rectangle{Min: image.Pt(x, y), Max: image.Pt(x+w, y+h)}.Intersect(pix.Rect)
	if rect.Empty() {
		return
	}
	c := uint16(noxcolor.ToRGBA5551Color(cl))
	if r.Data().IsAlphaEnabled() {
		r.blendHalfRectangle_49D540(rect, c)
		return
	}
	first, end := rect.Min.X-pix.Rect.Min.X, rect.Max.X-pix.Rect.Min.X
	for yy := rect.Min.Y; yy < rect.Max.Y; yy++ {
		fillPackedPixels(pix.Row(yy)[first:end], c)
	}
}

func (r *NoxRender) blendHalfRectangle_49D540(rect image.Rectangle, source uint16) {
	const redMask, greenMask, blueMask = 0x7c00, 0x03e0, 0x001f
	sourceRed, sourceGreen := source&redMask, source&greenMask
	sourceBlue := (source & blueMask) << 3
	pix := r.PixBuffer()
	first, end := rect.Min.X-pix.Rect.Min.X, rect.Max.X-pix.Rect.Min.X
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		row := pix.Row(y)[first:end]
		for x, destination := range row {
			red := ((sourceRed + (destination & redMask)) >> 1) & redMask
			green := ((sourceGreen + (destination & greenMask)) >> 1) & greenMask
			destinationBlue := (destination & blueMask) << 3
			// The RGB555 MMX path shifts a wrapping WORD difference and
			// ORs the result without masking the blue lane again.
			blue := (destinationBlue + ((sourceBlue - destinationBlue) >> 1)) >> 3
			row[x] = red | green | blue
		}
	}
}

func (r *NoxRender) DrawRectFilledAlpha(x, y, w, h int) {
	if w <= 0 || h <= 0 {
		return
	}
	d := r.Data()
	if !d.Clip() {
		r.drawRectFilledAlpha(x, y, w, h)
		return
	}
	rc := image.Rect(x, y, x+w, y+h)
	if rc := rc.Intersect(d.ImageClipBounds()); !rc.Empty() {
		r.drawRectFilledAlpha(rc.Min.X, rc.Min.Y, rc.Dx(), rc.Dy())
	}
}

func (r *NoxRender) drawRectFilledAlpha(x, y, w, h int) {
	if w <= 0 || h <= 0 {
		return
	}
	pix := r.PixBuffer()
	const mask = 0xFBDE
	for i := 0; i < h; i++ {
		for j := 0; j < w; j++ {
			ind := pix.PixOffset(x+j, y+i)
			pix.Pix[ind] = (mask & pix.Pix[ind]) / 2
		}
	}
}

func (r *NoxRender) DrawPoint(pos image.Point, rad int, cl color.Color) {
	switch rad {
	case 0, 1:
		r.DrawPixel(pos, cl)
	case 2:
		r.DrawRectFilledOpaque(pos.X, pos.Y, 2, 2, cl)
	case 3:
		r.DrawPixel(pos.Add(image.Point{Y: -1}), cl)
		r.DrawRectFilledOpaque(pos.X-1, pos.Y, 3, 1, cl)
		r.DrawPixel(pos.Add(image.Point{Y: +1}), cl)
	case 4:
		r.DrawRectFilledOpaque(pos.X, pos.Y-1, 2, 1, cl)
		r.DrawRectFilledOpaque(pos.X-1, pos.Y, 4, 2, cl)
		r.DrawRectFilledOpaque(pos.X, pos.Y+2, 2, 1, cl)
	case 5:
		r.DrawRectFilledOpaque(pos.X-1, pos.Y-2, 3, 1, cl)
		r.DrawRectFilledOpaque(pos.X-2, pos.Y-1, 5, 3, cl)
		r.DrawRectFilledOpaque(pos.X-1, pos.Y+2, 3, 1, cl)
	case 6:
		r.DrawRectFilledOpaque(pos.X, pos.Y-2, 2, 1, cl)
		r.DrawRectFilledOpaque(pos.X-1, pos.Y-1, 4, 1, cl)
		r.DrawRectFilledOpaque(pos.X-2, pos.Y, 6, 2, cl)
		r.DrawRectFilledOpaque(pos.X-1, pos.Y+2, 4, 1, cl)
		r.DrawRectFilledOpaque(pos.X, pos.Y+3, 2, 1, cl)
	default:
		r.DrawPointRad(pos, rad/2, cl)
	}
}

func (r *NoxRender) drawCircleWith(cx, cy, rad int, pixel func(x, y int)) {
	pixel(cx+rad, cy)
	pixel(cx-rad, cy)
	pixel(cx, cy+rad)
	pixel(cx, cy-rad)
	if rad <= 0 {
		return
	}
	x := 0
	y := rad
	p := 1 - rad
	for x < y {
		x++
		if p < 0 {
			p += 2*x + 1
		} else {
			y--
			p += 2*(x-y) + 1
		}
		pixel(cx+x, cy+y)
		pixel(cx-x, cy+y)
		pixel(cx+x, cy-y)
		pixel(cx-x, cy-y)
		pixel(cx+y, cy+x)
		pixel(cx-y, cy+x)
		pixel(cx+y, cy-x)
		pixel(cx-y, cy-x)
	}
}

func (r *NoxRender) circleClipped(x, y, rad int) bool {
	rect := r.Data().ImageClipBounds()
	return x-rad < rect.Min.X || x+rad >= rect.Max.X || y-rad < rect.Min.Y || y+rad >= rect.Max.Y
}

func (r *NoxRender) DrawCircleOpaque(cx, cy, rad int, cl color.Color) {
	d := r.Data()
	pix := r.PixBuffer()
	cl16 := noxcolor.ToRGBA5551Color(cl)
	if d.Clip() && r.circleClipped(cx, cy, rad) {
		clip := d.ImageClipBounds()
		r.drawCircleWith(cx, cy, rad, func(x, y int) {
			if !image.Pt(x, y).In(clip) {
				return
			}
			pix.SetRGBA5551(x, y, cl16)
		})
	} else {
		r.drawCircleWith(cx, cy, rad, func(x, y int) {
			pix.SetRGBA5551(x, y, cl16)
		})
	}
}

func (r *NoxRender) DrawCircleAlpha(cx, cy, rad int, cl color.Color) {
	d := r.Data()
	bc := SplitColor(noxcolor.ToRGBA5551Color(cl))
	pix := r.PixBuffer()
	clip := pix.Rect
	if d.Clip() && r.circleClipped(cx, cy, rad) {
		clip = d.ImageClipBounds()
	}
	r.drawCircleWith(cx, cy, rad, func(x, y int) {
		if !image.Pt(x, y).In(clip) {
			return
		}
		ind := pix.PixOffset(x, y)
		c := SplitColor16(pix.Pix[ind])
		pix.Pix[ind] = c.Over2(bc).Make16()
	})
}

func (r *NoxRender) DrawCircle(x, y, rad int, cl color.Color) {
	if r.p.IsAlphaEnabled() {
		r.DrawCircleAlpha(x, y, rad, cl)
	} else {
		r.DrawCircleOpaque(x, y, rad, cl)
	}
}
