package legacy

import (
	"encoding/binary"
	"image"

	"github.com/opennox/opennox/v1/common/memmap"
)

func clientQuestSpriteType(offset uintptr, name string) uint32 {
	slot := memmap.PtrUint32(0x5D4594, offset)
	if *slot == 0 {
		*slot = uint32(GetClient().Cli().Things.IndByID(name))
	}
	return *slot
}

func clientQuestGreenZap(data []byte) {
	typeID := clientQuestSpriteType(1200904, "GreenZap")
	if !Nox_client_isConnected() {
		return
	}
	x := binary.LittleEndian.Uint16(data[6:8])
	y := binary.LittleEndian.Uint16(data[8:10])
	drawable := GetClient().LoadAndLinkDrawable_45A360(int(typeID), image.Pt(int(x), int(y)))
	if drawable == nil {
		return
	}
	payload := drawableEffectBytes(drawable)
	payload[0] = 0
	duration := binary.LittleEndian.Uint16(data[10:12])
	binary.LittleEndian.PutUint32(payload[1:5], uint32(duration))
	copy(payload[5:13], data[2:10])
	GetClient().Cli().Objs.ScheduleDrawableExpiry_49B950(drawable, int(duration))
}

func clientQuestFireBurst(data []byte) {
	if memmap.Uint32(0x5D4594, 1200908) == 0 {
		*memmap.PtrUint32(0x5D4594, 1200908) = uint32(GetClient().Cli().Things.IndByID("GreenSpark"))
		*memmap.PtrUint32(0x5D4594, 1200912) = uint32(GetClient().Cli().Things.IndByID("FireBoom"))
	}
	x := int16(binary.LittleEndian.Uint16(data[2:4]))
	y := int16(binary.LittleEndian.Uint16(data[4:6]))
	pos := image.Pt(int(x), int(y))
	if drawable := GetClient().LoadAndLinkDrawable_45A360(int(memmap.Int32(0x5D4594, 1200912)), pos); drawable != nil {
		GetClient().Cli().Objs.LinkEvictableDrawable_45A110(drawable)
	}
	if Nox_client_isConnected() {
		spawnQuestBurstSparks(pos, memmap.Int32(0x5D4594, 1200908), data[6])
	}
}
