package legacy

import (
	"image"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

// Offsets in the original 0x973F18 region.
const (
	SpriteClipRightOffset_973F24              = 12
	SpriteClipLeftOffset_973F4C               = 52
	RecordImagePositionOffset_973F5C          = 68 // Read by original 0047D31B before updating the image's position.
	DrawnImageHeightOffset_973F64             = 76
	DrawnImageYOffset_973F6C                  = 84
	DrawnImageWidthOffset_973F70              = 88
	DrawnImageXOffset_973F74                  = 92
	spriteDrawParameterOffset_973F44          = 0x973F44 - 0x973F18 // Written by 0047D3F0.
	spriteFixedParametersPendingOffset_973F90 = 0x973F90 - 0x973F18 // Set by 0047D420 and cleared after a draw.
)

func ClearSpriteFixedParametersPending_973F90() {
	*memmap.PtrUint32(0x973F18, spriteFixedParametersPendingOffset_973F90) = 0
}

// The order of the six inputs differs from the order of the destination words.
func storeSpriteFixedParameters(values [6]int32) {
	for i, address := range [...]uintptr{0x973F80, 0x973F20, 0x973F3C, 0x973F38, 0x973F7C, 0x973F2C} {
		*memmap.PtrUint32(0x973F18, address-0x973F18) = uint32(values[i]) << 16
	}
}

func setSpriteFixedParameters_47D420(values [6]int32) {
	*memmap.PtrUint32(0x973F18, spriteFixedParametersPendingOffset_973F90) = 1
	storeSpriteFixedParameters(values)
}

// ResetSpriteDrawParameters_47D200 clears the auxiliary sprite parameters.
func ResetSpriteDrawParameters_47D200() {
	*memmap.PtrUint32(0x973F18, spriteDrawParameterOffset_973F44) = 0
	storeSpriteFixedParameters([6]int32{})
	ClearSpriteFixedParametersPending_973F90()
}

// Offsets in the original 0x5D4594 region.
const (
	savedPrimitiveClipBoundsOffset_713218 = 1305732
	savedImageClipBoundsOffset_713230     = 1305756
	savedClipFlagOffset_713240            = 1305772
)

var currentRenderData_973FA8 *noxrender.RenderData
var renderClipSnapshotActive_713228 uint32

func SetCurrentRenderData_973FA8(data *noxrender.RenderData) {
	currentRenderData_973FA8 = data
}

func saveDrawClipBounds(offset uintptr, bounds image.Rectangle) {
	*memmap.PtrT[[4]int32](0x5D4594, offset) = [4]int32{
		int32(bounds.Min.X), int32(bounds.Min.Y), int32(bounds.Max.X), int32(bounds.Max.Y),
	}
}

func loadDrawClipBounds(offset uintptr) image.Rectangle {
	words := memmap.PtrT[[4]int32](0x5D4594, offset)
	return image.Rectangle{
		Min: image.Pt(int(words[0]), int(words[1])),
		Max: image.Pt(int(words[2]), int(words[3])),
	}
}

func saveRenderClip_49F7F0() {
	if renderClipSnapshotActive_713228 != 0 {
		return
	}
	data := currentRenderData_973FA8
	*memmap.PtrInt32(0x5D4594, savedClipFlagOffset_713240) = data.ClipFlag()
	saveDrawClipBounds(savedImageClipBoundsOffset_713230, data.ImageClipBounds())
	saveDrawClipBounds(savedPrimitiveClipBoundsOffset_713218, data.PrimitiveClipBounds())
	renderClipSnapshotActive_713228 = 1
}

func restoreRenderClip_49F860() int32 {
	if renderClipSnapshotActive_713228 == 0 {
		return 0
	}
	data := currentRenderData_973FA8
	data.SetClipFlag(memmap.Int32(0x5D4594, savedClipFlagOffset_713240))
	data.SetImageClipBounds(loadDrawClipBounds(savedImageClipBoundsOffset_713230))
	rect := loadDrawClipBounds(savedPrimitiveClipBoundsOffset_713218)
	data.SetPrimitiveClipBounds(rect)
	renderClipSnapshotActive_713228 = 0
	return int32(rect.Max.X)
}

func SetRenderClipSnapshotActive_713228(v int) {
	renderClipSnapshotActive_713228 = uint32(v)
}

func SaveRenderClip_49F7F0() { saveRenderClip_49F7F0() }

func RestoreRenderClip_49F860() { restoreRenderClip_49F860() }

func SwapRenderClipFlag_49F6D0(flag int) int {
	data := currentRenderData_973FA8
	previous := data.ClipFlag()
	data.SetClipFlag(int32(flag))
	return int(previous)
}

func applyCurrentRenderClip_49F6F0(x, y, w, h int32) int32 {
	origin, size := image.Pt(int(x), int(y)), image.Pt(int(w), int(h))
	return int32(bool2int(currentRenderData_973FA8.SetRenderClipRect_49F6F0(origin, size)))
}

func clipRenderHorizontally_49F780(left, right int32) int32 {
	clip := currentRenderData_973FA8.ImageClipBounds()
	left = max(left, int32(clip.Min.X))
	right = min(right, int32(clip.Max.X))
	top, bottom := int32(clip.Min.Y), int32(clip.Max.Y)
	return applyCurrentRenderClip_49F6F0(left, top, right-left, bottom-top)
}

func ClipRenderHorizontally_49F780(left, right int) {
	clipRenderHorizontally_49F780(int32(left), int32(right))
}

func setHorizontalSpriteClip_47D380(firstX, secondX int32) bool {
	clip := currentRenderData_973FA8.ImageClipBounds()
	minimum, maximum := int32(clip.Min.X), int32(clip.Max.X)
	left, right := min(firstX, secondX), max(firstX, secondX)
	if left >= maximum || right < minimum {
		return false
	}
	left, right = max(left, minimum), min(right, maximum)
	if left == right {
		return false
	}
	if left != minimum || right != maximum {
		*memmap.PtrInt32(0x973F18, SpriteClipLeftOffset_973F4C) = left
		*memmap.PtrInt32(0x973F18, SpriteClipRightOffset_973F24) = right
		SetHorizontalSpriteClipPending_973F30(1)
	}
	return true
}
