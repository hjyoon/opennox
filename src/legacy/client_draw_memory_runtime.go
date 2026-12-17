package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
)

// freeDirectionalFrames_44C780 releases the eight owned facing arrays in order.
func freeDirectionalFrames_44C780(frames *[9]*noxrender.ImageHandle) {
	for direction, images := range frames {
		if direction == 4 || images == nil {
			continue
		}
		freeDrawMemory(unsafe.Pointer(images))
	}
}

func freePlayerEquipmentLayer(animation *client.PlayerEquipAnimation) {
	if animation == nil {
		return
	}
	freeDirectionalFrames_44C780(&animation.Frames)
	freeDrawMemory(unsafe.Pointer(animation))
}

// freePlayerEquipmentFrames_44C7B0 visits the equipment records owned by each
// player animation. The embedded Base vector supplies their timing.
func freePlayerEquipmentFrames_44C7B0(data *client.PlayerDrawData) {
	for i := range data.Anim {
		animation := &data.Anim[i]
		freePlayerEquipmentLayer(animation.Naked)
		for _, equipment := range animation.Armor {
			freePlayerEquipmentLayer(equipment)
		}
		for _, equipment := range animation.Weapon {
			freePlayerEquipmentLayer(equipment)
		}
	}
}

// FreeDrawDataByKind_44C650 releases the data owned by a DRAW registration.
func FreeDrawDataByKind_44C650(pointer unsafe.Pointer, kind int) {
	if pointer == nil {
		return
	}
	switch int32(kind) {
	case client.DrawDataImageList:
		data := (*randomDrawRecord)(pointer)
		freeDrawMemory(unsafe.Pointer(data.images))
	case client.DrawDataAnimated:
		data := (*animatedDrawRecord)(pointer)
		freeDrawMemory(unsafe.Pointer(data.images))
	case client.DrawDataConditional:
		data := (*conditionalDrawRecord)(pointer)
		for _, images := range data.images {
			freeDrawMemory(unsafe.Pointer(images))
		}
	case client.DrawDataVector:
		data := (*client.AnimationVector)(pointer)
		freeDirectionalFrames_44C780(&data.Frames)
	case client.DrawDataPlayer:
		freePlayerEquipmentFrames_44C7B0((*client.PlayerDrawData)(pointer))
	case client.DrawDataMonster:
		data := (*client.MonsterDrawData)(pointer)
		for i := range data.Anim {
			freeDirectionalFrames_44C780(&data.Anim[i].Frames)
		}
	case client.DrawDataAnimationState:
		data := (*client.AnimationStateDrawData)(pointer)
		for i := range data.Anim {
			freeDirectionalFrames_44C780(&data.Anim[i].Frames)
		}
	}
	freeDrawMemory(pointer)
}
