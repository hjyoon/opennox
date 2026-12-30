package noxrender

import (
	"encoding/binary"
	"image"
)

const (
	imageTypeMask               = 0x3F // Low six bits of the PE32 bag image type at offset 0x0A.
	imageTypeUnavailable_42FB5A = 7

	// Width, height, X offset and Y offset are four PE32 words, followed by one unused byte.
	imagePixelHeaderSize = 17

	imageRunHeaderSize    = 2 // Command at +0 and pixel count at +1.
	imageRunCommandMask   = 0xF
	imageRunMaterialShift = 4

	imageRunTransparent    = 1
	imageRunPackedColor    = 2
	imageRunMaterial       = 4
	imageRunColorAlpha     = 5
	imageRunWordExtension  = 6
	imageRunPackedColorAlt = 7
)

type drawWordRunFunc func(dst []uint16, src []byte, pixelCount int) (remainingDst []uint16, remainingSrc []byte)
type drawMaterialRunFunc func(dst []uint16, src []byte, materialIndex byte, pixelCount int) (remainingDst []uint16, remainingSrc []byte)

type spriteRunDrawers struct {
	drawPackedColor       drawWordRunFunc     // GAME.EXE callback at 00973F84 for commands 2 and 7.
	drawMaterialIntensity drawMaterialRunFunc // GAME.EXE callback at 00973F1C for command 4.
	drawColorAlpha        drawWordRunFunc     // GAME.EXE callback at 00973F8C for command 5.
	drawWordExtension     drawWordRunFunc     // GAME.EXE callback at 00973F54 for command 6.
}

type Image16 interface {
	Type() int
	Pixdata() []byte
}

type rawImage struct {
	imageType int
	data      []byte
}

func (img *rawImage) Type() int {
	return img.imageType
}

func (img *rawImage) Pixdata() []byte {
	return img.data
}

func NewRawImage16(imageType int, data []byte) Image16 {
	return &rawImage{imageType: imageType, data: data}
}

// DrawImage16 selects the RGB555 operations from GAME.EXE 004C7670,
// the dispatcher installed by 0047D217 on MMX-capable systems.
func (r *NoxRender) DrawImage16(img Image16, pos image.Point) {
	if img == nil {
		return
	}
	if p, ok := img.(*Image); ok && p == nil {
		return
	}
	switch img.Type() & imageTypeMask {
	case 2, 7:
		r.drawRawRGB16Sprite_4C7860(img, pos)
	case 3, 4, 5, 6:
		var ops spriteRunDrawers
		ops.drawColorAlpha = r.pixOpOver4444
		// Original 004C76E5 binds command 6 to 0047D640, a return instruction.
		ops.drawWordExtension = func(dst []uint16, src []byte, _ int) (_ []uint16, _ []byte) { return dst, src }
		if !r.p.IsAlphaEnabled() {
			if r.p.ColorMultiplicationEnabled() {
				ops.drawColorAlpha = r.pixOpOver4444Multiply
				ops.drawPackedColor = r.multiplySpriteRun_4C8760
				ops.drawMaterialIntensity = r.pixOpSrcMultiplyIndexed
			} else {
				ops.drawPackedColor = pixOpSrc
				ops.drawMaterialIntensity = r.pixOpSrcIndexed
				if r.p.ColorizationEnabled() {
					ops.drawPackedColor = r.colorizeSpriteRun_4C8D60
				}
			}
		} else {
			// GAME.EXE 004C76FA keeps command 5 on the alpha path even when
			// the global alpha is 255 and color multiplication is enabled.
			ops.drawColorAlpha = r.pixOpOver4444Alpha
			alpha := r.Data().Alpha()
			if r.p.ColorMultiplicationEnabled() {
				if alpha == 0xFF {
					if r.p.ColorMultiplierIsWhite() {
						ops.drawPackedColor = pixOpSrc
						ops.drawMaterialIntensity = r.pixOpSrcIndexed
					} else {
						ops.drawPackedColor = r.multiplySpriteRun_4C8760
						ops.drawMaterialIntensity = r.pixOpSrcMultiplyIndexed
					}
				} else if alpha == 0x80 {
					ops.drawPackedColor = r.blendMultipliedSpriteRunHalf_4C8C00
					ops.drawMaterialIntensity = r.pixOpOverMultiplyAlpha50Indexed
				} else {
					ops.drawPackedColor = r.blendMultipliedSpriteRun_4C8850
					ops.drawMaterialIntensity = r.pixOpOverMultiplyAlphaIndexed
				}
			} else {
				if alpha == 0xFF {
					ops.drawPackedColor = pixOpSrc
					ops.drawMaterialIntensity = r.pixOpSrcIndexed
				} else if alpha == 0x80 {
					ops.drawPackedColor = r.blendHalfSpriteRun_4C8570
					ops.drawMaterialIntensity = r.pixOpOverAlpha50Indexed
				} else {
					ops.drawPackedColor = r.blendSpriteRunAlpha_4C82C0
					ops.drawMaterialIntensity = r.pixOpOverAlphaIndexed
				}
			}
		}
		r.drawRGB16RLESprite_4C79F0(&ops, img, pos)
	case 8:
		var ops spriteRunDrawers
		ops.drawPackedColor = r.addRGB565Run_4C9B20
		r.drawRGB16RLESprite_4C79F0(&ops, img, pos)
	}
}

