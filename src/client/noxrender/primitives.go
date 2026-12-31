package noxrender

import (
	"image"
	"image/color"
	"math"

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

func fillPackedPixelPairs(dst []uint16, word uint32) {
	low, high := uint16(word), uint16(word>>16)
	if low == high {
		fillPackedPixels(dst, low)
		return
	}
	end := len(dst) &^ 1
	for i := 0; i < end; i += 2 {
		dst[i], dst[i+1] = low, high
	}
	if end < len(dst) {
		dst[end] = low
	}
}

func (r *NoxRender) primitivePixelInBounds(pos image.Point) bool {
	data := r.Data()
	if !data.Clip() {
		return true
	}
	// GAME.EXE 0049F010 uses inclusive primitive bounds on all four sides.
	clip := data.PrimitiveClipBounds()
	return pos.X >= clip.Min.X && pos.X <= clip.Max.X && pos.Y >= clip.Min.Y && pos.Y <= clip.Max.Y
}

func (r *NoxRender) DrawPixel(pos image.Point, cl color.Color) {
	if r.primitivePixelInBounds(pos) {
		pixel := noxcolor.ToRGBA5551Color(cl)
		r.PixBuffer().SetRGBA5551(pos.X, pos.Y, pixel)
	}
}

// DrawPixelPacked uses the low word of the original primitive color at 0049EFA0.
func (r *NoxRender) DrawPixelPacked(pos image.Point, word uint32) {
	if r.primitivePixelInBounds(pos) {
		r.PixBuffer().SetRGBA5551(pos.X, pos.Y, noxcolor.RGBA5551(word))
	}
}

func (r *NoxRender) DrawLineHorizontal(x1, y, x2 int, cl color.Color) {
	pixel := uint32(noxcolor.ToRGBA5551Color(cl))
	r.drawLineHorizontalPacked(x1, y, x2, pixel|(pixel<<16), r.Data().IsAlphaEnabled())
}

// DrawLineHorizontalPacked_49F180 draws an opaque RGB555 span. The original
// dispatch at 00973C54 uses this raster regardless of the current alpha flag.
func (r *NoxRender) DrawLineHorizontalPacked_49F180(x1, y, x2 int, word uint32) {
	r.drawLineHorizontalPacked(x1, y, x2, word, false)
}

func (r *NoxRender) clipHorizontalPrimitiveSpan(x1, y, x2 int) (xmin, xmax int, visible bool) {
	xmin, xmax = x1, x2
	if xmin > xmax {
		xmin, xmax = xmax, xmin
	}
	d := r.Data()
	if d.Clip() {
		rect := d.PrimitiveClipBounds()
		if xmin > rect.Max.X || xmax < rect.Min.X || y < rect.Min.Y || y > rect.Max.Y {
			return 0, 0, false
		}
		xmin, xmax = max(xmin, rect.Min.X), min(xmax, rect.Max.X)
	}
	return xmin, xmax, true
}

func (r *NoxRender) drawLineHorizontalPacked(x1, y, x2 int, word uint32, blend bool) {
	xmin, xmax, visible := r.clipHorizontalPrimitiveSpan(x1, y, x2)
	if !visible {
		return
	}
	pix := r.PixBuffer()
	if blend {
		bc := SplitColor(noxcolor.RGBA5551(word))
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
		// GAME.EXE 0049F1E5 writes one low word before the aligned DWORDs.
		if pix.PixOffset(pix.Rect.Min.X+first, y)&1 != 0 {
			row[first] = uint16(word)
			first++
		}
		fillPackedPixelPairs(row[first:last+1], word)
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

// blendHalfHorizontalLine_49F210 starts each clipped span with the low word.
func (r *NoxRender) blendHalfHorizontalLine_49F210(x1, y, x2 int, word uint32) {
	xmin, xmax, visible := r.clipHorizontalPrimitiveSpan(x1, y, x2)
	if !visible {
		return
	}
	pix := r.PixBuffer()
	row := pix.Row(y)
	first, last := max(xmin, pix.Rect.Min.X), min(xmax, pix.Rect.Max.X-1)
	if len(row) == 0 || first > last {
		return
	}
	if (first-xmin)&1 != 0 {
		word = (word >> 16) | (word << 16)
	}
	blendHalfRGB555Span(row[first-pix.Rect.Min.X:last+1-pix.Rect.Min.X], word)
}

func (r *NoxRender) DrawPointRad(p image.Point, rad int, cl color.Color) {
	pixel := uint32(noxcolor.ToRGBA5551Color(cl))
	r.DrawPointRadPacked(p, rad, pixel|(pixel<<16))
}

// DrawPointRadPacked follows GAME.EXE 004B0BC0 in RGB555 mode. Its alpha
// path uses a fixed half blend and applies overlapping spans in order.
func (r *NoxRender) DrawPointRadPacked(center image.Point, radius int, word uint32) {
	drawSpan := func(x1, y, x2 int) {
		r.drawLineHorizontalPacked(x1, y, x2, word, false)
	}
	if r.Data().IsAlphaEnabled() {
		drawSpan = func(x1, y, x2 int) {
			r.blendHalfHorizontalLine_49F210(x1, y, x2, word)
		}
	}
	x, y := center.X, center.Y
	drawSpan(x, y+radius, x)
	drawSpan(x-radius, y, x+radius)
	drawSpan(x-radius, y, x+radius)
	drawSpan(x, y-radius, x)

	decision := 1 - radius
	inwardStep, straightStep := 5-2*radius, 3
	for inner, outer := 0, radius; inner < outer; {
		if decision >= 0 {
			decision += inwardStep
			inwardStep += 4
			outer--
		} else {
			decision += straightStep
			inwardStep += 2
		}
		inner++
		straightStep += 2
		drawSpan(x-inner, y+outer, x+inner)
		drawSpan(x-outer, y+inner, x+outer)
		drawSpan(x-outer, y-inner, x+outer)
		drawSpan(x-inner, y-outer, x+inner)
	}
}

func (r *NoxRender) DrawBorder(x, y, w, h int, cl color.Color) {
	pixel := uint32(noxcolor.ToRGBA5551Color(cl))
	r.drawBorderPacked(x, y, w, h, pixel|(pixel<<16), r.Data().IsAlphaEnabled())
}

// DrawBorderPacked follows the RGB555 line dispatch at GAME.EXE 0049CC70.
func (r *NoxRender) DrawBorderPacked(x, y, w, h int, word uint32) {
	r.drawBorderPacked(x, y, w, h, word, false)
}

func (r *NoxRender) drawBorderPacked(x, y, w, h int, word uint32, blend bool) {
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
	low := noxcolor.RGBA5551(word)
	r.drawLineHorizontalPacked(x, y, x2, word, blend)
	r.drawLineVertical(x2, y+1, y2, low)
	r.drawLineHorizontalPacked(x, y2, x+w-2, word, blend)
	r.drawLineVertical(x, y+1, y+h-2, low)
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

// LastPoint reads and optionally removes the last raster point, as in GAME.EXE 0049F5B0.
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
	p1, p2, ok := r.takeLinePoints(arr)
	if ok {
		r.DrawLine(p1, p2, cl)
	}
	return ok
}

// DrawLineFromPointsPacked keeps both RGB555 words for the opaque horizontal
// branch of GAME.EXE 0049E930. Other slopes and alpha lines use one word.
func (r *NoxRender) DrawLineFromPointsPacked(word uint32, arr ...image.Point) bool {
	p1, p2, ok := r.takeLinePoints(arr)
	if ok {
		r.drawLinePacked(p1, p2, word)
	}
	return ok
}

func (r *NoxRender) takeLinePoints(arr []image.Point) (image.Point, image.Point, bool) {
	for _, p := range arr {
		r.AddPoint(p)
	}
	p2, ok := r.LastPoint(false)
	if !ok {
		return image.Point{}, image.Point{}, false
	}
	p1, ok := r.LastPoint(false)
	return p1, p2, ok
}

func (r *NoxRender) DrawVector(base, vec image.Point, cl color.Color) {
	r.DrawLine(base, base.Add(vec), cl)
}

func (r *NoxRender) DrawLine(p1, p2 image.Point, cl color.Color) {
	pixel := uint32(noxcolor.ToRGBA5551Color(cl))
	r.drawLinePacked(p1, p2, pixel|(pixel<<16))
}

func (r *NoxRender) drawLinePacked(p1, p2 image.Point, word uint32) {
	d := r.Data()
	cl := noxcolor.RGBA5551(word)
	if d.IsAlphaEnabled() {
		r.DrawLineAlpha(p1, p2, cl)
		return
	}

	if d.Clip() && !r.clipLineToPrimitiveBounds_49F990(&p1, &p2) {
		return
	}
	if p1.X == p2.X {
		r.drawLineVertical(p1.X, p1.Y, p2.Y, cl)
		return
	} else if p1.Y == p2.Y {
		r.drawLineHorizontalPacked(p1.X, p1.Y, p2.X, word, false)
		return
	}
	pix := r.PixBuffer()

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
			pix.SetRGBA5551(x/2, y, cl)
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
			pix.SetRGBA5551(x/2, y, cl)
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

// DrawLineAlpha rasterizes the supplied segment with the alpha blend from GAME.EXE 0049EAB0.
func (r *NoxRender) DrawLineAlpha(p1, p2 image.Point, cl color.Color) {
	d := r.Data()
	if d.Clip() && !r.clipLineToPrimitiveBounds_49F990(&p1, &p2) {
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

// GAME.EXE uses the low 32 bits of IMUL before signed IDIV. The only
// overflowing quotient is MinInt32 / -1. Reject that line without a write.
func clipLineOffset49F990(distance int, delta, divisor int32) (int, bool) {
	product := int32(distance) * delta
	if divisor == 0 || (product == math.MinInt32 && divisor == -1) {
		return 0, false
	}
	return int(product / divisor), true
}

// Both endpoints use the end-minus-start slope. Clip Y first, then use
// the updated coordinates for the horizontal boundary.
func clipToRect(r image.Rectangle, p *image.Point, other image.Point, direction int32) bool {
	if p.Y < r.Min.Y || p.Y > r.Max.Y {
		y := r.Min.Y
		if p.Y > r.Max.Y {
			y = r.Max.Y
		}
		dx, ok := clipLineOffset49F990(y-p.Y, direction*int32(other.X-p.X), direction*int32(other.Y-p.Y))
		if !ok {
			return false
		}
		p.X, p.Y = int(int32(p.X+dx)), y
	}
	if p.X < r.Min.X || p.X > r.Max.X {
		x := r.Min.X
		if p.X > r.Max.X {
			x = r.Max.X
		}
		dy, ok := clipLineOffset49F990(x-p.X, direction*int32(other.Y-p.Y), direction*int32(other.X-p.X))
		if !ok {
			return false
		}
		p.X, p.Y = x, int(int32(p.Y+dy))
	}
	return true
}

func (r *NoxRender) clipLineToPrimitiveBounds_49F990(p1, p2 *image.Point) bool {
	rect := r.Data().PrimitiveClipBounds()
	a, b := *p1, *p2
	flag1, flag2 := clipFlags(a, rect), clipFlags(b, rect)
	if flag1|flag2 == 0 {
		return true
	}
	if flag1&flag2 != 0 {
		return false
	}
	if flag1 != 0 && !clipToRect(rect, &a, b, 1) {
		return false
	}
	if flag2 != 0 && !clipToRect(rect, &b, a, -1) {
		return false
	}
	// 0049FBB7 writes both endpoints together, before the final bounds check.
	*p1, *p2 = a, b
	return clipFlags(a, rect)|clipFlags(b, rect) == 0
}

func (r *NoxRender) DrawRectFilledOpaque(x, y, w, h int, cl color.Color) {
	pixel := uint32(noxcolor.ToRGBA5551Color(cl))
	r.DrawRectFilledOpaquePacked(x, y, w, h, pixel|(pixel<<16))
}

// DrawRectFilledOpaquePacked preserves both RGB555 words of the original
// primitive color, including the low word used at the end of an odd span.
// GAME.EXE 0049CE30, 0049D270 and 00440900.
func (r *NoxRender) DrawRectFilledOpaquePacked(x, y, w, h int, word uint32) {
	if w <= 0 || h <= 0 {
		return
	}
	d := r.Data()
	rect := image.Rectangle{Min: image.Pt(x, y), Max: image.Pt(x+w, y+h)}
	if d.Clip() {
		rect = rect.Intersect(d.ImageClipBounds())
	}
	pix := r.PixBuffer()
	fullScreen := rect.Min == (image.Point{}) && rect.Size() == pix.Rect.Size()
	rect = rect.Intersect(pix.Rect)
	if rect.Empty() {
		return
	}
	if !fullScreen && d.IsAlphaEnabled() {
		r.blendPackedRectangleHalfOpacity_49D540(rect, word)
		return
	}
	// Adjacent tight rows may be filled together when the word phase repeats.
	if rect == pix.Rect && pix.Stride == rect.Dx() && (rect.Dx()&1 == 0 || uint16(word) == uint16(word>>16)) {
		fillPackedPixelPairs(pix.Pix[:rect.Dx()*rect.Dy()], word)
		return
	}
	first, end := rect.Min.X-pix.Rect.Min.X, rect.Max.X-pix.Rect.Min.X
	for yy := rect.Min.Y; yy < rect.Max.Y; yy++ {
		fillPackedPixelPairs(pix.Row(yy)[first:end], word)
	}
}

// GAME.EXE 0049D549 repeats both source words in the MMX register and
// starts each row with the low word at the clipped left edge.
func (r *NoxRender) blendPackedRectangleHalfOpacity_49D540(rect image.Rectangle, source uint32) {
	pix := r.PixBuffer()
	first, end := rect.Min.X-pix.Rect.Min.X, rect.Max.X-pix.Rect.Min.X
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		blendHalfRGB555Span(pix.Row(y)[first:end], source)
	}
}

func blendHalfRGB555Span(row []uint16, source uint32) {
	low, high := uint16(source), uint16(source>>16)
	if low == high {
		for x, destination := range row {
			row[x] = blendHalfRGB555MMX(destination, low)
		}
		return
	}
	pairs := len(row) &^ 1
	for x := 0; x < pairs; x += 2 {
		row[x] = blendHalfRGB555MMX(row[x], low)
		row[x+1] = blendHalfRGB555MMX(row[x+1], high)
	}
	if pairs < len(row) {
		row[pairs] = blendHalfRGB555MMX(row[pairs], low)
	}
}

func (r *NoxRender) DrawRectFilledAlpha(x, y, w, h int) {
	if w <= 0 || h <= 0 {
		return
	}
	rect := image.Rectangle{Min: image.Pt(x, y), Max: image.Pt(x+w, y+h)}
	if d := r.Data(); d.Clip() {
		rect = rect.Intersect(d.ImageClipBounds())
	}
	pix := r.PixBuffer()
	rect = rect.Intersect(pix.Rect)
	if rect.Empty() {
		return
	}

	// GAME.EXE 0049D770 always enters the four-word loop. With a
	// three-pixel tail, 0049D835 dims the second tail pixel twice.
	width := rect.Dx()
	tail := width % 4
	first := rect.Min.X - pix.Rect.Min.X
	tailStart := first + 4*max(1, width/4)
	// Keep the original writes inside the visible row, including narrow spans.
	end := min(tailStart+min(tail, 2), pix.Rect.Dx())
	doubleDim := tail == 3 && tailStart+1 < end
	const mask = 0xFBDE
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		row := pix.Row(y)
		span := row[first:end]
		for i, pixel := range span {
			span[i] = (pixel & mask) >> 1
		}
		if doubleDim {
			row[tailStart+1] = (row[tailStart+1] & mask) >> 1
		}
	}
}

func (r *NoxRender) DrawPoint(pos image.Point, rad int, cl color.Color) {
	pixel := uint32(noxcolor.ToRGBA5551Color(cl))
	r.DrawPointPacked(pos, rad, pixel|(pixel<<16))
}

// DrawPointPacked uses the full color for the spans in GAME.EXE 00499B70.
func (r *NoxRender) DrawPointPacked(pos image.Point, rad int, word uint32) {
	cl := noxcolor.RGBA5551(word)
	switch rad {
	case 0, 1:
		r.DrawPixel(pos, cl)
	case 2:
		r.DrawRectFilledOpaquePacked(pos.X, pos.Y, 2, 2, word)
	case 3:
		r.DrawPixel(pos.Add(image.Point{Y: -1}), cl)
		r.DrawRectFilledOpaquePacked(pos.X-1, pos.Y, 3, 1, word)
		r.DrawPixel(pos.Add(image.Point{Y: +1}), cl)
	case 4:
		r.DrawRectFilledOpaquePacked(pos.X, pos.Y-1, 2, 1, word)
		r.DrawRectFilledOpaquePacked(pos.X-1, pos.Y, 4, 2, word)
		r.DrawRectFilledOpaquePacked(pos.X, pos.Y+2, 2, 1, word)
	case 5:
		r.DrawRectFilledOpaquePacked(pos.X-1, pos.Y-2, 3, 1, word)
		r.DrawRectFilledOpaquePacked(pos.X-2, pos.Y-1, 5, 3, word)
		r.DrawRectFilledOpaquePacked(pos.X-1, pos.Y+2, 3, 1, word)
	case 6:
		r.DrawRectFilledOpaquePacked(pos.X, pos.Y-2, 2, 1, word)
		r.DrawRectFilledOpaquePacked(pos.X-1, pos.Y-1, 4, 1, word)
		r.DrawRectFilledOpaquePacked(pos.X-2, pos.Y, 6, 2, word)
		r.DrawRectFilledOpaquePacked(pos.X-1, pos.Y+2, 4, 1, word)
		r.DrawRectFilledOpaquePacked(pos.X, pos.Y+3, 2, 1, word)
	default:
		r.DrawPointRadPacked(pos, rad/2, word)
	}
}

func (r *NoxRender) drawCircleWith(cx, cy, rad, cardinalPasses int, pixel func(x, y int)) {
	for range cardinalPasses {
		pixel(cx+rad, cy)
		pixel(cx-rad, cy)
		pixel(cx, cy+rad)
		pixel(cx, cy-rad)
	}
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
		r.drawCircleWith(cx, cy, rad, 1, func(x, y int) {
			if !image.Pt(x, y).In(clip) {
				return
			}
			pix.SetRGBA5551(x, y, cl16)
		})
	} else {
		r.drawCircleWith(cx, cy, rad, 1, func(x, y int) {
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
	// The original RGB555 alpha paths at 004B2480 and 004B3450
	// blend the four cardinal points twice.
	r.drawCircleWith(cx, cy, rad, 2, func(x, y int) {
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
