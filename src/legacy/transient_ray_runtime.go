package legacy

import (
	"encoding/binary"
	"image"
	"slices"
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
)

const transientRayCapacity = 96

// Offsets in the original 0x5D4594 region.
const (
	transientRayCountOffset_712C88         = 1304308
	dynamicLightningTypeOffset_712C90      = 1304316
	dynamicChainLightningTypeOffset_712C94 = 1304320
	dynamicEnergyBoltTypeOffset_712C98     = 1304324
	orbRayTypeOffset_712C9C                = 1304328
	plasmaRayTypeOffset_712CA0             = 1304332
	drainManaOrbTypeOffset_712CA4          = 1304336
	healOrbTypeOffset_712CA8               = 1304340
	charmOrbTypeOffset_712CAC              = 1304344
	greenZapTypeOffset_712CB0              = 1304348
)

var transientRays struct {
	drawables_712988 [transientRayCapacity]*client.Drawable
	count_712C88     int
}

func appendTransientRay_49C10B(ray *client.Drawable) bool {
	if ray == nil || transientRays.count_712C88 >= len(transientRays.drawables_712988) {
		return false
	}
	transientRays.drawables_712988[transientRays.count_712C88] = ray
	transientRays.count_712C88++
	*memmap.PtrUint32(0x5D4594, transientRayCountOffset_712C88) = uint32(transientRays.count_712C88)
	return true
}

func transientRayCount_712C88() int { return transientRays.count_712C88 }

func ClientTransientRayContains(dr *client.Drawable) bool {
	return dr != nil && slices.Contains(transientRays.drawables_712988[:transientRays.count_712C88], dr)
}

func clearTransientRayRegistry_49C4DB() {
	clear(transientRays.drawables_712988[:transientRays.count_712C88])
	transientRays.count_712C88 = 0
	*memmap.PtrUint32(0x5D4594, transientRayCountOffset_712C88) = 0
}

func ClearTransientRays_49C4B0() {
	for i := range transientRayCount_712C88() {
		if dr := transientRays.drawables_712988[i]; dr != nil {
			GetClient().DeleteDrawable_45A4E0(dr)
		}
	}
	clearTransientRayRegistry_49C4DB()
	legacyAddressableWords.sentryRayCount_7170DC = 0
}

func drawableEffectBytes(dr *client.Drawable) *[20]byte {
	return (*[20]byte)(unsafe.Pointer(&dr.Union))
}

// The ray view starts at Drawable PE32 offset 0x1B0.
// The mode byte is followed by four effect-specific bytes and the two packed endpoints.
func drawableRayPayload(dr *client.Drawable) *[13]byte {
	return (*[13]byte)(drawableEffectBytes(dr)[:13])
}

func setTransientRayPayload(dr *client.Drawable, endpoints *[8]byte) {
	ray := drawableRayPayload(dr)
	ray[0] = 0
	copy(ray[5:], endpoints[:])
}

func setOrbPayload(dr *client.Drawable, destination *[2]uint16, travelSpeed, glowRadius, fadeInterval byte) {
	payload := drawableEffectBytes(dr)
	binary.LittleEndian.PutUint16(payload[:2], destination[0])
	binary.LittleEndian.PutUint16(payload[2:4], destination[1])
	// GAME.EXE 004994EA through 00499506 set speed, radius, and the fade timers.
	payload[11], payload[12], payload[13], payload[14] = travelSpeed, glowRadius, fadeInterval, fadeInterval
}

func addRouteOrb(typeID int32, points *[4]uint16, dx, dy int32, travelSpeed, fadeInterval byte) {
	pos := image.Pt(int(dx+int32(points[2])), int(dy+int32(points[3])))
	if dr := GetClient().LoadAndLinkDrawable_45A360(int(typeID), pos); dr != nil {
		setOrbPayload(dr, (*[2]uint16)(points[:2]), travelSpeed, byte(commonRandomIntMinMax(3, 10)), fadeInterval)
		GetClient().Cli().Objs.LinkEvictableDrawable_45A110(dr)
	}
}

func transientRayType(slot uintptr) uint32 {
	if slot == orbRayTypeOffset_712C9C {
		return uint32(legacyWords.orbRayType_712C9C)
	}
	return memmap.Uint32(0x5D4594, slot)
}