// prepareSpriteDrawBounds reads, crops and publishes the bounds shared by
// GAME.EXE 004C7860 and 004C79F0 before applying the renderer's clip rectangle.
func (r *NoxRender) prepareSpriteDrawBounds(encoded []byte, position image.Point) (origin, size image.Point, ok bool) {
	origin, size, ok = readSpritePixelBounds(encoded, position)
	if !ok || size.X <= 0 || size.Y <= 0 || r.spriteBottomCrop_973F50 >= uint32(size.Y) {
		return image.Point{}, image.Point{}, false
	}
	if croppedRows := r.spriteBottomCrop_973F50; croppedRows != 0 {
		size.Y -= int(croppedRows)
		r.croppedSpriteBottom_973F48 = int(int32(origin.Y) + int32(size.Y))
	}
	if r.OnImageDrawBounds != nil {
		r.OnImageDrawBounds(origin, size)
	}
	return origin, size, true
}

// readSpritePixelBounds reads the signed origin and dimensions shared by the
// PE32 raw, compressed, and gradient wall image paths.
func readSpritePixelBounds(encoded []byte, position image.Point) (origin, size image.Point, ok bool) {
	if len(encoded) < imagePixelHeaderSize {
		return image.Point{}, image.Point{}, false
	}
	size = image.Pt(
		int(int32(binary.LittleEndian.Uint32(encoded[0:]))),
		int(int32(binary.LittleEndian.Uint32(encoded[4:]))),
	)
	// PE32 header +0x08 and +0x0C are signed origin offsets.
	origin = image.Pt(
		int(int32(position.X)+int32(binary.LittleEndian.Uint32(encoded[8:]))),
		int(int32(position.Y)+int32(binary.LittleEndian.Uint32(encoded[12:]))),
	)
	return origin, size, true
}

// drawRawRGB16Sprite_4C7860 copies uncompressed 16-bit sprite rows.
// GAME.EXE PE32 file offset 0x0C7860.
func (r *NoxRender) drawRawRGB16Sprite_4C7860(img Image16, position image.Point) {
	encoded := img.Pixdata()
	origin, spriteSize, ok := r.prepareSpriteDrawBounds(encoded, position)
	if !ok {
		return
	}
	sourcePixels := encoded[imagePixelHeaderSize:]
	width := spriteSize.X

	visible := renderRectPE32(origin, spriteSize)
	if r.p.Clip() {
		visible = visible.Intersect(r.p.ImageClipBounds())
		if visible.Empty() {
			return
		}
	}
	clippedColumns := visible.Min.X - origin.X
	clippedRows := visible.Min.Y - origin.Y
	// GAME.EXE 004C7979 skips width bytes per clipped top row.
	firstSourceByte := width*clippedRows + 2*clippedColumns
	sourceRowBytes := 2 * width
	visibleWidth := visible.Dx()
	frame := r.PixBuffer()
	for row := 0; row < visible.Dy(); row++ {
		destination := frame.Pix[frame.PixOffset(visible.Min.X, visible.Min.Y+row):]
		source := sourcePixels[firstSourceByte+sourceRowBytes*row:]
		copyLittleEndianPixels16(destination[:visibleWidth], source[:2*visibleWidth])
	}
}

