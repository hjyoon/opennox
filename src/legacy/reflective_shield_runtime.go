package legacy

import (
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	reflectiveShieldDrawableSlotsOffset_6FD950 = 1217468 // GAME.EXE 00499375 stores the first shield.
	reflectiveShieldPositionOffsets_5AE7F0     = 161776  // Signed XY pairs read by 00499827–00499863.
)

var reflectiveShieldTypes = [...]string{
	"ReflectiveShieldNW", "ReflectiveShieldN", "ReflectiveShieldNE",
	"ReflectiveShieldW", "", "ReflectiveShieldE",
	"ReflectiveShieldSW", "ReflectiveShieldS", "ReflectiveShieldSE",
}

func shieldDrawableSlot(direction int) **client.Drawable {
	return (**client.Drawable)(unsafe.Pointer(memmap.PtrPtr(0x5D4594, reflectiveShieldDrawableSlotsOffset_6FD950+4*uintptr(direction))))
}

func LoadReflectiveShieldDrawables_499360() int {
	for direction, name := range reflectiveShieldTypes {
		var shield *client.Drawable
		if name != "" {
			cl := GetClient()
			shield = cl.NewDrawableForThing_45A240(int(int32(cl.Cli().Things.IndByID(name))))
			if shield == nil {
				return 0
			}
			shield.ObjFlags |= 0x1000000
		}
		*shieldDrawableSlot(direction) = shield
	}
	*memmap.PtrUint32(0x5D4594, lastBookRewardInputTickOffset_6FD974) = 0
	return 1
}

func releaseReflectiveShieldDrawables_499450() int32 {
	var result int32
	for direction := range reflectiveShieldTypes {
		slot := shieldDrawableSlot(direction)
		if shield := *slot; shield != nil {
			result = int32(GetClient().FreeDrawable_45A4B0(shield))
		}
		*slot = nil
	}
	*memmap.PtrUint32(0x5D4594, lastBookRewardInputTickOffset_6FD974) = 0
	return result
}

func Nox_xxx_drawShield_499810(view *noxrender.Viewport, d *client.Drawable) {
	direction := int(d.AnimationDirection)
	if direction >= len(reflectiveShieldTypes) {
		return
	}
	shield := *shieldDrawableSlot(direction)
	if shield != nil {
		offsets := memmap.PtrT[[9][2]int32](0x587000, reflectiveShieldPositionOffsets_5AE7F0)
		at := offsets[direction]
		shield.SetPos(d.Pos().Add(image.Pt(int(at[0]), int(d.Elevation)+int(at[1]))))
		shield.CallDraw(view)
	}
}

func ReleaseReflectiveShieldDrawables_499450() {
	releaseReflectiveShieldDrawables_499450()
}
