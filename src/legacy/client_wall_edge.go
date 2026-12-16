package legacy

import (
	"encoding/binary"
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
)

const (
	wallSpriteGradientImageType = 3  // GAME.EXE 00480F19 checks the masked image type.
	wallSpriteHeaderSize        = 17 // GAME.EXE 00480F90 advances past the Y origin and the tag byte.
	wallSpriteLiteralRun        = 2  // GAME.EXE 004812CE checks for a run of 16-bit source pixels.
	wallLightFractionBits       = 8  // GAME.EXE 004810C1 builds the RGB coefficients with eight fraction bits.
)

// drawGradientWallSprite_480EF0 applies the light ramp to a clipped wall image.
// GAME.EXE PE32 file offset 0x080EF0.
func drawGradientWallSprite_480EF0(sprite noxrender.ImageHandle, spriteScreenX, spriteScreenY int32, startRGB, endRGB *[3]uint32,
	bottomClipY, leftClipX, rightClipX, trimBottomRows int32) unsafe.Pointer {
	if sprite == nil {
		return nil
	}
	spriteImage := GetClient().R2().GetBag().AsImage(sprite)
	if spriteImage.Type()&0x3f != wallSpriteGradientImageType {
		return unsafe.Pointer(sprite)
	}
	spriteData := spriteImage.Pixdata()
	if len(spriteData) == 0 {
		return nil
	}
	spriteDataPointer := unsafe.Pointer(&spriteData[0])
	if len(spriteData) < wallSpriteHeaderSize {
		return spriteDataPointer
	}
	sourceWidth := int32(binary.LittleEndian.Uint32(spriteData[:4]))
	sourceHeight := int32(binary.LittleEndian.Uint32(spriteData[4:8])) - trimBottomRows
	imageScreenX := int32(binary.LittleEndian.Uint32(spriteData[8:12])) + spriteScreenX
	imageScreenY := int32(binary.LittleEndian.Uint32(spriteData[12:16])) + spriteScreenY
	viewportLeft, viewportRight := int32(legacyWords.viewportClipLeft_975D38), int32(legacyWords.viewportClipRight_975D20)
	viewportTop, viewportBottom := int32(legacyWords.viewportClipTop_975D34), int32(legacyWords.viewportClipBottom_975D44)

	dstScreenX, dstScreenY := max(imageScreenX, viewportLeft), max(imageScreenY, viewportTop)
	skipColumns, skipRows := dstScreenX-imageScreenX, dstScreenY-imageScreenY
	drawWidth := min(sourceWidth-skipColumns, viewportRight-dstScreenX)
	drawHeight := min(sourceHeight-skipRows, viewportBottom-dstScreenY)
	if drawWidth <= 0 || drawHeight <= 0 {
		return spriteDataPointer
	}
	drawHeight = min(drawHeight, max(0, bottomClipY-dstScreenY))
	// GAME.EXE 0048105C applies the sight clip after adjusting for viewport clipping.
	sightSkipColumns := max(0, leftClipX-dstScreenX-skipColumns)
	skipColumns += sightSkipColumns
	drawWidth = min(drawWidth-sightSkipColumns, rightClipX-dstScreenX-skipColumns)
	dstScreenX += sightSkipColumns

	frame := videoRasterFrame_973C94
	if frame == nil {
		return spriteDataPointer
	}
	framePitchPixels := frame.Stride
	frameHeight := min(frame.Rect.Dy(), int(int32(Nox_getBackbufHeight())))
	if drawWidth <= 0 || drawHeight <= 0 || dstScreenX < 0 || int(dstScreenX+drawWidth) > framePitchPixels || dstScreenY < 0 ||
		int(dstScreenY+drawHeight) > frameHeight {
		return spriteDataPointer
	}

	frameEnd := min(framePitchPixels*frameHeight, len(frame.Pix))
	lastPixel := int(dstScreenY+drawHeight-1)*framePitchPixels + int(dstScreenX+drawWidth)
	if lastPixel > frameEnd {
		return spriteDataPointer
	}
	dstStart := int(dstScreenY)*framePitchPixels + int(dstScreenX)
	dstPixels := frame.Pix[dstStart:frameEnd]
	var lightAtColumnZero, lightStepPerColumn [3]uint32
	for channel := range lightAtColumnZero {
		startCoefficient := int32(startRGB[channel]) << wallLightFractionBits
		endCoefficient := int32(endRGB[channel]) << wallLightFractionBits
		lightAtColumnZero[channel] = uint32(startCoefficient)
		lightStepPerColumn[channel] = uint32((endCoefficient - startCoefficient) / sourceWidth)
	}
	firstWorldRow := ViewportScreenToWorld_473970(image.Pt(0, int(dstScreenY))).Y
	drawEveryRow := Get_nox_client_highResFrontWalls_80820() != 0
	runData := spriteData[wallSpriteHeaderSize:]
	var previousDstRow []uint16
	duplicatePixelCount := 0
	for row := -skipRows; row < drawHeight; row++ {
		var dstRow []uint16
		shadeRow := false
		if row >= 0 {
			dstRow = dstPixels[int(row)*framePitchPixels:]
			shadeRow = drawEveryRow || (firstWorldRow+int(row))&1 == 0
			if !shadeRow && duplicatePixelCount != 0 {
				copyCount := min(duplicatePixelCount, len(dstRow))
				copy(dstRow[:copyCount], previousDstRow[:copyCount])
			}
		}
		duplicatePixelCount = 0
		for runStartColumn := int32(0); runStartColumn < sourceWidth; {
			if len(runData) < 2 {
				return spriteDataPointer
			}
			runType, runLength := runData[0], int32(runData[1])
			runData = runData[2:]
			runEndColumn := runStartColumn + runLength
			if runLength == 0 || runEndColumn > sourceWidth {
				return spriteDataPointer
			}
			if runType == wallSpriteLiteralRun && int(runLength)*2 > len(runData) {
				return spriteDataPointer
			}
			if shadeRow && runStartColumn < skipColumns+drawWidth && runEndColumn > skipColumns {
				firstColumn := max(runStartColumn, skipColumns)
				endColumn := min(runEndColumn, skipColumns+drawWidth)
				if runType == wallSpriteLiteralRun {
					pixelCount := int(endColumn - firstColumn)
					literalPixels := runData[2*(firstColumn-runStartColumn) : 2*(endColumn-runStartColumn)]
					light := lightAtColumnZero
					for channel := range light {
						light[channel] += uint32(firstColumn) * lightStepPerColumn[channel]
					}
					dstColumn := int(firstColumn - skipColumns)
					shadeWallSpan_480700(dstRow[dstColumn:dstColumn+pixelCount], literalPixels, light, lightStepPerColumn)
					duplicatePixelCount += pixelCount
				} else if runStartColumn >= skipColumns {
					// GAME.EXE 00481365 counts the full transparent run in the
					// span duplicated by the interlaced path at 004811A8.
					duplicatePixelCount += int(runLength)
				}
			}
			if runType == wallSpriteLiteralRun {
				runData = runData[2*runLength:]
			}
			runStartColumn = runEndColumn
		}
		previousDstRow = dstRow
	}
	return spriteDataPointer
}

func shadeWallSpan_480700(destination []uint16, source []byte, light, lightStep [3]uint32) {
	// GAME.EXE 00480F2A selects 00480700 on MMX-capable CPUs. Its RGB555
	// multiplications at 004807C6 and following use the high coefficient byte.
	const coefficientMask = 0xff00
	for i := range destination {
		pixel := binary.LittleEndian.Uint16(source[2*i:])
		destination[i] = noxrender.ShadeRGB555(pixel, light[0]&coefficientMask, light[1]&coefficientMask, light[2]&coefficientMask)

		light[0] += lightStep[0]
		light[1] += lightStep[1]
		light[2] += lightStep[2]
	}
}

// ShadeWallSpan_480860 shades a wall span and advances the caller's light coefficients.
func ShadeWallSpan_480860(destination, source []uint16, pixelCount int, light, lightStep []uint32) {
	for i := 0; i < pixelCount; i++ {
		destination[i] = noxrender.ShadeRGB555(source[i], light[0], light[1], light[2])

		light[0] += lightStep[0]
		light[1] += lightStep[1]
		light[2] += lightStep[2]
	}
}