func (r *NoxRender) drawRGB16RLESprite_4C79F0(ops *spriteRunDrawers, img Image16, pos image.Point) {
	encoded := img.Pixdata()
	pos, size, ok := r.prepareSpriteDrawBounds(encoded, pos)
	if !ok {
		return
	}
	width, height := size.X, size.Y
	encoded = encoded[imagePixelHeaderSize:]
	if r.p.Clip() {
		bounds := renderRectPE32(pos, size)
		visibleBounds := bounds.Intersect(r.p.ImageClipBounds())
		if visibleBounds.Empty() {
			return
		}
		if bounds != visibleBounds {
			r.drawClippedRGB16SpriteRuns_4C7C80(ops, encoded, pos, width, visibleBounds)
			return
		}
	}
	r.interlacedRowParity_973F68 ^= pos.Y & 0x1
	pixbuf := r.PixBuffer()
	for rowOffset := 0; rowOffset < height; rowOffset++ {
		screenY := pos.Y + rowOffset
		destinationRow := pixbuf.Pix[pixbuf.PixOffset(pos.X, screenY):]
		if r.interlacingEnabled_973F94 {
			r.interlacedRowParity_973F68 ^= 1
			if r.interlacedRowParity_973F68 != 0 {
				if rowOffset != 0 {
					copy(destinationRow[:width], pixbuf.Pix[pixbuf.PixOffset(pos.X, screenY-1):])
				}
				var ok bool
				encoded, ok = skipImageRows_4C8040(encoded, width, 1)
				if !ok {
					return
				}
				continue
			}
		}
		var runPixels int
		for column := 0; column < width; column += runPixels {
			run, _, ok := readImageRun(encoded)
			if !ok || run.pixelCount > width-column || len(destinationRow) < run.pixelCount {
				return
			}
			command := run.command
			runPixels = run.pixelCount
			encoded = encoded[imageRunHeaderSize:]

			if command&imageRunCommandMask == imageRunTransparent {
				destinationRow = destinationRow[runPixels:]
				continue
			}
			switch command & imageRunCommandMask {
			case imageRunPackedColor, imageRunPackedColorAlt:
				if ops.drawPackedColor == nil {
					return
				}
				destinationRow, encoded = ops.drawPackedColor(destinationRow, encoded, runPixels)
			case imageRunMaterial:
				if ops.drawMaterialIntensity == nil {
					return
				}
				destinationRow, encoded = ops.drawMaterialIntensity(destinationRow, encoded, command>>imageRunMaterialShift, runPixels)
			case imageRunColorAlpha:
				if ops.drawColorAlpha == nil {
					return
				}
				destinationRow, encoded = ops.drawColorAlpha(destinationRow, encoded, runPixels)
			case imageRunWordExtension:
				if ops.drawWordExtension == nil {
					return
				}
				destinationRow, encoded = ops.drawWordExtension(destinationRow, encoded, runPixels)
			default:
				return
			}
		}
	}
}

