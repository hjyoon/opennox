package noxrender

import noxcolor "github.com/opennox/libs/color"

var colorTable struct {
	R, G, B [256]noxcolor.RGBA5551
}

func init() {
	for i := 0; i <= 0xff; i++ {
		colorTable.R[i] = noxcolor.RGB5551Color(byte(i), 0, 0)
		colorTable.G[i] = noxcolor.RGB5551Color(0, byte(i), 0)
		colorTable.B[i] = noxcolor.RGB5551Color(0, 0, byte(i))
	}
}

// SplitColor splits RGB555 color into separate 8 bit RGB components.
// Color components are returned as uint16 for convenience.
func SplitColor(v noxcolor.RGBA5551) (c Color16) {
	return SplitColor16(uint16(v))
}

func SplitColor16(v uint16) (c Color16) {
	// Keep the five-bit raster components left-aligned. ColorNRGBA's
	// display conversion saturates 31 to 255 and changes blend arithmetic.
	c.R = (v >> 7) & 0xf8
	c.G = (v >> 2) & 0xf8
	c.B = (v << 3) & 0xf8
	return
}

// ShadeRGB555 applies RGB light coefficients with 16 fractional bits.
func ShadeRGB555(pixel uint16, red, green, blue uint32) uint16 {
	r := (red * uint32(pixel>>10&31) >> 6) & 0x7c00
	g := (green * uint32(pixel>>5&31) >> 11) & 0x03e0
	b := (blue * uint32(pixel&31) >> 16) & 31
	return uint16(r | g | b)
}

// blendHalfRGB555MMX matches the unmodulated half blend in GAME.EXE
// 0049D540 and 004C8570. Both OR the blue lane into the output without
// masking it after the logical shift of a wrapping WORD difference.
func blendHalfRGB555MMX(destination, source uint16) uint16 {
	const redMask, greenMask, blueMask = 0x7c00, 0x03e0, 0x001f
	red := (((source & redMask) + (destination & redMask)) >> 1) & redMask
	green := (((source & greenMask) + (destination & greenMask)) >> 1) & greenMask
	sourceBlue := (source & blueMask) << 3
	destinationBlue := (destination & blueMask) << 3
	blue := (destinationBlue + ((sourceBlue - destinationBlue) >> 1)) >> 3
	return red | green | blue
}

func SplitColor4444(v uint16) (c Color16, a uint16) {
	cl := noxcolor.RGBA4444(v).ColorNRGBA()
	c.R = uint16(cl.R)
	c.G = uint16(cl.G)
	c.B = uint16(cl.B)
	a = uint16(cl.A)
	return
}

type Color16 struct {
	R, G, B uint16
}

func (c Color16) Make() noxcolor.RGBA5551 {
	return colorTable.R[byte(c.R)] | colorTable.G[byte(c.G)] | colorTable.B[byte(c.B)]
}

func (c Color16) Make16() uint16 {
	return uint16(colorTable.R[byte(c.R)] | colorTable.G[byte(c.G)] | colorTable.B[byte(c.B)])
}

func (c Color16) Saturate() Color16 {
	if c.R > 0xff {
		c.R = 0xff
	}
	if c.G > 0xff {
		c.G = 0xff
	}
	if c.B > 0xff {
		c.B = 0xff
	}
	return c
}

func (c Color16) Mult(c2 Color16) Color16 {
	c.R = uint16((uint32(c.R)*uint32(c2.R))>>8) & 0xff
	c.G = uint16((uint32(c.G)*uint32(c2.G))>>8) & 0xff
	c.B = uint16((uint32(c.B)*uint32(c2.B))>>8) & 0xff
	return c
}

func (c Color16) MultI(c2 uint16) Color16 {
	c.R = uint16((uint32(c.R)*uint32(c2))>>8) & 0xff
	c.G = uint16((uint32(c.G)*uint32(c2))>>8) & 0xff
	c.B = uint16((uint32(c.B)*uint32(c2))>>8) & 0xff
	return c
}

func (c Color16) Over(c2 Color16) Color16 {
	c.R += (c2.R - c.R) / 2
	c.G += (c2.G - c.G) / 2
	c.B += (c2.B - c.B) / 2
	return c
}

func (c Color16) Over2(c2 Color16) Color16 {
	c.R += (c2.R - c.R) / 4
	c.G += (c2.G - c.G) / 4
	c.B += (c2.B - c.B) / 4
	return c
}

func (c Color16) OverAlpha(a uint16, c2 Color16) Color16 {
	c.R += ((a * (c2.R - c.R)) >> 8) & 0xff
	c.G += ((a * (c2.G - c.G)) >> 8) & 0xff
	c.B += ((a * (c2.B - c.B)) >> 8) & 0xff
	return c
}
