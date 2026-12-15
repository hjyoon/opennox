package legacy

import (
	"encoding/binary"
	"image"

	"github.com/opennox/opennox/v1/common/memmap"
)

const (
	questGreenZapTypeOffset_6F989C   = 0x6F989C - 0x5D4594
	questGreenSparkTypeOffset_6F98A0 = 0x6F98A0 - 0x5D4594
	questFireBoomTypeOffset_6F98A4   = 0x6F98A4 - 0x5D4594

	questGreenZapDrawablePhase     = 0 // PE32 drawable +0x1B0, written at 00493DA8.
	questGreenZapDrawableLifetime  = 1 // PE32 drawable +0x1B1, written at 00493DC8.
	questGreenZapDrawableEndpoints = 5 // PE32 drawable +0x1B5, written at 00493DB1 and 00493DBC.
)

// clientQuestGreenZap_493D68 handles Quest subtype 16 at PE32 file offset 0x093D68.
func clientQuestGreenZap_493D68(packet []byte) {
	typeSlot := memmap.PtrUint32(0x5D4594, questGreenZapTypeOffset_6F989C)
	if *typeSlot == 0 {
		*typeSlot = uint32(GetClient().Cli().Things.IndByID("GreenZap"))
	}
	if !Nox_client_isConnected() {
		return
	}
	typeID := *typeSlot // 00493D8C reloads the cached type after checking the connection.
	x := binary.LittleEndian.Uint16(packet[6:8])
	y := binary.LittleEndian.Uint16(packet[8:10])
	drawable := GetClient().LoadAndLinkDrawable_45A360(int(typeID), image.Pt(int(x), int(y)))
	if drawable == nil {
		return
	}
	payload := drawableEffectBytes(drawable)
	payload[questGreenZapDrawablePhase] = 0
	copy(payload[questGreenZapDrawableEndpoints:], packet[2:10])
	lifetime := packet[10:12]
	binary.LittleEndian.PutUint32(payload[questGreenZapDrawableLifetime:], uint32(binary.LittleEndian.Uint16(lifetime)))
	GetClient().Cli().Objs.ScheduleDrawableExpiry_49B950(drawable, int(binary.LittleEndian.Uint16(lifetime)))
}

func questFireBurstOrigin(packet []byte) image.Point {
	x := int16(binary.LittleEndian.Uint16(packet[2:4]))
	y := int16(binary.LittleEndian.Uint16(packet[4:6]))
	return image.Pt(int(x), int(y))
}

// clientQuestFireBurst_493E8A handles Quest subtype 25 at PE32 file offset 0x093E8A.
func clientQuestFireBurst_493E8A(packet []byte) {
	sparkType := memmap.PtrInt32(0x5D4594, questGreenSparkTypeOffset_6F98A0)
	boomType := memmap.PtrInt32(0x5D4594, questFireBoomTypeOffset_6F98A4)
	if *sparkType == 0 {
		*sparkType = int32(GetClient().Cli().Things.IndByID("GreenSpark"))
		*boomType = int32(GetClient().Cli().Things.IndByID("FireBoom"))
	}
	boomOrigin := questFireBurstOrigin(packet)
	if drawable := GetClient().LoadAndLinkDrawable_45A360(int(*boomType), boomOrigin); drawable != nil {
		GetClient().Cli().Objs.LinkEvictableDrawable_45A110(drawable)
	}
	if Nox_client_isConnected() {
		// 00493EE3 reads the coordinates again after creating and linking FireBoom.
		spawnQuestBurstSparks(questFireBurstOrigin(packet), *sparkType, packet[6])
	}
}