func (r *NoxRender) drawClippedRGB16SpriteRuns_4C7C80(ops *spriteRunDrawers, encoded []byte, pos image.Point, width int, clip image.Rectangle) {
	left, right := clip.Min.X, clip.Max.X
	firstRow := clip.Min.Y
	skippedRows := firstRow - pos.Y
	height := clip.Dy()
	if r.spriteBottomCrop_973F50 != 0 {
		// 004C7CAD subtracts the crop again after intersecting the
		// already cropped bounds. 004C7CB7 uses the original top for the result.
		height -= int(r.spriteBottomCrop_973F50)
		if height <= 0 {
			return
		}
		r.croppedSpriteBottom_973F48 = int(int32(pos.Y) + int32(height))
	}
	if skippedRows != 0 {
		var ok bool
		encoded, ok = skipImageRows_4C8040(encoded, width, skippedRows)
		if !ok {
			return
		}
	}
	r.interlacedRowParity_973F68 ^= firstRow & 0x1
	pixbuf := r.PixBuffer()
	visibleWidth := clip.Dx()
	for rowOffset := 0; rowOffset < height; rowOffset++ {
		screenY := firstRow + rowOffset
		rowStart := pixbuf.PixOffset(left, screenY)
		if r.interlacingEnabled_973F94 {
			r.interlacedRowParity_973F68 ^= 1
			if r.interlacedRowParity_973F68 != 0 {
				if rowOffset != 0 {
					previousRow := pixbuf.Pix[pixbuf.PixOffset(left, screenY-1):]
					copy(pixbuf.Pix[rowStart:rowStart+visibleWidth], previousRow)
				}
				var ok bool
				encoded, ok = skipImageRows_4C8040(encoded, width, 1)
				if !ok {
					return
				}
				continue
			}
		}
		framebufferRow := pixbuf.Pix[rowStart : rowStart+visibleWidth]
		for column := 0; column < width; {
			run, next, ok := readImageRun(encoded)
			if !ok || run.pixelCount > width-column {
				return
			}
			source := encoded[imageRunHeaderSize:]
			encoded = next
			runLeft := pos.X + column
			column += run.pixelCount

			var (
				drawWordRun     drawWordRunFunc
				drawMaterialRun drawMaterialRunFunc
				bytesPerPixel   int
			)
			switch run.command & imageRunCommandMask {
			case imageRunTransparent:
				continue
			case imageRunPackedColor, imageRunPackedColorAlt:
				drawWordRun = ops.drawPackedColor
				bytesPerPixel = 2
			case imageRunMaterial:
				drawMaterialRun = ops.drawMaterialIntensity
				bytesPerPixel = 1
			case imageRunColorAlpha:
				drawWordRun = ops.drawColorAlpha
				bytesPerPixel = 2
			case imageRunWordExtension:
				drawWordRun = ops.drawWordExtension
				bytesPerPixel = 2
			}
			if drawMaterialRun == nil && drawWordRun == nil {
				return
			}
			visibleLeft := max(left, runLeft)
			visiblePixels := min(right, runLeft+run.pixelCount) - visibleLeft
			if visiblePixels <= 0 {
				continue
			}
			visibleSource := source[bytesPerPixel*(visibleLeft-runLeft):]
			visibleDestination := framebufferRow[visibleLeft-left:]
			if drawMaterialRun != nil {
				_, _ = drawMaterialRun(visibleDestination, visibleSource, run.command>>imageRunMaterialShift, visiblePixels)
			} else {
				_, _ = drawWordRun(visibleDestination, visibleSource, visiblePixels)
			}
		}
	}
}

func copyLittleEndianPixels16(dst []uint16, src []byte) int {
	pixelCount := min(len(dst), len(src)/2)
	for i := range dst[:pixelCount] {
		dst[i] = binary.LittleEndian.Uint16(src[2*i:])
	}
	return pixelCount
}

type pixdataRun struct {
	command    byte
	pixelCount int
}

func readImageRun(encoded []byte) (pixdataRun, []byte, bool) {
	if len(encoded) < imageRunHeaderSize {
		return pixdataRun{}, nil, false
	}
	command := encoded[0]
	pixelCount := int(encoded[1])
	if pixelCount <= 0 {
		return pixdataRun{}, nil, false
	}
	var payloadSize int
	switch command & imageRunCommandMask {
	case imageRunTransparent:
	case imageRunPackedColor, imageRunColorAlpha, imageRunWordExtension, imageRunPackedColorAlt:
		payloadSize = 2 * pixelCount
	case imageRunMaterial:
		payloadSize = pixelCount
	default:
		return pixdataRun{}, nil, false
	}
	if payloadSize > len(encoded)-imageRunHeaderSize {
		return pixdataRun{}, nil, false
	}
	return pixdataRun{command: command, pixelCount: pixelCount}, encoded[imageRunHeaderSize+payloadSize:], true
}

