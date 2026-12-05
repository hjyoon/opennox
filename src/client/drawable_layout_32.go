//go:build 386

package client

import "unsafe"

var (
	_ = [1]struct{}{}[104-unsafe.Offsetof(Drawable{}.Elevation)]
	_ = [1]struct{}{}[106-unsafe.Offsetof(Drawable{}.SpriteZOffset)]
	_ = [1]struct{}{}[296-unsafe.Offsetof(Drawable{}.VerticalSpeed)]

	_ = [1]struct{}{}[20-unsafe.Sizeof(DrawableUnion{})]
	_ = [1]struct{}{}[4-unsafe.Alignof(DrawableUnion{})]
	_ = [1]struct{}{}[unsafe.Sizeof(DrawableUnionMonster{})-unsafe.Sizeof(DrawableUnion{})]
	_ = [1]struct{}{}[unsafe.Sizeof(DrawableUnionItem{})-unsafe.Sizeof(DrawableUnion{})]
	_ = [1]struct{}{}[unsafe.Sizeof(DrawableUnionEffect{})-unsafe.Sizeof(DrawableUnion{})]
	_ = [unsafe.Sizeof(DrawableUnion{}) - unsafe.Sizeof(DrawableUnionSummon{})]byte{}
	_ = [1]struct{}{}[unsafe.Sizeof(DrawableUnionDoor{})-unsafe.Sizeof(DrawableUnion{})]

	_ = [1]struct{}{}[48-unsafe.Sizeof(AnimationVector{})]
	_ = [1]struct{}{}[148-unsafe.Sizeof(AnimationStateDrawData{})]
	_ = [1]struct{}{}[772-unsafe.Sizeof(MonsterDrawData{})]
	_ = [1]struct{}{}[40-unsafe.Sizeof(PlayerEquipAnimation{})]
	_ = [1]struct{}{}[264-unsafe.Sizeof(PlayerAnimation{})]
	_ = [1]struct{}{}[14524-unsafe.Sizeof(PlayerDrawData{})]
)
