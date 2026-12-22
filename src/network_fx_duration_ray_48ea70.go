package opennox

import (
	"encoding/binary"

	"github.com/opennox/opennox/v1/client"
)

// clientDurationRay48EA70 is a slot in the duration ray list at 0x712B08.
// Go also keeps the start packet's kind and endpoint codes for matching stops.
type clientDurationRay48EA70 struct {
	drawable       *client.Drawable
	source, target uint16
	kind           byte
}

const (
	durationRayStopKindOffset  = 7
	durationRayGreaterHealKind = 6
)

type durationRayHooks48EA70 struct {
	connected func() bool
	start     func(*[7]byte) *client.Drawable
	remove    func(*client.Drawable)
}

// durationRayContainsDrawable_49C525 scans the slots for a drawable by
// identity. GAME.EXE PE32 file offset 0x09C525.
func durationRayContainsDrawable_49C525(slots *[96]clientDurationRay48EA70, drawable *client.Drawable) bool {
	if drawable == nil {
		return false
	}
	for i := range slots {
		if slots[i].drawable == drawable {
			return true
		}
	}
	return false
}

func (c *Client) IsDurationRayDrawable(drawable *client.Drawable) bool {
	return c != nil && durationRayContainsDrawable_49C525(&c.durationRays_712B08, drawable)
}

// setDurationRayPayload_49C342 stores the endpoint codes and the spell's
// level or direction in the packed ray view. GAME.EXE file offset 0x09C342.
func setDurationRayPayload_49C342(drawable *client.Drawable, effectParameter byte, source, target uint16) {
	ray := drawable.UnionRay()
	ray.UsesNetCodes = 1
	binary.LittleEndian.PutUint32(ray.SourceEndpoint[:], uint32(source))
	binary.LittleEndian.PutUint32(ray.TargetEndpoint[:], uint32(target))
	binary.LittleEndian.PutUint32(ray.EffectParameter[:], uint32(effectParameter))
}

// handleDurationRayNative48EA70 dispatches the seven start and seven stop
// selectors from GAME.EXE at PE32 file offset 0x093A20.
func handleDurationRayNative48EA70(data []byte, slots *[96]clientDurationRay48EA70, hooks durationRayHooks48EA70) int {
	if len(data) < 7 {
		return -1
	}
	kind := data[1]
	if kind < 1 || kind > 2*durationRayStopKindOffset {
		return -1
	}
	if !hooks.connected() {
		return 7
	}
	if kind <= durationRayStopKindOffset {
		hooks.start((*[7]byte)(data))
		return 7
	}
	source := binary.LittleEndian.Uint16(data[3:])
	target := binary.LittleEndian.Uint16(data[5:])
	spellKind := kind - durationRayStopKindOffset
	// The ordinary GAME.EXE stop senders at 004FEF90 reverse the start
	// codes. Greater Heal sends target then caster for both start and stop.
	reverseFirst := spellKind != durationRayGreaterHealKind
	for _, reversed := range [...]bool{reverseFirst, !reverseFirst} {
		startSource, startTarget := source, target
		if reversed {
			startSource, startTarget = target, source
		}
		for i := range slots {
			slot := &slots[i]
			if slot.drawable != nil && slot.kind == spellKind && slot.source == startSource && slot.target == startTarget {
				hooks.remove(slot.drawable)
				*slot = clientDurationRay48EA70{}
				return 7
			}
		}
	}
	return 7
}

func (c *Client) handleDurationRayPacketNative48EA70(data []byte) int {
	return handleDurationRayNative48EA70(data, &c.durationRays_712B08, durationRayHooks48EA70{
		connected: nox_client_isConnected,
		start:     c.AddDurationRay_49C160,
		remove:    c.DeleteDrawable_45A4E0,
	})
}