func skipImageRows_4C8040(encoded []byte, width int, rowCount int) ([]byte, bool) {
	if width <= 0 || rowCount < 0 {
		return nil, false
	}
	for row := 0; row < rowCount; row++ {
		for covered := 0; covered < width; {
			run, next, ok := readImageRun(encoded)
			if !ok || run.pixelCount > width-covered {
				return nil, false
			}
			encoded = next
			covered += run.pixelCount
		}
	}
	return encoded, true
}

type blendWordPixelFunc func(destinationPixel, sourcePixel uint16) uint16

func (r *NoxRender) blendWordRun(dst []uint16, src []byte, pixelCount int, blendPixel blendWordPixelFunc) (_ []uint16, _ []byte) {
	if pixelCount < 0 {
		panic("negative size")
	}
	remainingDestination := dst[pixelCount:]
	remainingSource := src[2*pixelCount:]
	for i := 0; i < pixelCount; i++ {
		destinationPixel := dst[i]
		sourcePixel := binary.LittleEndian.Uint16(src[2*i:])
		dst[i] = blendPixel(destinationPixel, sourcePixel)
	}
	return remainingDestination, remainingSource
}

type blendMaterialPixelFunc func(destinationPixel uint16, intensity byte) uint16

func (r *NoxRender) blendMaterialRun(dst []uint16, src []byte, pixelCount int, blendPixel blendMaterialPixelFunc) (_ []uint16, _ []byte) {
	if pixelCount < 0 {
		panic("negative size")
	}
	remainingDestination := dst[pixelCount:]
	remainingSource := src[pixelCount:]
	for i := 0; i < pixelCount; i++ {
		destinationPixel := dst[i]
		sourcePixel := src[i]
		dst[i] = blendPixel(destinationPixel, sourcePixel)
	}
	return remainingDestination, remainingSource
}

func pixOpSrc(dst []uint16, src []byte, pixelCount int) (_ []uint16, _ []byte) {
	if pixelCount < 0 {
		panic("negative size")
	}
	copyLittleEndianPixels16(dst[:pixelCount], src[:pixelCount*2])
	return dst[pixelCount:], src[pixelCount*2:]
}

func (r *NoxRender) blendMultipliedSpriteRunHalf_4C8C00(dst []uint16, src []byte, pixelCount int) (_ []uint16, _ []byte) {
	multiplier := r.p.SpriteColorMultiplier()

	return r.blendWordRun(dst, src, pixelCount, func(destinationPixel, sourcePixel uint16) uint16 {
		sourceColor := SplitColor16(sourcePixel)
		destinationColor := SplitColor16(destinationPixel)
		return sourceColor.Mult(multiplier).Over(destinationColor).Make16()
	})
}

func (r *NoxRender) pixOpOver4444(dst []uint16, src []byte, pixelCount int) (_ []uint16, _ []byte) {
	return r.blendWordRun(dst, src, pixelCount, func(destinationPixel uint16, sourcePixel uint16) uint16 {
		destinationColor := SplitColor16(destinationPixel)
		sourceColor, sourceAlpha := SplitColor4444(sourcePixel)
		return destinationColor.OverAlpha(sourceAlpha, sourceColor).Make16()
	})
}

func (r *NoxRender) pixOpOver4444Multiply(dst []uint16, src []byte, pixelCount int) (_ []uint16, _ []byte) {
	multiplier := r.p.SpriteColorMultiplier()

	return r.blendWordRun(dst, src, pixelCount, func(destinationPixel uint16, sourcePixel uint16) uint16 {
		destinationColor := SplitColor16(destinationPixel)
		sourceColor, sourceAlpha := SplitColor4444(sourcePixel)
		return destinationColor.OverAlpha(sourceAlpha, sourceColor.Mult(multiplier)).Make16()
	})
}

