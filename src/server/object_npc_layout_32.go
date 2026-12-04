//go:build 386

package server

import "unsafe"

var (
	_ = [1]struct{}{}[1316-unsafe.Sizeof(NPC{})]
	_ = [1]struct{}{}[32-unsafe.Offsetof(NPC{}.WeaponSlots)]
	_ = [1]struct{}{}[680-unsafe.Offsetof(NPC{}.ArmorSlots)]
	_ = [1]struct{}{}[1304-unsafe.Offsetof(NPC{}.WeaponEquipMask)]
	_ = [1]struct{}{}[1308-unsafe.Offsetof(NPC{}.ArmorEquipMask)]
	_ = [1]struct{}{}[1312-unsafe.Offsetof(NPC{}.PoisonFlag)]
)