func loadTransientRayTypes_49BDE5() {
	if transientRayType(dynamicLightningTypeOffset_712C90) != 0 {
		return
	}
	for _, entry := range [...]struct {
		name string
		slot uintptr
	}{
		{"DynamicLightning", dynamicLightningTypeOffset_712C90},
		{"DynamicChainLightning", dynamicChainLightningTypeOffset_712C94},
		{"DynamicEnergyBolt", dynamicEnergyBoltTypeOffset_712C98},
		{"GreenZap", greenZapTypeOffset_712CB0},
		{"OrbRay", orbRayTypeOffset_712C9C},
		{"PlasmaRay", plasmaRayTypeOffset_712CA0},
		{"DrainManaOrb", drainManaOrbTypeOffset_712CA4},
		{"HealOrb", healOrbTypeOffset_712CA8},
		{"CharmOrb", charmOrbTypeOffset_712CAC},
	} {
		value := uint32(GetClient().Cli().Things.IndByID(entry.name))
		if entry.slot == orbRayTypeOffset_712C9C {
			legacyWords.orbRayType_712C9C = legacyUint32(value)
		} else {
			*memmap.PtrUint32(0x5D4594, entry.slot) = value
		}
	}
}

func maybeSpawnRayEndpointOrb(typeSlot uintptr, endpoints *[4]uint16, travelSpeed byte) {
	if commonRandomIntMinMax(0, 100) >= 50 {
		return
	}
	dx := commonRandomIntMinMax(-20, 20)
	dy := commonRandomIntMinMax(-20, 20)
	addRouteOrb(int32(transientRayType(typeSlot)), endpoints, dx, dy, travelSpeed, 0)
}

func spawnTransientRayFromPacket_49BDD0(packet *[9]byte) *client.Drawable {
	if transientRays.count_712C88 >= len(transientRays.drawables_712988) {
		return nil
	}
	loadTransientRayTypes_49BDE5()
	var endpoints [4]uint16
	for i := range endpoints {
		endpoints[i] = binary.LittleEndian.Uint16(packet[1+2*i:])
	}
	startX, startY := int32(endpoints[0]), int32(endpoints[1])
	endX, endY := int32(endpoints[2]), int32(endpoints[3])
	midpointX, midpointY := startX+(endX-startX)/2, startY+(endY-startY)/2
	typeID := int32(transientRayType(orbRayTypeOffset_712C9C))
	switch netmsg.Op(packet[0]) {
	case netmsg.MSG_FX_PLASMA:
		typeID = int32(transientRayType(plasmaRayTypeOffset_712CA0))
	case netmsg.MSG_FX_LIGHTNING:
		typeID = int32(transientRayType(dynamicLightningTypeOffset_712C90))
	case netmsg.MSG_FX_ENERGY_BOLT:
		typeID = int32(transientRayType(dynamicEnergyBoltTypeOffset_712C98))
	case netmsg.MSG_FX_CHAIN_LIGHTNING_BOLT:
		typeID = int32(transientRayType(dynamicChainLightningTypeOffset_712C94))
	case netmsg.MSG_FX_DRAIN_MANA:
		maybeSpawnRayEndpointOrb(drainManaOrbTypeOffset_712CA4, &endpoints, byte(commonRandomIntMinMax(6, 12)))
	case netmsg.MSG_FX_CHARM:
		radius := byte(commonRandomIntMinMax(6, 12))
		maybeSpawnRayEndpointOrb(charmOrbTypeOffset_712CAC, &endpoints, radius)
		reversed := [4]uint16{endpoints[2], endpoints[3], endpoints[0], endpoints[1]}
		maybeSpawnRayEndpointOrb(charmOrbTypeOffset_712CAC, &reversed, radius)
	case netmsg.MSG_FX_GREATER_HEAL:
		maybeSpawnRayEndpointOrb(healOrbTypeOffset_712CA8, &endpoints, byte(commonRandomIntMinMax(6, 12)))
	default:
		return nil
	}
	dr := GetClient().LoadAndLinkDrawable_45A360(int(typeID), image.Pt(int(midpointX), int(midpointY)))
	if dr == nil {
		return nil
	}
	setTransientRayPayload(dr, (*[8]byte)(packet[1:]))
	if !appendTransientRay_49C10B(dr) {
		GetClient().DeleteDrawable_45A4E0(dr)
		return nil
	}
	return dr
}

func SpawnTransientRayFromPacket_49BDD0(packet [9]byte) {
	spawnTransientRayFromPacket_49BDD0(&packet)
}