func (r *NoxRender) pixOpOver4444Alpha(dst []uint16, src []byte, pixelCount int) (_ []uint16, _ []byte) {
	globalAlpha := uint16(r.p.Alpha())

	return r.blendWordRun(dst, src, pixelCount, func(destinationPixel uint16, sourcePixel uint16) uint16 {
		destinationColor := SplitColor16(destinationPixel)
		sourceColor, sourceAlpha := SplitColor4444(sourcePixel)
		sourceAlpha = ((globalAlpha * sourceAlpha) >> 8) & 0xff
		return destinationColor.OverAlpha(sourceAlpha, sourceColor).Make16()
	})
}

func (r *NoxRender) multiplySpriteRun_4C8760(dst []uint16, src []byte, pixelCount int) (_ []uint16, _ []byte) {
	if pixelCount < 0 {
		panic("negative size")
	}
	out, rest := dst[:pixelCount], dst[pixelCount:]
	input, tail := src[:2*pixelCount], src[2*pixelCount:]
	multiplier := r.p.SpriteColorMultiplier()
	red, green, blue := uint32(multiplier.R), uint32(multiplier.G), uint32(multiplier.B)
	for i := range out {
		pixel := binary.LittleEndian.Uint16(input[2*i:])
		// Apply the multiplier to the five-bit channels and keep their
		// low five result bits, as in Color16.Mult followed by Make16.
		redBits := (red * uint32(pixel>>10&31) << 2) & 0x7c00
		greenBits := (green * uint32(pixel>>5&31) >> 3) & 0x03e0
		blueBits := (blue * uint32(pixel&31) >> 8) & 31
		out[i] = uint16(redBits | greenBits | blueBits)
	}
	return rest, tail
}

func (r *NoxRender) blendHalfSpriteRun_4C8570(dst []uint16, src []byte, pixelCount int) (_ []uint16, _ []byte) {
	return r.blendWordRun(dst, src, pixelCount, blendHalfRGB555MMX)
}

func (r *NoxRender) blendSpriteRunAlpha_4C82C0(dst []uint16, src []byte, pixelCount int) (_ []uint16, _ []byte) {
	alpha := uint16(r.p.Alpha())

	return r.blendWordRun(dst, src, pixelCount, func(destinationPixel uint16, sourcePixel uint16) uint16 {
		destinationColor := SplitColor16(destinationPixel)
		sourceColor := SplitColor16(sourcePixel)
		return destinationColor.OverAlpha(alpha, sourceColor).Make16()
	})
}

func (r *NoxRender) blendMultipliedSpriteRun_4C8850(dst []uint16, src []byte, pixelCount int) (_ []uint16, _ []byte) {
	alpha := uint16(r.p.Alpha())
	multiplier := r.p.SpriteColorMultiplier()

	return r.blendWordRun(dst, src, pixelCount, func(destinationPixel uint16, sourcePixel uint16) uint16 {
		destinationColor := SplitColor16(destinationPixel)
		sourceColor := SplitColor16(sourcePixel)
		return destinationColor.OverAlpha(alpha, sourceColor.Mult(multiplier)).Make16()
	})
}

func (r *NoxRender) colorizeSpriteRun_4C8D60(dst []uint16, src []byte, pixelCount int) (_ []uint16, _ []byte) {
	multiplier := r.p.SpriteColorMultiplier()

	return r.blendWordRun(dst, src, pixelCount, func(_ uint16, colorIndex uint16) uint16 {
		var intensity uint16
		if int(colorIndex) < len(r.colors.revTable) {
			intensity = uint16(r.colors.revTable[colorIndex])
		}
		return multiplier.MultI(intensity).Make16()
	})
}

