package legacy

import (
	"image"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/ntype"
)

// reflectiveShieldThingNames_5AE838 follows the sprite slots for the nine facings.
var reflectiveShieldThingNames_5AE838 = [...]string{
	"ReflectiveShieldNW", "ReflectiveShieldN", "ReflectiveShieldNE",
	"ReflectiveShieldW", "", "ReflectiveShieldE",
	"ReflectiveShieldSW", "ReflectiveShieldS", "ReflectiveShieldSE",
}

// GAME.EXE 00499820 and 0049983F read these signed X/Y pairs by facing.
var reflectiveShieldPositionOffsets_5AE7F0 = [len(reflectiveShieldThingNames_5AE838)]ntype.Point32{
	{X: -18, Y: -18}, {Y: -18}, {X: 18, Y: -18},
	{X: -18}, {}, {X: 18},
	{X: -18, Y: 18}, {Y: 18}, {X: 18, Y: 18},
}

var reflectiveShieldDrawables_6FD950 [len(reflectiveShieldThingNames_5AE838)]*client.Drawable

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
		reflectiveShieldDrawables_6FD950[facing] = shield
	}
	for facing, name := range reflectiveShieldThingNames_5AE838 {
		if name == "" {
			continue
		}
		shield := reflectiveShieldDrawables_6FD950[facing]
		if shield == nil {
			return 0
		}
		shield.ObjFlags |= object.FlagEnabled
	}
	lastBookRewardInputTick_6FD974 = 0
	return 1
}

// releaseReflectiveShieldDrawables_499450 frees the directional resources in
// slot order and clears their pointers. GAME.EXE PE32 file offset 0x099450.
func releaseReflectiveShieldDrawables_499450() int32 {
	var result int32
	for facing := range reflectiveShieldDrawables_6FD950 {
		result = 0
		if shield := reflectiveShieldDrawables_6FD950[facing]; shield != nil {
			result = int32(GetClient().FreeDrawable_45A4B0(shield))
		}
		reflectiveShieldDrawables_6FD950[facing] = nil
	}
	lastBookRewardInputTick_6FD974 = 0
	return result
}

func Nox_xxx_drawShield_499810(viewport *noxrender.Viewport, owner *client.Drawable) {
	DrawReflectiveShield_499810(viewport, owner)
}

// DrawReflectiveShield_499810 places the selected shield using the owner's
// signed elevation and facing offset. GAME.EXE PE32 file offset 0x099810.
func DrawReflectiveShield_499810(viewport *noxrender.Viewport, owner *client.Drawable) {
	facing := int(owner.AnimationDirection)
	if facing >= len(reflectiveShieldDrawables_6FD950) {
		return
	}
	shield := reflectiveShieldDrawables_6FD950[facing]
	if shield != nil {
		offset := reflectiveShieldPositionOffsets_5AE7F0[facing]
		worldPosition := owner.Pos()
		shield.SetPos(image.Pt(
			int(int32(worldPosition.X)+offset.X),
			int(int32(worldPosition.Y)+offset.Y+int32(owner.Z())),
		))
		shield.CallDraw(viewport)
	}
}

func ReleaseReflectiveShieldDrawables_499450() {
	releaseReflectiveShieldDrawables_499450()
}
