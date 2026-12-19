package legacy

import (
	"encoding/binary"
	"math"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

const (
	invLightXferCurrentVersion4F5AA0 = uint16(60)
	invLightXferPayloadSize4F5AA0    = client.DrawableLightXferSize
	invLightXferMapBuildMask_4F5AA0  = uint32(noxflags.GameMapEditor | noxflags.GameMapGeneration)
	invLightXferStaticMask4F5AA0     = uint32(0x20400000)
)

// Offsets in the saved light block, which starts at PE32 Drawable +0x88.
const (
	lightMapIntensityOffset          = 4   // +0x8C
	lightMapRadiusOffset             = 8   // +0x90
	lightMapFixedIntensityOffset     = 12  // +0x94
	lightMapDirectionOffset          = 28  // +0xA4
	lightMapSubtractLightOffset      = 36  // +0xAC
	lightMapAnimationFlagsOffset     = 40  // +0xB0
	lightMapColorKeyframesOffset     = 42  // +0xB2
	lightMapIntensityKeyframesOffset = 90  // +0xE2
	lightMapPenumbraKeyframesOffset  = 106 // +0xF2
	lightMapColorDelayOffset         = 122 // +0x102
	lightMapIntensityDelayOffset     = 124 // +0x104
	lightMapPenumbraDelayOffset      = 126 // +0x106
	lightMapTargetCodeOffset         = 128 // +0x108
	lightMapRotationStartOffset      = 132 // +0x10C, derived when loading a drawable
	lightMapRotationSpeedOffset      = 134 // +0x10E
	lightMapRotationEndOffset        = 136 // +0x110
	lightMapLegacyByteOffset         = 138 // +0x112, initialized to 0x80 before version 2
	lightMapKeyframeSlots            = 16
	legacyMapLightMaxIntensity       = 63
)

type drawableLightMapField struct {
	offset int
	size   int
}

// GAME.EXE 004F5AA0 and 004AC980 transfer these fields in this order.
var drawableLightBaseMapFields = [...]drawableLightMapField{
	{0, 4}, // Light flags.
	{lightMapIntensityOffset, 4},
	{lightMapRadiusOffset, 4},
	{lightMapFixedIntensityOffset, 4},
	{16, 12}, // Signed RGB channels.
	{lightMapDirectionOffset, 2},
	{30, 2}, // Penumbra.
	{32, 4}, // Radial or directional mode.
}

var drawableLightAnimationMapFields = [...]drawableLightMapField{
	{lightMapAnimationFlagsOffset, 2},
	{lightMapColorKeyframesOffset, 3 * lightMapKeyframeSlots},
	{lightMapIntensityKeyframesOffset, lightMapKeyframeSlots},
	{lightMapPenumbraKeyframesOffset, lightMapKeyframeSlots},
	{lightMapColorDelayOffset, 2},
	{lightMapIntensityDelayOffset, 2},
	{lightMapPenumbraDelayOffset, 2},
	{lightMapTargetCodeOffset, 4},
	{lightMapRotationSpeedOffset, 2},
	{lightMapRotationEndOffset, 2},
	{lightMapLegacyByteOffset, 1},
}

func resetLegacyDrawableLightAnimation(light *[invLightXferPayloadSize4F5AA0]byte) {
	clear(light[lightMapAnimationFlagsOffset:lightMapColorKeyframesOffset])
	clear(light[lightMapColorDelayOffset:lightMapRotationStartOffset])
	clear(light[lightMapRotationSpeedOffset:lightMapRotationEndOffset])
	light[lightMapLegacyByteOffset] = 0x80
}

// invLightXferDeps4F5AA0 exposes every observable object, drawable, mode,
// game-flag, stream, and inventory access in GAME.EXE 004F5AA0. Object and
// drawable identities remain generic so the contract cannot inherit PE32
// pointer truncation.
type invLightXferDeps4F5AA0[O any, D comparable] struct {
	loadStateFrame func(O) uint32
	rwVersion      func(uint16) uint16
	mapReadWrite   func(O, int32) int32

	readMode              func() int32
	gameFlags             func(uint32) int32
	firstDrawable         func() D
	nextDrawable          func(D) D
	loadDrawableCode      func(D) uint32
	loadExtent            func(O) uint32
	loadClass             func(O) uint32
	loadNetCode           func(O) uint32
	staticDrawable        func(uint32) D
	dynamicDrawable       func(uint32) D
	copyDrawableLight     func(D, *[invLightXferPayloadSize4F5AA0]byte)
	rwLight               func(*[invLightXferPayloadSize4F5AA0]byte, int, int)
	rwLegacySubtractLight func(uint8) uint8 // Version 41 stores Drawable +0xAC as one byte.
	legacyTooBright       func(*[invLightXferPayloadSize4F5AA0]byte) bool
	clampLegacyLight      func(*[invLightXferPayloadSize4F5AA0]byte)
	copyObjectLight       func(O, *[invLightXferPayloadSize4F5AA0]byte)
	transferInventory     func(uint16, O, int32) int32
	storeStateFrame       func(O, uint32)
}

// invLightXfer4F5AA0 preserves the entry StateFrame cache, signed version gates,
// exact 140-byte PE32 light stream, mode and game-flag reload points, legacy
// defaults and clamp, and the inventory-failure prefix. Static/dynamic
// drawable and object light destinations deliberately have no nil guard.
func invLightXfer4F5AA0[O any, D comparable](
	object O,
	deps invLightXferDeps4F5AA0[O, D],
) int32 {
	savedStateFrame := deps.loadStateFrame(object)
	var light [invLightXferPayloadSize4F5AA0]byte

	versionWord := deps.rwVersion(invLightXferCurrentVersion4F5AA0)
	version := int16(versionWord)
	if version > int16(invLightXferCurrentVersion4F5AA0) {
		return 0
	}
	if deps.mapReadWrite(object, int32(version)) == 0 {
		return 0
	}

	if deps.readMode() == 0 {
		if deps.gameFlags(invLightXferMapBuildMask_4F5AA0) != 0 {
			var zero D
			for drawable := deps.firstDrawable(); drawable != zero; drawable = deps.nextDrawable(drawable) {
				if deps.loadDrawableCode(drawable) == deps.loadExtent(object) {
					deps.copyDrawableLight(drawable, &light)
					break
				}
			}
		} else if deps.loadClass(object)&invLightXferStaticMask4F5AA0 != 0 {
			deps.copyDrawableLight(deps.staticDrawable(deps.loadExtent(object)), &light)
		} else {
			deps.copyDrawableLight(deps.dynamicDrawable(deps.loadNetCode(object)), &light)
		}
	}

	for _, field := range drawableLightBaseMapFields {
		deps.rwLight(&light, field.offset, field.size)
	}
	applyLightToObject := false
	if version >= 2 {
		for _, field := range drawableLightAnimationMapFields {
			deps.rwLight(&light, field.offset, field.size)
		}
		if version > 40 {
			if version >= 42 {
				deps.rwLight(&light, lightMapSubtractLightOffset, 4)
			} else {
				subtractLight := deps.rwLegacySubtractLight(0)
				binary.LittleEndian.PutUint32(light[lightMapSubtractLightOffset:], uint32(subtractLight))
			}
			applyLightToObject = deps.readMode() == 1
		} else if deps.readMode() == 1 {
			binary.LittleEndian.PutUint32(light[lightMapSubtractLightOffset:], 0)
			applyLightToObject = true
		}
	} else {
		mode := deps.readMode()
		resetLegacyDrawableLightAnimation(&light)
		if mode == 1 {
			applyLightToObject = true
			if deps.legacyTooBright(&light) {
				deps.clampLegacyLight(&light)
				applyLightToObject = deps.readMode() == 1
			}
		}
	}

	if applyLightToObject && deps.gameFlags(invLightXferMapBuildMask_4F5AA0) != 0 {
		deps.copyObjectLight(object, &light)
	}

	inventoryCount := deps.loadStateFrame(object)
	if inventoryCount != 0 && deps.readMode() == 1 {
		if deps.transferInventory(versionWord, object, int32(inventoryCount)) == 0 {
			return 0
		}
	}
	deps.storeStateFrame(object, savedStateFrame)
	return 1
}

func invLightLegacyTooBright4F5AA0(light *[invLightXferPayloadSize4F5AA0]byte) bool {
	intensity := math.Float32frombits(binary.LittleEndian.Uint32(light[lightMapIntensityOffset:]))
	fixedIntensity := int32(binary.LittleEndian.Uint32(light[lightMapFixedIntensityOffset:]))
	return intensity > legacyMapLightMaxIntensity || fixedIntensity > legacyMapLightMaxIntensity<<16
}

// GAME.EXE 00484CE0 writes the visible intensity and its radius.
func clampLegacyMapLight_484CE0(light *[invLightXferPayloadSize4F5AA0]byte) {
	binary.LittleEndian.PutUint32(light[lightMapIntensityOffset:], math.Float32bits(legacyMapLightMaxIntensity))
	binary.LittleEndian.PutUint32(light[lightMapRadiusOffset:], uint32(client.LightRadius(legacyMapLightMaxIntensity)))
}
