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
	transientRayCountOffset_712C88         = 0x712C88 - 0x5D4594
	dynamicLightningTypeOffset_712C90      = 0x712C90 - 0x5D4594
	dynamicChainLightningTypeOffset_712C94 = 0x712C94 - 0x5D4594
	dynamicEnergyBoltTypeOffset_712C98     = 0x712C98 - 0x5D4594
	orbRayTypeOffset_712C9C                = 0x712C9C - 0x5D4594
	plasmaRayTypeOffset_712CA0             = 0x712CA0 - 0x5D4594
	drainManaOrbTypeOffset_712CA4          = 0x712CA4 - 0x5D4594
	healOrbTypeOffset_712CA8               = 0x712CA8 - 0x5D4594
	charmOrbTypeOffset_712CAC              = 0x712CAC - 0x5D4594
	greenZapTypeOffset_712CB0              = 0x712CB0 - 0x5D4594
)

var transientRays struct {
	drawables_712988 [transientRayCapacity]*client.Drawable // GAME.EXE 0049C111 publishes each ray.
	count_712C88     int                                    // GAME.EXE 0049C119 advances the live count.
}

// appendTransientRay_49C10B records a successfully spawned ray before
// publishing the new count. GAME.EXE PE32 file offset 0x09C10B.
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

// ClientTransientRayContains is the transient-list check in GAME.EXE 0049C538
// at PE32 file offset 0x09C538.
func registeredRayContainsDrawable_49C520(drawable *client.Drawable) bool {
	if drawable == nil {
		return false
	}
	if GetClient != nil {
		if cli := GetClient(); cli != nil && cli.IsDurationRayDrawable(drawable) {
			return true
		}
	}
	return ClientTransientRayContains(drawable)
}

func ClientTransientRayContains(drawable *client.Drawable) bool {
	return drawable != nil && slices.Contains(transientRays.drawables_712988[:transientRays.count_712C88], drawable)
}

// clearTransientRayRegistry_49C4DB resets the native count and drops the Go
// references to the detached drawables. GAME.EXE PE32 file offset 0x09C4DB.
func clearTransientRayRegistry_49C4DB() {
	clear(transientRays.drawables_712988[:])
	transientRays.count_712C88 = 0
	*memmap.PtrUint32(0x5D4594, transientRayCountOffset_712C88) = 0
}

// ClearTransientRays_49C4B0 deletes rays in append order, then resets the
// transient and sentry ray counts. GAME.EXE PE32 file offset 0x09C4B0.
func ClearTransientRays_49C4B0() {
	for index := 0; index < transientRays.count_712C88; index++ {
		if ray := transientRays.drawables_712988[index]; ray != nil {
			GetClient().DeleteDrawable_45A4E0(ray)
		}
	}
	clearTransientRayRegistry_49C4DB()
	ClearSentryRays4C5050()
}

func drawableEffectBytes(dr *client.Drawable) *[20]byte {
	return (*[20]byte)(unsafe.Pointer(&dr.Union))
}

// setTransientRayPayload_49C0F3 sets coordinate mode and copies the two world
// endpoints. GAME.EXE PE32 file offset 0x09C0F3.
func setTransientRayPayload_49C0F3(drawable *client.Drawable, endpoints *[8]byte) {
	ray := drawable.UnionRay()
	ray.UsesNetCodes = 0
	copy(ray.SourceEndpoint[:], endpoints[:4])
	copy(ray.TargetEndpoint[:], endpoints[4:])
}

// initializeTravelingOrb_4994C3 stores the destination and movement speed
// before the radius roll. GAME.EXE PE32 file offset 0x0994C3.
func initializeTravelingOrb_4994C3(drawable *client.Drawable, destination *[2]uint16, travelSpeed byte) *client.DrawableUnionGlowOrb {
	orb := drawable.UnionGlowOrb()
	orb.DestinationXY = uint32(destination[0]) | uint32(destination[1])<<16
	orb.TravelSpeedWord = orb.TravelSpeedWord&0x00ffffff | uint32(travelSpeed)<<24
	return orb
}

