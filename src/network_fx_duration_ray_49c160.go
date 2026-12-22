package opennox

import (
	"encoding/binary"
	"image"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
)

const durationRayCountOffset_712C8C = 0x712C8C - 0x5D4594

// durationRayThingNames_5AF1F8 follows the lookup order of GAME.EXE's
// constructor cache at 0x712CB4. The first name has file offset 0x1AF1F8.
var durationRayThingNames_5AF1F8 = [...]string{
	"DynamicLightning", "DynamicChainLightning", "DynamicEnergyBolt", "OrbRay",
	"PlasmaRay", "DrainManaRay", "HealRay", "CharmRay",
	"DrainManaOrb", "HealOrb", "CharmOrb", "HarpoonRope",
}

// durationRayTypeBySelector_49C3BC maps start selectors 1 through 7 to
// positions in the constructor cache.
var durationRayTypeBySelector_49C3BC = [...]int{4, 7, 1, 2, 5, 6, 11}

type durationRayConstructor49C160 struct {
	lookupType func(string) int
	byCode     func(uint16) *client.Drawable
	spawn      func(int, image.Point) *client.Drawable
	discard    func(*client.Drawable)
}

// durationRayMidpoint_49C2AE averages the endpoints with signed PE32
// subtraction and division toward zero. GAME.EXE file offset 0x09C2AE.
func durationRayMidpoint_49C2AE(source, target image.Point) image.Point {
	sourceX, sourceY := int32(source.X), int32(source.Y)
	return image.Pt(int(sourceX+(int32(target.X)-sourceX)/2), int(sourceY+(int32(target.Y)-sourceY)/2))
}

// firstFreeDurationRaySlot_49C36E reads the 96 slots in address order.
// GAME.EXE PE32 file offset 0x09C36E.
func firstFreeDurationRaySlot_49C36E(slots *[96]clientDurationRay48EA70) *clientDurationRay48EA70 {
	for i := range slots {
		if slots[i].drawable == nil {
			return &slots[i]
		}
	}
	return nil
}

// createDurationRay_49C160 implements the original constructor entry,
// including the lookup cache and special selector 0x8c. GAME.EXE file offset 0x09C160.
func createDurationRay_49C160(packet *[7]byte, slots *[96]clientDurationRay48EA70, cachedThingTypes *[12]int, count int32,
	hooks durationRayConstructor49C160,
) *client.Drawable {
	if count >= int32(len(slots)) || firstFreeDurationRaySlot_49C36E(slots) == nil {
		return nil
	}
	if cachedThingTypes[0] == 0 {
		for i, name := range durationRayThingNames_5AF1F8 {
			cachedThingTypes[i] = hooks.lookupType(name)
		}
	}
	// 0049C236 saves both endpoint IDs. The target's static bit is read
	// after resolving the source.
	const staticCodeBit = 0x8000
	sourceID := binary.LittleEndian.Uint16(packet[3:5]) &^ staticCodeBit
	targetID := binary.LittleEndian.Uint16(packet[5:7]) &^ staticCodeBit
	from := hooks.byCode(sourceID | (binary.LittleEndian.Uint16(packet[3:5]) & staticCodeBit))
	to := hooks.byCode(targetID | (binary.LittleEndian.Uint16(packet[5:7]) & staticCodeBit))
	if from == nil || to == nil {
		return nil
	}
	kind := packet[1]
	var index int
	switch {
	case kind >= 1 && int(kind) <= len(durationRayTypeBySelector_49C3BC):
		index = durationRayTypeBySelector_49C3BC[kind-1]
	case kind == 0x8c:
		index = 0
	default:
		return nil
	}
	drawable := hooks.spawn(cachedThingTypes[index], durationRayMidpoint_49C2AE(from.Pos(), to.Pos()))
	if drawable == nil {
		return nil
	}
	// 0049C34B starts reading the live payload again after creation.
	source := binary.LittleEndian.Uint16(packet[3:5])
	target := binary.LittleEndian.Uint16(packet[5:7])
	setDurationRayPayload_49C342(drawable, packet[2], source, target)
	freeSlot := firstFreeDurationRaySlot_49C36E(slots)
	if freeSlot == nil {
		hooks.discard(drawable)
		return nil
	}
	*freeSlot = clientDurationRay48EA70{drawable: drawable, source: source, target: target, kind: kind}
	return drawable
}

func (c *Client) AddDurationRay_49C160(packet *[7]byte) *client.Drawable {
	if c == nil || c.Client == nil || packet == nil {
		return nil
	}
	count := memmap.Int32(0x5D4594, durationRayCountOffset_712C8C)
	return createDurationRay_49C160(packet, &c.durationRays_712B08, &c.durationRayTypes_712CB4, count, durationRayConstructor49C160{
		lookupType: c.Things.IndByID,
		byCode:     c.Objs.ByNetCode,
		spawn:      c.LoadAndLinkDrawable_45A360,
		discard:    c.DeleteDrawable_45A4E0,
	})
}

// removeDurationRay_49C450 deletes the first entry with matching stored
// endpoint codes, then releases its slot. GAME.EXE PE32 file offset 0x09C450.
func removeDurationRay_49C450(packet [7]byte, slots *[96]clientDurationRay48EA70, remove func(*client.Drawable)) {
	source := uint32(binary.LittleEndian.Uint16(packet[3:]))
	target := uint32(binary.LittleEndian.Uint16(packet[5:]))
	for i := range slots {
		slot := &slots[i]
		if slot.drawable == nil {
			continue
		}
		ray := slot.drawable.UnionRay()
		if binary.LittleEndian.Uint32(ray.SourceEndpoint[:]) == source && binary.LittleEndian.Uint32(ray.TargetEndpoint[:]) == target {
			remove(slot.drawable)
			*slot = clientDurationRay48EA70{}
			return
		}
	}
}

func (c *Client) RemoveLegacyDurationRay(packet [7]byte) {
	if c != nil {
		removeDurationRay_49C450(packet, &c.durationRays_712B08, c.DeleteDrawable_45A4E0)
	}
}

// clearDurationRays_49C4F0 deletes populated slots in address order and
// clears each slot after deletion. GAME.EXE PE32 file offset 0x09C4F0.
func clearDurationRays_49C4F0(slots *[96]clientDurationRay48EA70, remove func(*client.Drawable)) {
	for i := range slots {
		if drawable := slots[i].drawable; drawable != nil {
			remove(drawable)
			slots[i] = clientDurationRay48EA70{}
		}
	}
}

func (c *Client) ClearDurationRays() {
	if c != nil {
		clearDurationRays_49C4F0(&c.durationRays_712B08, c.DeleteDrawable_45A4E0)
	}
}
