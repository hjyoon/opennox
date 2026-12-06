package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	reflectiveShieldDrawableSlotsOffset_6FD950 = 0x6FD950 - 0x5D4594 // GAME.EXE 00499375 stores the first shield.
	reflectiveShieldPositionOffsets_5AE7F0     = 0x5AE7F0 - 0x587000 // GAME.EXE 00499820 and 0049983F read signed X/Y pairs.
)

// reflectiveShieldThingNames_5AE838 follows the sprite slots for the nine facings.
var reflectiveShieldThingNames_5AE838 = [...]string{
	"ReflectiveShieldNW", "ReflectiveShieldN", "ReflectiveShieldNE",
	"ReflectiveShieldW", "", "ReflectiveShieldE",
	"ReflectiveShieldSW", "ReflectiveShieldS", "ReflectiveShieldSE",
}

func reflectiveShieldDrawableSlot_6FD950(facing int) **client.Drawable {
	return (**client.Drawable)(unsafe.Pointer(memmap.PtrPtr(0x5D4594, reflectiveShieldDrawableSlotsOffset_6FD950+4*uintptr(facing))))
}

// LoadReflectiveShieldDrawables_499360 allocates all facings before enabling
// them in slot order. GAME.EXE PE32 file offset 0x099360.
func LoadReflectiveShieldDrawables_499360() int {
	gameClient := GetClient()
	for facing, name := range reflectiveShieldThingNames_5AE838 {
		var shield *client.Drawable
		if name != "" {
			thingIndex := gameClient.Cli().Things.IndByID(name)
			shield = gameClient.NewDrawableForThing_45A240(thingIndex)
		}
		*reflectiveShieldDrawableSlot_6FD950(facing) = shield
	}
	for facing, name := range reflectiveShieldThingNames_5AE838 {
		if name == "" {
			continue
		}
		shield := *reflectiveShieldDrawableSlot_6FD950(facing)
		if shield == nil {
			return 0
		}
		shield.ObjFlags |= object.FlagEnabled
	}
	*memmap.PtrUint32(0x5D4594, lastBookRewardInputTickOffset_6FD974) = 0
	return 1
}

// releaseReflectiveShieldDrawables_499450 frees the directional resources in
// slot order and clears their pointers. GAME.EXE PE32 file offset 0x099450.
func releaseReflectiveShieldDrawables_499450() int32 {
	var result int32
	for facing := range reflectiveShieldThingNames_5AE838 {
		slot := reflectiveShieldDrawableSlot_6FD950(facing)
		result = 0
		if shield := *slot; shield != nil {
			result = int32(GetClient().FreeDrawable_45A4B0(shield))
		}
		*slot = nil
	}
	*memmap.PtrUint32(0x5D4594, lastBookRewardInputTickOffset_6FD974) = 0
	return result
}

func Nox_xxx_drawShield_499810(viewport *noxrender.Viewport, owner *client.Drawable) {
	DrawReflectiveShield_499810(viewport, owner)
}

// DrawReflectiveShield_499810 places the selected shield using the owner's
// signed elevation and facing offset. GAME.EXE PE32 file offset 0x099810.
func DrawReflectiveShield_499810(viewport *noxrender.Viewport, owner *client.Drawable) {
	facing := int(owner.AnimationDirection)
	if facing >= len(reflectiveShieldThingNames_5AE838) {
		return
	}
	shield := *reflectiveShieldDrawableSlot_6FD950(facing)
	if shield != nil {
		offsets := memmap.PtrT[[9][2]int32](0x587000, reflectiveShieldPositionOffsets_5AE7F0)
		offset := offsets[facing]
		worldPosition := owner.Pos()
		shield.SetPos(image.Pt(
			int(int32(worldPosition.X)+offset[0]),
			int(int32(worldPosition.Y)+offset[1]+int32(owner.Z())),
		))
		shield.CallDraw(viewport)
	}
}

func ReleaseReflectiveShieldDrawables_499450() {
	releaseReflectiveShieldDrawables_499450()
}
