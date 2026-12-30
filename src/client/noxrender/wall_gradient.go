package noxrender

import (
	"encoding/binary"
	"image"

	"github.com/opennox/libs/noximage"
)

// WallGradientOptions supplies the viewport, sight and frame bounds used by
// the original RGB555 wall renderer.
type WallGradientOptions struct {
	Viewport                    image.Rectangle
	LeftClipX, RightClipX       int32
	BottomClipY, TrimBottomRows int32
	BackbufferHeight            int
	WorldYOffset                int // World Y at screen Y zero, used for interlacing.
	HighResolution              bool
}

// DrawGradientWallSprite_480EF0 applies the original MMX RGB555 light ramp
// to a clipped type-3 wall image. GAME.EXE PE32 file offset 0x080EF0.
func DrawGradientWallSprite_480EF0(frame *noximage.Image16, encoded []byte, position image.Point, startRGB, endRGB *[3]uint32, opts WallGradientOptions) {
	origin, size, ok := readSpritePixelBounds(encoded, position)
	if !ok || frame == nil {
		return
	}
	sourceWidth := int32(size.X)
	sourceHeight := int32(size.Y) - opts.TrimBottomRows
	imageScreenX, imageScreenY := int32(origin.X), int32(origin.Y)
	view := opts.Viewport

	dstScreenX, dstScreenY := max(imageScreenX, int32(view.Min.X)), max(imageScreenY, int32(view.Min.Y))
	skipColumns, skipRows := dstScreenX-imageScreenX, dstScreenY-imageScreenY
	drawWidth := min(sourceWidth-skipColumns, int32(view.Max.X)-dstScreenX)
	drawHeight := min(sourceHeight-skipRows, int32(view.Max.Y)-dstScreenY)
	if drawWidth <= 0 || drawHeight <= 0 {
		return
	}
	drawHeight = min(drawHeight, max(0, opts.BottomClipY-dstScreenY))
	// GAME.EXE 0048105C applies the sight clip after adjusting for viewport clipping.
	sightSkipColumns := max(0, opts.LeftClipX-dstScreenX-skipColumns)
	skipColumns += sightSkipColumns
	drawWidth = min(drawWidth-sightSkipColumns, opts.RightClipX-dstScreenX-skipColumns)
	dstScreenX += sightSkipColumns

	framePitchPixels := frame.Stride
	frameHeight := min(frame.Rect.Dy(), opts.BackbufferHeight)
	if drawWidth <= 0 || drawHeight <= 0 || dstScreenX < 0 || int(dstScreenX+drawWidth) > framePitchPixels || dstScreenY < 0 ||
		int(dstScreenY+drawHeight) > frameHeight {
		return
	}
	frameEnd := min(framePitchPixels*frameHeight, len(frame.Pix))
	lastPixel := int(dstScreenY+drawHeight-1)*framePitchPixels + int(dstScreenX+drawWidth)
	if lastPixel > frameEnd {
		return
	}
	dstStart := int(dstScreenY)*framePitchPixels + int(dstScreenX)
	dstPixels := frame.Pix[dstStart:frameEnd]

	const wallLightFractionBits = 8 // GAME.EXE 004810C1 prepares the channel coefficients.
	var lightAtColumnZero, lightStepPerColumn [3]uint32
	for channel := range lightAtColumnZero {
		startCoefficient := int32(startRGB[channel]) << wallLightFractionBits
		endCoefficient := int32(endRGB[channel]) << wallLightFractionBits
		lightAtColumnZero[channel] = uint32(startCoefficient)
		lightStepPerColumn[channel] = uint32((endCoefficient - startCoefficient) / sourceWidth)
	}
	firstWorldRow := opts.WorldYOffset + int(dstScreenY)
	clipEndColumn := skipColumns + drawWidth
	runData := encoded[imagePixelHeaderSize:]
	var previousDstRow []uint16
	duplicatePixelCount := 0
	for row := -skipRows; row < drawHeight; row++ {
		var dstRow []uint16
		shadeRow := false
		if row >= 0 {
			dstRow = dstPixels[int(row)*framePitchPixels:]
			shadeRow = opts.HighResolution || (firstWorldRow+int(row))&1 == 0
			if !shadeRow && duplicatePixelCount != 0 {
				copyCount := min(duplicatePixelCount, len(dstRow))
				copy(dstRow[:copyCount], previousDstRow[:copyCount])
			}
		}
		duplicatePixelCount = 0
		for runStartColumn := int32(0); runStartColumn < sourceWidth; {
			if len(runData) < imageRunHeaderSize {
				return
			}
			runCommand, runLength := runData[0], int32(runData[1])
			runData = runData[imageRunHeaderSize:]
			if runLength == 0 {
				// GAME.EXE 00481365 continues after empty runs. Skip the
				// MMX call because 00480839 writes a pixel even at width zero.
				continue
			}
			runEndColumn := runStartColumn + runLength
			if runEndColumn > sourceWidth {
				return
			}
			// The wall decoder at 004812CE examines the entire command byte.
			var literalPixels []byte
			if runCommand == imageRunPackedColor {
				byteCount := 2 * int(runLength)
				if byteCount > len(runData) {
					return
				}
				literalPixels = runData[:byteCount]
				runData = runData[byteCount:]
			}
			if shadeRow && runStartColumn < clipEndColumn && runEndColumn > skipColumns {
				if literalPixels != nil {
					firstColumn := max(runStartColumn, skipColumns)
					endColumn := min(runEndColumn, clipEndColumn)
					pixelCount := int(endColumn - firstColumn)
					source := literalPixels[2*(firstColumn-runStartColumn) : 2*(endColumn-runStartColumn)]
					light := lightAtColumnZero
					for channel := range light {
						light[channel] += uint32(firstColumn) * lightStepPerColumn[channel]
					}
					dstColumn := int(firstColumn - skipColumns)
					shadeWallSpan_480700(dstRow[dstColumn:dstColumn+pixelCount], source, light, lightStepPerColumn)
					duplicatePixelCount += pixelCount
				} else if runStartColumn >= skipColumns {
					// GAME.EXE 00481365 counts the full transparent run when
					// choosing how many pixels to copy to the interlaced row.
					duplicatePixelCount += int(runLength)
				}
			}
			runStartColumn = runEndColumn
		}
		previousDstRow = dstRow
	}
}

func shadeWallSpan_480700(destination []uint16, source []byte, light, lightStep [3]uint32) {
	// The RGB555 MMX multiplications at 004807C6 and following use
	// the high byte of each coefficient word.
	const coefficientMask = 0xff00
	for i := range destination {
		pixel := binary.LittleEndian.Uint16(source[2*i:])
		destination[i] = ShadeRGB555(pixel, light[0]&coefficientMask, light[1]&coefficientMask, light[2]&coefficientMask)

		light[0] += lightStep[0]
		light[1] += lightStep[1]
		light[2] += lightStep[2]
	}
}