// setTravelingOrbGlow_4994F5 stores the glow radius and both fade counters.
// GAME.EXE PE32 file offset 0x0994F5.
func setTravelingOrbGlow_4994F5(orb *client.DrawableUnionGlowOrb, glowRadius, fadeInterval byte) {
	orb.RadiusAndFade = orb.RadiusAndFade&0xff000000 | uint32(glowRadius) |
		uint32(fadeInterval)<<8 | uint32(fadeInterval)<<16
}

type TravelingOrbRuntime struct {
	Spawn    func(int, image.Point) *client.Drawable
	Radius   func() byte
	Activate func(*client.Drawable)
}

// SpawnTravelingOrb_499490 creates an orb at the route's second point plus
// the signed jitter and sends it toward the first point. GAME.EXE file offset 0x099490.
func SpawnTravelingOrb_499490(typeID int, route *[4]uint16, offsetX, offsetY int32, travelSpeed, fadeInterval byte, runtime TravelingOrbRuntime) {
	spawnTravelingOrbFromRoute_499490(typeID, func(index int) uint16 {
		return route[index]
	}, offsetX, offsetY, travelSpeed, fadeInterval, runtime)
}

// SpawnTravelingOrbFromPackedRoute_499490 reads the coordinates from their
// unaligned little-endian representation in a ray packet.
func SpawnTravelingOrbFromPackedRoute_499490(typeID int, route *[8]byte, offsetX, offsetY int32, travelSpeed, fadeInterval byte, runtime TravelingOrbRuntime) {
	spawnTravelingOrbFromRoute_499490(typeID, func(index int) uint16 {
		return binary.LittleEndian.Uint16(route[2*index:])
	}, offsetX, offsetY, travelSpeed, fadeInterval, runtime)
}

func spawnTravelingOrbFromRoute_499490(typeID int, readCoordinate func(int) uint16, offsetX, offsetY int32, travelSpeed, fadeInterval byte, runtime TravelingOrbRuntime) {
	spawnPosition := image.Pt(int(offsetX+int32(readCoordinate(2))), int(offsetY+int32(readCoordinate(3))))
	if drawable := runtime.Spawn(typeID, spawnPosition); drawable != nil {
		destination := [2]uint16{readCoordinate(0), readCoordinate(1)}
		orb := initializeTravelingOrb_4994C3(drawable, &destination, travelSpeed)
		setTravelingOrbGlow_4994F5(orb, runtime.Radius(), fadeInterval)
		runtime.Activate(drawable)
	}
}

func spawnTravelingOrb_499490(typeID int32, route *[4]uint16, offsetX, offsetY int32, travelSpeed, fadeInterval byte) {
	SpawnTravelingOrb_499490(int(typeID), route, offsetX, offsetY, travelSpeed, fadeInterval, clientTravelingOrbRuntime())
}

func clientTravelingOrbRuntime() TravelingOrbRuntime {
	return TravelingOrbRuntime{
		Spawn:  GetClient().LoadAndLinkDrawable_45A360,
		Radius: func() byte { return byte(commonRandomIntMinMax(3, 10)) },
		Activate: func(drawable *client.Drawable) {
			GetClient().Cli().Objs.LinkEvictableDrawable_45A110(drawable)
		},
	}
}

func transientRayType(slot uintptr) uint32 {
	if slot == orbRayTypeOffset_712C9C {
		return uint32(legacyWords.orbRayType_712C9C)
	}
	return memmap.Uint32(0x5D4594, slot)
}

// loadTransientRayTypes_49BDE5 populates the cached thing indices in their
// original lookup order. GAME.EXE PE32 file offset 0x09BDE5.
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

