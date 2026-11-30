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

var transientRays struct {
	drawables [transientRayCapacity]*client.Drawable
	count     int
}

func addTransientRay(dr *client.Drawable) bool {
	if dr == nil || transientRays.count >= len(transientRays.drawables) {
		return false
	}
	transientRays.drawables[transientRays.count] = dr
	transientRays.count++
	*memmap.PtrUint32(0x5D4594, 1304308) = uint32(transientRays.count)
	return true
}

func clientTransientRayCount49BDD0() int { return transientRays.count }

func ClientTransientRayContains(dr *client.Drawable) bool {
	return dr != nil && slices.Contains(transientRays.drawables[:transientRays.count], dr)
}

func clientTransientRayClear49BDD0() {
	clear(transientRays.drawables[:transientRays.count])
	transientRays.count = 0
	*memmap.PtrUint32(0x5D4594, 1304308) = 0
}

func Nox_xxx_spriteDeleteSomeList_49C4B0() {
	for i := range clientTransientRayCount49BDD0() {
		if dr := transientRays.drawables[i]; dr != nil {
			GetClient().Nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
		}
	}
	clientTransientRayClear49BDD0()
	legacyAddressableWords.dword_5d4594_1321800 = 0
}

func drawableEffectBytes(dr *client.Drawable) *[20]byte {
	return (*[20]byte)(unsafe.Pointer(&dr.Union))
}

func drawableRayPayload(dr *client.Drawable) *[13]byte {
	return (*[13]byte)(drawableEffectBytes(dr)[:13])
}

func setTransientRayPayload(dr *client.Drawable, endpoints *[8]byte) {
	ray := drawableRayPayload(dr)
	ray[0] = 0
	copy(ray[5:], endpoints[:])
}

func setOrbPayload(dr *client.Drawable, destination *[2]uint16, radius, fade, mode byte) {
	payload := drawableEffectBytes(dr)
	binary.LittleEndian.PutUint16(payload[:2], destination[0])
	binary.LittleEndian.PutUint16(payload[2:4], destination[1])
	payload[11], payload[12], payload[13], payload[14] = radius, fade, mode, mode
}

func addRouteOrb(typeID int32, points *[4]uint16, dx, dy int32, radius, mode byte) {
	pos := image.Pt(int(dx+int32(points[2])), int(dy+int32(points[3])))
	if dr := GetClient().Nox_xxx_spriteLoadAdd_45A360_drawable(int(typeID), pos); dr != nil {
		setOrbPayload(dr, (*[2]uint16)(points[:2]), radius, byte(commonRandomIntMinMax(3, 10)), mode)
		GetClient().Cli().Objs.List34Add(dr)
	}
}

func transientRayType(slot uintptr) uint32 {
	if slot == 1304328 {
		return uint32(legacyWords.dword_5d4594_1304328)
	}
	return memmap.Uint32(0x5D4594, slot)
}

func initTransientRayTypes() {
	if transientRayType(1304316) != 0 {
		return
	}
	for _, entry := range [...]struct {
		name string
		slot uintptr
	}{
		{"DynamicLightning", 1304316},
		{"DynamicChainLightning", 1304320},
		{"DynamicEnergyBolt", 1304324},
		{"GreenZap", 1304348},
		{"OrbRay", 1304328},
		{"PlasmaRay", 1304332},
		{"DrainManaOrb", 1304336},
		{"HealOrb", 1304340},
		{"CharmOrb", 1304344},
	} {
		value := uint32(GetClient().Cli().Things.IndByID(entry.name))
		if entry.slot == 1304328 {
			legacyWords.dword_5d4594_1304328 = legacyUint32(value)
		} else {
			*memmap.PtrUint32(0x5D4594, entry.slot) = value
		}
	}
}

func drawTransientRayOrb(typeSlot uintptr, endpoints *[4]uint16, radius byte) {
	if commonRandomIntMinMax(0, 100) >= 50 {
		return
	}
	dx := commonRandomIntMinMax(-20, 20)
	dy := commonRandomIntMinMax(-20, 20)
	addRouteOrb(int32(transientRayType(typeSlot)), endpoints, dx, dy, radius, 0)
}

func drawTransientRay49BDD0(packet *[9]byte) *client.Drawable {
	if transientRays.count >= len(transientRays.drawables) {
		return nil
	}
	initTransientRayTypes()
	var endpoints [4]uint16
	for i := range endpoints {
		endpoints[i] = binary.LittleEndian.Uint16(packet[1+2*i:])
	}
	x1, y1 := int32(endpoints[0]), int32(endpoints[1])
	x2, y2 := int32(endpoints[2]), int32(endpoints[3])
	x, y := x1+(x2-x1)/2, y1+(y2-y1)/2
	typeID := int32(transientRayType(1304328))
	switch netmsg.Op(packet[0]) {
	case netmsg.MSG_FX_PLASMA:
		typeID = int32(transientRayType(1304332))
	case netmsg.MSG_FX_LIGHTNING:
		typeID = int32(transientRayType(1304316))
	case netmsg.MSG_FX_ENERGY_BOLT:
		typeID = int32(transientRayType(1304324))
	case netmsg.MSG_FX_CHAIN_LIGHTNING_BOLT:
		typeID = int32(transientRayType(1304320))
	case netmsg.MSG_FX_DRAIN_MANA:
		drawTransientRayOrb(1304336, &endpoints, byte(commonRandomIntMinMax(6, 12)))
	case netmsg.MSG_FX_CHARM:
		radius := byte(commonRandomIntMinMax(6, 12))
		drawTransientRayOrb(1304344, &endpoints, radius)
		reversed := [4]uint16{endpoints[2], endpoints[3], endpoints[0], endpoints[1]}
		drawTransientRayOrb(1304344, &reversed, radius)
	case netmsg.MSG_FX_GREATER_HEAL:
		drawTransientRayOrb(1304340, &endpoints, byte(commonRandomIntMinMax(6, 12)))
	default:
		return nil
	}
	dr := GetClient().Nox_xxx_spriteLoadAdd_45A360_drawable(int(typeID), image.Pt(int(x), int(y)))
	if dr == nil {
		return nil
	}
	setTransientRayPayload(dr, (*[8]byte)(packet[1:]))
	if !addTransientRay(dr) {
		GetClient().Nox_xxx_spriteDeleteStatic_45A4E0_drawable(dr)
		return nil
	}
	return dr
}

func Nox_xxx_netDrawRays_49BDD0(data [9]byte) {
	drawTransientRay49BDD0(&data)
}
