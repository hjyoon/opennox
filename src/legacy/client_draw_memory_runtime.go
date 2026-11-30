package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

func freeLegacyVectorFrames(frames *[9]*noxrender.ImageHandle) {
	for direction, images := range frames {
		if direction == 4 || images == nil {
			continue
		}
		freeDrawMemory(unsafe.Pointer(images))
		frames[direction] = nil
	}
}

func freeLegacyEquipmentFrames(animation *client.PlayerEquipAnimation) {
	if animation == nil {
		return
	}
	freeLegacyVectorFrames(&animation.Frames)
	freeDrawMemory(unsafe.Pointer(animation))
}

func freeLegacyPlayerDrawFrames(data *client.PlayerDrawData) {
	for i := range data.Anim {
		animation := &data.Anim[i]
		freeLegacyVectorFrames(&animation.Base.Frames)
		freeLegacyEquipmentFrames(animation.Naked)
		for _, equipment := range animation.Armor {
			freeLegacyEquipmentFrames(equipment)
		}
		for _, equipment := range animation.Weapon {
			freeLegacyEquipmentFrames(equipment)
		}
	}
}

func Nox_xxx_draw_44C650_free_kind(pointer unsafe.Pointer, kind int) {
	if pointer == nil {
		return
	}
	switch int32(kind) {
	case 2:
		data := (*randomDrawRecord)(pointer)
		freeDrawMemory(unsafe.Pointer(data.images))
	case 3:
		data := (*animatedDrawRecord)(pointer)
		freeDrawMemory(unsafe.Pointer(data.images))
	case 4:
		data := (*conditionalDrawRecord)(pointer)
		for _, images := range data.images {
			freeDrawMemory(unsafe.Pointer(images))
		}
	case 5:
		data := (*client.AnimationVector)(pointer)
		freeLegacyVectorFrames(&data.Frames)
	case 6:
		freeLegacyPlayerDrawFrames((*client.PlayerDrawData)(pointer))
	case 7:
		data := (*client.MonsterDrawData)(pointer)
		for i := range data.Anim {
			freeLegacyVectorFrames(&data.Anim[i].Frames)
		}
	case 8:
		data := (*client.AnimationStateDrawData)(pointer)
		for i := range data.Anim {
			freeLegacyVectorFrames(&data.Anim[i].Frames)
		}
	}
	freeDrawMemory(pointer)
}