// maybeSpawnRayEndpointOrb_49BF33 rolls the spawn chance and draws the Y
// offset before the X offset. GAME.EXE file offsets 0x09BF33, 0x09BF97,
// 0x09C010 and 0x09C08E.
func maybeSpawnRayEndpointOrb_49BF33(typeSlot uintptr, route *[8]byte, travelSpeed byte) {
	if commonRandomIntMinMax(0, 100) >= 50 {
		return
	}
	offsetY := commonRandomIntMinMax(-20, 20)
	offsetX := commonRandomIntMinMax(-20, 20)
	typeID := int(int32(transientRayType(typeSlot)))
	SpawnTravelingOrbFromPackedRoute_499490(typeID, route, offsetX, offsetY, travelSpeed, 0, clientTravelingOrbRuntime())
}

// spawnTransientRayFromPacket_49BDD0 decodes world endpoints and registers
// the ray for deletion on the next pass. GAME.EXE PE32 file offset 0x09BDD0.
func spawnTransientRayFromPacket_49BDD0(packet *[9]byte) *client.Drawable {
	if transientRays.count_712C88 >= len(transientRays.drawables_712988) {
		return nil
	}
	loadTransientRayTypes_49BDE5()
	route := (*[8]byte)(packet[1:])
	startX := int32(binary.LittleEndian.Uint16(route[0:2]))
	startY := int32(binary.LittleEndian.Uint16(route[2:4]))
	endX := int32(binary.LittleEndian.Uint16(route[4:6]))
	endY := int32(binary.LittleEndian.Uint16(route[6:8]))
	midpointX, midpointY := startX+(endX-startX)/2, startY+(endY-startY)/2
	var typeID int32
	opcode := netmsg.Op(packet[0])
	switch opcode {
	case netmsg.MSG_FX_PLASMA:
		typeID = int32(transientRayType(plasmaRayTypeOffset_712CA0))
	case netmsg.MSG_FX_LIGHTNING:
		typeID = int32(transientRayType(dynamicLightningTypeOffset_712C90))
	case netmsg.MSG_FX_ENERGY_BOLT:
		typeID = int32(transientRayType(dynamicEnergyBoltTypeOffset_712C98))
	case netmsg.MSG_FX_CHAIN_LIGHTNING_BOLT:
		typeID = int32(transientRayType(dynamicChainLightningTypeOffset_712C94))
	case netmsg.MSG_FX_DRAIN_MANA, netmsg.MSG_FX_CHARM, netmsg.MSG_FX_GREATER_HEAL:
		travelSpeed := byte(commonRandomIntMinMax(6, 12))
		typeID = int32(transientRayType(orbRayTypeOffset_712C9C))
		typeSlot := [...]uintptr{drainManaOrbTypeOffset_712CA4, charmOrbTypeOffset_712CAC, healOrbTypeOffset_712CA8}[opcode-netmsg.MSG_FX_DRAIN_MANA]
		maybeSpawnRayEndpointOrb_49BF33(typeSlot, route, travelSpeed)
		if opcode == netmsg.MSG_FX_CHARM {
			// 0049BF7F snapshots the reversed route after the first orb attempt.
			var reversed [8]byte
			copy(reversed[:4], route[4:])
			copy(reversed[4:], route[:4])
			maybeSpawnRayEndpointOrb_49BF33(typeSlot, &reversed, travelSpeed)
		}
	default:
		return nil
	}
	ray := GetClient().LoadAndLinkDrawable_45A360(int(typeID), image.Pt(int(midpointX), int(midpointY)))
	if ray == nil {
		return nil
	}
	setTransientRayPayload_49C0F3(ray, route)
	if !appendTransientRay_49C10B(ray) {
		GetClient().DeleteDrawable_45A4E0(ray)
		return nil
	}
	return ray
}

func SpawnTransientRayFromPacket_49BDD0(packet *[9]byte) {
	spawnTransientRayFromPacket_49BDD0(packet)
}