func (r *NoxRender) addRGB565Run_4C9B20(dst []uint16, src []byte, pixelCount int) (_ []uint16, _ []byte) {
	return r.blendWordRun(dst, src, pixelCount, func(destinationPixel uint16, sourceRGB565 uint16) uint16 {
		destinationColor := SplitColor16(destinationPixel)
		destinationColor.R += (sourceRGB565>>8)&0xF8 | 7
		destinationColor.G += (sourceRGB565>>3)&0xFC | 3
		destinationColor.B += (sourceRGB565<<3)&0xF8 | 7
		return destinationColor.Saturate().Make16()
	})
}

func (r *NoxRender) pixOpSrcMultiplyIndexed(dst []uint16, src []byte, materialIndex byte, pixelCount int) (_ []uint16, _ []byte) {
	multiplier := r.p.SpriteColorMultiplier()
	materialColor := r.p.MaterialRGB(int(materialIndex))

	return r.blendMaterialRun(dst, src, pixelCount, func(_ uint16, intensity byte) uint16 {
		return multiplier.Mult(materialColor.MultI(uint16(intensity))).Make16()
	})
}

func (r *NoxRender) pixOpSrcIndexed(dst []uint16, src []byte, materialIndex byte, pixelCount int) (_ []uint16, _ []byte) {
	materialColor := r.p.MaterialRGB(int(materialIndex))

	return r.blendMaterialRun(dst, src, pixelCount, func(_ uint16, intensity byte) uint16 {
		return materialColor.MultI(uint16(intensity)).Make16()
	})
}

func (r *NoxRender) pixOpOverAlpha50Indexed(dst []uint16, src []byte, materialIndex byte, pixelCount int) (_ []uint16, _ []byte) {
	materialColor := r.p.MaterialRGB(int(materialIndex))

	return r.blendMaterialRun(dst, src, pixelCount, func(destinationPixel uint16, intensity byte) uint16 {
		destinationColor := SplitColor16(destinationPixel)
		return destinationColor.Over(materialColor.MultI(uint16(intensity))).Make16()
	})
}

func (r *NoxRender) pixOpOverAlphaIndexed(dst []uint16, src []byte, materialIndex byte, pixelCount int) (_ []uint16, _ []byte) {
	alpha := uint16(r.p.Alpha())
	materialColor := r.p.MaterialRGB(int(materialIndex))

	return r.blendMaterialRun(dst, src, pixelCount, func(destinationPixel uint16, intensity byte) uint16 {
		destinationColor := SplitColor16(destinationPixel)
		return destinationColor.OverAlpha(alpha, materialColor.MultI(uint16(intensity))).Make16()
	})
}

func (r *NoxRender) pixOpOverMultiplyAlpha50Indexed(dst []uint16, src []byte, materialIndex byte, pixelCount int) (_ []uint16, _ []byte) {
	multiplier := r.p.SpriteColorMultiplier()
	materialColor := r.p.MaterialRGB(int(materialIndex))

	return r.blendMaterialRun(dst, src, pixelCount, func(destinationPixel uint16, intensity byte) uint16 {
		destinationColor := SplitColor16(destinationPixel)
		sourceColor := materialColor.MultI(uint16(intensity))
		// GAME.EXE 004C94D0 multiplies the blended channels by the light.
		blended := Color16{
			R: (destinationColor.R + sourceColor.R) >> 1,
			G: (destinationColor.G + sourceColor.G) >> 1,
			B: (destinationColor.B + sourceColor.B) >> 1,
		}
		return blended.Mult(multiplier).Make16()
	})
}

func (r *NoxRender) pixOpOverMultiplyAlphaIndexed(dst []uint16, src []byte, materialIndex byte, pixelCount int) (_ []uint16, _ []byte) {
	alpha := uint16(r.p.Alpha())
	multiplier := r.p.SpriteColorMultiplier()
	materialColor := r.p.MaterialRGB(int(materialIndex))

	return r.blendMaterialRun(dst, src, pixelCount, func(destinationPixel uint16, intensity byte) uint16 {
		destinationColor := SplitColor16(destinationPixel)
		return destinationColor.OverAlpha(alpha, materialColor.MultI(uint16(intensity)).Mult(multiplier)).Make16()
	})
}
