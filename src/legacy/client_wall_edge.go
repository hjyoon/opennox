package legacy

import (
	"encoding/binary"
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func drawWallEdge_480EF0(sprite noxrender.ImageHandle, screenX, screenY int32, startLight, endLight *[3]uint32,
	bottomLimit, leftLimit, rightLimit, trimBottomRows int32) unsafe.Pointer {
	if sprite == nil {
		return nil
	}
	imageData := GetClient().R2().GetBag().AsImage(sprite)
	if imageData.Type()&0x3f != 3 {
		return unsafe.Pointer(sprite)
	}
	pixels := imageData.Pixdata()
	if len(pixels) == 0 {
		return nil
	}
	result := unsafe.Pointer(&pixels[0])
	if len(pixels) < 17 {
		return result
	}
	sourceWidth := int32(binary.LittleEndian.Uint32(pixels[:4]))
	sourceHeight := int32(binary.LittleEndian.Uint32(pixels[4:8])) - trimBottomRows
	xPos := int32(binary.LittleEndian.Uint32(pixels[8:12])) + screenX
	yPos := int32(binary.LittleEndian.Uint32(pixels[12:16])) + screenY
	clipLeft, clipRight := int32(legacyWords.viewportClipLeft_975D38), int32(legacyWords.viewportClipRight_975D20)
	clipTop, clipBottom := int32(legacyWords.viewportClipTop_975D34), int32(legacyWords.viewportClipBottom_975D44)

	drawX, drawY := max(xPos, clipLeft), max(yPos, clipTop)
	skipX, skipY := drawX-xPos, drawY-yPos
	width := min(sourceWidth-skipX, clipRight-drawX)
	height := min(sourceHeight-skipY, clipBottom-drawY)
	if width <= 0 || height <= 0 {
		return result
	}
	height = min(height, max(0, bottomLimit-drawY))
	moveX := max(0, leftLimit-drawX-skipX)
	skipX += moveX
	width = min(width-moveX, rightLimit-drawX-skipX)
	drawX += moveX

	pitch := int(int32(Nox_getBackbufferPitch())) / 2
	frameHeight := int(int32(Nox_getBackbufHeight()))
	if width <= 0 || height <= 0 || drawX < 0 || int(drawX+width) > pitch || drawY < 0 ||
		int(drawY+height) > frameHeight || videoRows == nil {
		return result
	}

	rows := unsafe.Slice(videoRows, frameHeight)
	if rows[drawY] == nil {
		return result
	}
	rowStart := unsafe.Add(unsafe.Pointer(rows[drawY]), 2*int(drawX))
	buffer := unsafe.Slice((*uint16)(rowStart), pitch*(frameHeight-int(drawY))-int(drawX))
	var base, step [3]uint32
	light0, light1 := startLight, endLight
	for i := range base {
		value := int32(light0[i]) << 8
		base[i] = uint32(value)
		step[i] = uint32(((int32(light1[i]) << 8) - value) / sourceWidth)
	}
	parity := ViewportScreenToWorld_473970(image.Pt(0, int(drawY))).Y
	highRes := Get_nox_client_highResFrontWalls_80820() != 0
	pixels = pixels[17:]
	var previous []uint16
	repeat := 0
	for row := -skipY; row < height; row++ {
		var destination []uint16
		draw := false
		if row >= 0 {
			destination = buffer[int(row)*pitch:]
			draw = highRes || (parity+int(row))&1 == 0
			if !draw && repeat != 0 {
				copied := min(repeat, len(destination))
				copy(destination[:copied], previous[:copied])
			}
		}
		repeat = 0
		for column := int32(0); column < sourceWidth; {
			if len(pixels) < 2 {
				return result
			}
			op, size := pixels[0], int32(pixels[1])
			pixels = pixels[2:]
			end := column + size
			if size == 0 || end > sourceWidth {
				return result
			}
			if op == 2 && int(size)*2 > len(pixels) {
				return result
			}
			if draw && column < skipX+width && end > skipX {
				from := max(column, skipX)
				to := min(end, skipX+width)
				if op == 2 {
					count := int(to - from)
					source := (*uint16)(unsafe.Pointer(&pixels[2*(from-column)]))
					light := base
					for i := range light {
						light[i] += uint32(from) * step[i]
					}
					start := int(from - skipX)
					shadeWallSpan_480700(destination[start:start+count], unsafe.Slice(source, count), light, step)
					repeat += count
				} else if column >= skipX {
					// A transparent run starting in the clip contributes its whole
					// length to the row duplicated in interlaced mode.
					repeat += int(size)
				}
			}
			if op == 2 {
				pixels = pixels[2*size:]
			}
			column = end
		}
		previous = destination
	}
	return result
}

func shadeWallSpan_480700(destination, source []uint16, light, lightStep [3]uint32) {
	// GAME.EXE 00480F2A selects 00480700 on MMX-capable CPUs. Its RGB555
	// multiplications at 004807C6 and following use the high coefficient byte.
	shadeWallSpan(destination, source, len(source), light[:], lightStep[:], 0xff00)
}

// ShadeWallSpan_480860 shades a wall span and advances the caller's light coefficients.
func ShadeWallSpan_480860(destination, source []uint16, pixelCount int, light, lightStep []uint32) {
	shadeWallSpan(destination, source, pixelCount, light, lightStep, ^uint32(0))
}

func shadeWallSpan(destination, source []uint16, pixelCount int, light, lightStep []uint32, lightMask uint32) {
	for i := 0; i < pixelCount; i++ {
		destination[i] = noxrender.ShadeRGB555(source[i], light[0]&lightMask, light[1]&lightMask, light[2]&lightMask)

		light[0] += lightStep[0]
		light[1] += lightStep[1]
		light[2] += lightStep[2]
	}
}
