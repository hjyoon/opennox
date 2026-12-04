//go:build 386

package server

import "unsafe"

var (
	_ = [1]struct{}{}[28-unsafe.Sizeof(ChakramUpdateData{})]
	_ = [1]struct{}{}[12-unsafe.Offsetof(ChakramUpdateData{}.LastHit)]
	_ = [1]struct{}{}[16-unsafe.Offsetof(ChakramUpdateData{}.OwnerPos)]
	_ = [1]struct{}{}[24-unsafe.Offsetof(ChakramUpdateData{}.ReturnState)]
	_ = [1]struct{}{}[32-unsafe.Sizeof(ChakramAttackData{})]
	_ = [1]struct{}{}[12-unsafe.Offsetof(ChakramAttackData{}.Owner)]
	_ = [1]struct{}{}[16-unsafe.Offsetof(ChakramAttackData{}.PosX)]
	_ = [1]struct{}{}[20-unsafe.Offsetof(ChakramAttackData{}.PosY)]
	_ = [1]struct{}{}[24-unsafe.Offsetof(ChakramAttackData{}.AllowOverlapTargets)]
	_ = [1]struct{}{}[28-unsafe.Offsetof(ChakramAttackData{}.Source)]
)
