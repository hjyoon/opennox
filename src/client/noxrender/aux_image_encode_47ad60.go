package noxrender

import (
	"encoding/binary"
	"image"
	"image/color"

	noxcolor "github.com/opennox/libs/color"
)

const auxTileSize = 46

func auxTileScanline(y int) (left, width int) {
	radius := min(y, auxTileSize-1-y)
	return auxTileSize/2 - radius, 2*radius + 1
}

// encodeAuxFloorTexture_47AD60 writes the RGB555 pixels inside the floor
// diamond. GAME.EXE PE32 file offset 0x07AD60.
func encodeAuxFloorTexture_47AD60(source *image.NRGBA) []byte {
	out := make([]byte, 0, auxTileSize*auxTileSize)
	for y := 0; y < auxTileSize; y++ {
		left, width := auxTileScanline(y)
		for x := left; x < left+width; x++ {
			p := source.NRGBAAt(x, y)
			out = binary.LittleEndian.AppendUint16(out, uint16(noxcolor.RGB555Color(p.R, p.G, p.B)))
		}
	}
	return out
}

// encodeAuxFloorEdge_47AF30 writes an inclusive scanline range and runs
// of background, literal color, or floor texture. GAME.EXE offset 0x07AF30.
func encodeAuxFloorEdge_47AF30(source *image.NRGBA) []byte {
	const (
		skip    = 1
		literal = 2
		texture = 3
	)
	skipPixel := source.NRGBAAt(1, 0)
	texturePixel := source.NRGBAAt(0, 0)
	skipColor := noxcolor.RGB555Color(skipPixel.R, skipPixel.G, skipPixel.B)
	textureColor := noxcolor.RGB555Color(texturePixel.R, texturePixel.G, texturePixel.B)

	firstRow, lastRow := -1, -1
	for y := 0; y < auxTileSize; y++ {
		left, width := auxTileScanline(y)
		for x := left; x < left+width; x++ {
			if source.NRGBAAt(x, y) != skipPixel {
				if firstRow == -1 {
					firstRow = y
				}
				lastRow = y
				break
			}
		}
	}
	out := []byte{byte(firstRow), byte(lastRow)}
	if firstRow < 0 {
		return out
	}
	for y := firstRow; y <= lastRow; y++ {
		left, width := auxTileScanline(y)
		var previous byte
		countOffset := 0
		for x := left; x < left+width; x++ {
			pixel := source.NRGBAAt(x, y)
			packed := noxcolor.RGB555Color(pixel.R, pixel.G, pixel.B)
			kind := byte(literal)
			switch packed {
			case skipColor:
				kind = skip
			case textureColor:
				kind = texture
			}
			if kind == previous {
				out[countOffset]++
			} else {
				out = append(out, kind, 1)
				previous, countOffset = kind, len(out)-1
			}
			if kind == literal {
				out = binary.LittleEndian.AppendUint16(out, uint16(packed))
			}
		}
	}
	return out
}

// GAME.EXE 0047D0BB uses these seven RGB keys at 005AC858. Their order is
// the material index encoded in the high nibble of the run command.
var auxMaterialKeys_5AC858 = [...]color.NRGBA{
	{R: 1, G: 2, B: 3, A: 255},
	{R: 255, A: 255},
	{G: 255, A: 255},
	{B: 255, A: 255},
	{R: 255, G: 255, A: 255},
	{G: 255, B: 255, A: 255},
	{R: 255, G: 255, B: 255, A: 255},
}

func matchesAuxSpriteKey(pixel, key color.NRGBA) bool {
	red := int(pixel.R) - int(key.R)
	green := int(pixel.G) - int(key.G)
	blue := int(pixel.B) - int(key.B)
	const tolerance = 5
	return -tolerance <= red && red <= tolerance &&
		-tolerance <= green && green <= tolerance &&
		-tolerance <= blue && blue <= tolerance
}

// encodeAuxSprite_47B7F0 crops against the top-left RGB key and emits the
// renderer's scanline commands. GAME.EXE PE32 file offset 0x07B7F0.
func encodeAuxSprite_47B7F0(source, material, alpha *image.NRGBA, imageType byte) []byte {
	key := source.NRGBAAt(0, 0)
	bounds := source.Bounds()
	covered := image.Rectangle{Min: bounds.Max}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if !matchesAuxSpriteKey(source.NRGBAAt(x, y), key) {
				covered.Min.X = min(covered.Min.X, x)
				covered.Min.Y = min(covered.Min.Y, y)
				covered.Max.X = max(covered.Max.X, x+1)
				covered.Max.Y = max(covered.Max.Y, y+1)
			}
		}
	}
	if covered.Empty() {
		return make([]byte, imagePixelHeaderSize+2)
	}
	out := make([]byte, imagePixelHeaderSize, imagePixelHeaderSize+covered.Dx()*covered.Dy()*3+2)
	binary.LittleEndian.PutUint32(out[0:4], uint32(covered.Dx()))
	binary.LittleEndian.PutUint32(out[4:8], uint32(covered.Dy()))
	binary.LittleEndian.PutUint32(out[8:12], uint32(covered.Min.X))
	binary.LittleEndian.PutUint32(out[12:16], uint32(covered.Min.Y))
	out[16] = imageType | auxImageTypeFlag

	const maxRunPixels = 253
	for y := covered.Min.Y; y < covered.Max.Y; y++ {
		var previous byte
		countOffset := 0
		for x := covered.Min.X; x < covered.Max.X; x++ {
			pixel := source.NRGBAAt(x, y)
			command := byte(imageRunTransparent)
			var payload uint16
			if !matchesAuxSpriteKey(pixel, key) {
				command, payload = auxSpriteRun(pixel, material, alpha, imageType, x, y)
			}
			sameRun := command == previous
			if sameRun && out[countOffset] < maxRunPixels {
				out[countOffset]++
			} else {
				out = append(out, command, 1)
				previous, countOffset = command, len(out)-1
				if !sameRun && imageType == auxAlphaSprite && command == imageRunColorAlpha && x != covered.Min.X {
					// 0047CA19 records mode 2 when starting an alpha run
					// after the first pixel. Subsequent alpha pixels split.
					previous = imageRunPackedColor
				}
			}
			switch command & imageRunCommandMask {
			case imageRunPackedColor, imageRunColorAlpha, imageRunWordExtension:
				out = binary.LittleEndian.AppendUint16(out, payload)
			case imageRunMaterial:
				out = append(out, byte(payload))
			}
		}
	}
	return append(out, 0, 0)
}

func auxSpriteRun(pixel color.NRGBA, material, alpha *image.NRGBA, imageType byte, x, y int) (byte, uint16) {
	var opacity byte
	if alpha != nil {
		opacity = alpha.NRGBAAt(x, y).R
	}
	if material != nil {
		mask := material.NRGBAAt(x, y)
		for index, key := range auxMaterialKeys_5AC858 {
			if mask == key {
				materialCommand := byte(index) << imageRunMaterialShift
				if imageType == auxMaterialAlphaSprite {
					return materialCommand | imageRunWordExtension, uint16(pixel.R) | uint16(opacity)<<8
				}
				return materialCommand | imageRunMaterial, uint16(pixel.R)
			}
		}
	}
	if imageType == auxAlphaSprite || imageType == auxMaterialAlphaSprite {
		return imageRunColorAlpha, uint16(noxcolor.RGBA4444Color(pixel.R, pixel.G, pixel.B, opacity))
	}
	return imageRunPackedColor, uint16(noxcolor.RGB555Color(pixel.R, pixel.G, pixel.B))
}
