package opennox

import (
	"encoding/binary"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/legacy"
)

type objectOutOfSightState48EA70 struct {
	WireCode uint16 // The high bit selects static drawables.
}

type objectOutOfSightHooks48EA70 struct {
	connected       func() bool
	firstDrawable   func() *client.Drawable
	localDrawable   func() *client.Drawable
	deactivate      func(*client.Drawable)
	deleteDrawable  func(*client.Drawable)
	animateDrawFunc unsafe.Pointer
	animationKind   func(unsafe.Pointer) uint32
}

type objectInShadowsHooks48EA70 struct {
	connected        func() bool
	firstDrawable    func() *client.Drawable
	localDrawable    func() *client.Drawable
	sightFadeEnabled func() bool
	tickRate         func() uint32
	scheduleExpiry   func(*client.Drawable, int)
	deactivate       func(*client.Drawable)
	deleteDrawable   func(*client.Drawable)
	animateDrawFunc  unsafe.Pointer
	animationKind    func(unsafe.Pointer) uint32
}

func decodeObjectOutOfSightState48EA70(data []byte) (objectOutOfSightState48EA70, bool) {
	if len(data) < 3 {
		return objectOutOfSightState48EA70{}, false
	}
	return objectOutOfSightState48EA70{WireCode: binary.LittleEndian.Uint16(data[1:3])}, true
}

// findObjectOutOfSightDrawable48EA70 follows the static and dynamic lookups
// called by GAME.EXE at 0048F86D and 0048F874. The wire code carries both the
// namespace bit and the drawable ID.
func findObjectOutOfSightDrawable48EA70(first *client.Drawable, wireCode uint16) *client.Drawable {
	wantStatic := nox_xxx_netTestHighBit_578B70(wireCode)
	wantID := uint32(nox_xxx_netClearHighBit_578B30(wireCode))
	for drawable := first; drawable != nil; drawable = drawable.NextDrawable {
		isStatic := drawable.Class().HasAny(object.ClassClientPersist | object.ClassImmobile)
		if isStatic == wantStatic && drawable.NetCode32 == wantID {
			return drawable
		}
	}
	return nil
}

// hasSelfRemovingAnimation48EA70 recognizes the ONE_SHOT_REMOVE protection
// tested by GAME.EXE at 0048F8DD. The native packet adapter supplies the
// compiler-aligned reader, and the PE32 fixtures use the original +0x0C kind.
func hasSelfRemovingAnimation48EA70(drawable *client.Drawable, animateDraw unsafe.Pointer, readKind func(unsafe.Pointer) uint32) bool {
	if drawable == nil || drawable.DrawFuncPtr != animateDraw || drawable.DrawData == nil {
		return false
	}
	if readKind == nil {
		return *(*uint32)(unsafe.Add(drawable.DrawData, 0x0C)) == uint32(things.AnimationOneShotRemove)
	}
	return readKind(drawable.DrawData) == uint32(things.AnimationOneShotRemove)
}

func handleObjectOutOfSightNative48EA70(data []byte, hooks objectOutOfSightHooks48EA70) int {
	state, ok := decodeObjectOutOfSightState48EA70(data)
	if !ok {
		return -1
	}
	if !hooks.connected() {
		return 3
	}
	dr := findObjectOutOfSightDrawable48EA70(hooks.firstDrawable(), state.WireCode)
	if dr == nil || hasSelfRemovingAnimation48EA70(dr, hooks.animateDrawFunc, hooks.animationKind) {
		return 3
	}
	if dr == hooks.localDrawable() {
		return 3
	}
	if nox_xxx_netTestHighBit_578B70(state.WireCode) {
		hooks.deactivate(dr)
	} else {
		hooks.deleteDrawable(dr)
	}
	return 3
}

func handleObjectInShadowsNative48EA70(data []byte, hooks objectInShadowsHooks48EA70) int {
	state, ok := decodeObjectOutOfSightState48EA70(data)
	if !ok {
		return -1
	}
	if !hooks.connected() {
		return 3
	}
	dr := findObjectOutOfSightDrawable48EA70(hooks.firstDrawable(), state.WireCode)
	if dr == nil {
		return 3
	}

	// GAME.EXE 0048F88B through 0048F897 marks the drawable out of sight before
	// selecting either timed expiry at 0048F8BA or immediate removal.
	dr.PreviouslyVisible = 1
	dr.FadingFromSight = 1
	dr.HiddenByServer = 1

	if hooks.sightFadeEnabled() {
		if dr != hooks.localDrawable() {
			hooks.scheduleExpiry(dr, int(hooks.tickRate()))
		}
		return 3
	}
	if hasSelfRemovingAnimation48EA70(dr, hooks.animateDrawFunc, hooks.animationKind) || dr == hooks.localDrawable() {
		return 3
	}
	if nox_xxx_netTestHighBit_578B70(state.WireCode) {
		hooks.deactivate(dr)
	} else {
		hooks.deleteDrawable(dr)
	}
	return 3
}

func (c *Client) handleObjectOutOfSightPacketNative48EA70(data []byte) int {
	return handleObjectOutOfSightNative48EA70(data, objectOutOfSightHooks48EA70{
		connected:       nox_client_isConnected,
		firstDrawable:   c.Objs.FirstDrawable_45A060,
		localDrawable:   c.ClientPlayerUnit,
		deactivate:      c.DeactivateDrawable_45A9A0,
		deleteDrawable:  c.DeleteDrawable_45A4E0,
		animateDrawFunc: legacy.Get_nox_thing_animate_draw(),
		animationKind:   animateDrawKindNative48EA70,
	})
}

func (c *Client) handleObjectInShadowsPacketNative48EA70(data []byte) int {
	return handleObjectInShadowsNative48EA70(data, objectInShadowsHooks48EA70{
		connected:        nox_client_isConnected,
		firstDrawable:    c.Objs.FirstDrawable_45A060,
		localDrawable:    c.ClientPlayerUnit,
		sightFadeEnabled: func() bool { return legacy.FadeObjects_59ABC4() != 0 },
		tickRate:         c.Server.TickRate,
		scheduleExpiry:   c.Objs.ScheduleDrawableExpiry_49B950,
		deactivate:       c.DeactivateDrawable_45A9A0,
		deleteDrawable:   c.DeleteDrawable_45A4E0,
		animateDrawFunc:  legacy.Get_nox_thing_animate_draw(),
		animationKind:    animateDrawKindNative48EA70,
	})
}
