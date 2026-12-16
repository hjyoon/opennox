package legacy

import (
	"image"

	"github.com/opennox/opennox/v1/client/noxrender"
)

const (
	wallSpriteImageTypeMask     = 0x3f // GAME.EXE 00480F12 masks the bag image type.
	wallSpriteGradientImageType = 3    // GAME.EXE 00480F19 checks for a gradient wall image.
)

// drawGradientWallSprite_480EF0 passes the active wall raster and its clip
// state to the Go renderer. GAME.EXE PE32 file offset 0x080EF0.
func drawGradientWallSprite_480EF0(spriteData []byte, spritePosition image.Point, startRGB, endRGB *[3]uint32,
	bottomClipY, leftClipX, rightClipX, trimBottomRows int32) {
	frame := videoRasterFrame_973C94
	if frame == nil {
		return
	}
	opts := noxrender.WallGradientOptions{
		Viewport: image.Rectangle{
			Min: image.Pt(int(int32(legacyWords.viewportClipLeft_975D38)), int(int32(legacyWords.viewportClipTop_975D34))),
			Max: image.Pt(int(int32(legacyWords.viewportClipRight_975D20)), int(int32(legacyWords.viewportClipBottom_975D44))),
		},
		LeftClipX:        leftClipX,
		RightClipX:       rightClipX,
		BottomClipY:      bottomClipY,
		TrimBottomRows:   trimBottomRows,
		BackbufferHeight: int(int32(Nox_getBackbufHeight())),
		HighResolution:   Get_nox_client_highResFrontWalls_80820() != 0,
	}
	if !opts.HighResolution {
		// GAME.EXE 00473970 adds the viewport world offset to screen Y.
		opts.WorldYOffset = ViewportScreenToWorld_473970(image.Point{}).Y
	}
	noxrender.DrawGradientWallSprite_480EF0(frame, spriteData, spritePosition, startRGB, endRGB, opts)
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
