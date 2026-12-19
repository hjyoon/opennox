package opennox

import (
	"image"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

type videoProcessorInfo struct {
	hasMMX bool
	vendor string
	mhz    int32
}

// applyBestVideoSettings_4445C0 is the Advanced Options Auto Config action.
// GAME.EXE PE32 offset 0x0445C0.
func applyBestVideoSettings_4445C0() {
	// Use the existing OpenNox preset when the original x86 inputs are unavailable.
	presetMHz := int32(450)
	if cpu, ok := readVideoProcessorInfo(); ok {
		presetMHz = selectVideoProcessorPreset_4445C7(cpu)
	}
	applyVideoProcessorPreset_44463B(presetMHz)
}

// selectVideoProcessorPreset_4445C7 uses the signed DWORD comparisons at
// 004445EA–00444634, including the separate cutoff for other CPU vendors.
func selectVideoProcessorPreset_4445C7(cpu videoProcessorInfo) int32 {
	if !cpu.hasMMX {
		return 0
	}
	if cpu.vendor != "GenuineIntel" && cpu.mhz < 550 {
		return 200
	}
	switch adjustedMHz := cpu.mhz + 5; {
	case adjustedMHz > 450:
		return 450
	case adjustedMHz > 300:
		return 300
	case adjustedMHz > 266:
		return 266
	case adjustedMHz > 200:
		return 200
	default:
		return 0
	}
}

// applyVideoProcessorPreset_44463B applies the original effects and viewport
// settings. OpenNox uses a 16-bit renderer for every preset.
func applyVideoProcessorPreset_44463B(presetMHz int32) {
	*memmap.PtrUint32(0x587000, legacy.WallAndDoorSightClippingOffset_59ABA8) = 1
	*memmap.PtrUint32(0x587000, legacy.WallGradientLightingOffset_59ABB0) = 1
	showTooltips_59ABC8 = true
	renderGUIEnabled_59ABBC = true
	renderGUIPreference_59ABC0 = true

	highDetail := presetMHz >= 266
	highestPreset := presetMHz == 450
	drawFrontWalls_59ABAC = presetMHz != 0
	legacy.Set_nox_client_translucentFrontWalls_805844(bool2int(highDetail))
	legacy.Set_nox_client_highResFrontWalls_80820(bool2int(highDetail))
	legacy.Set_nox_client_highResFloors_154952(bool2int(highDetail))
	lockHighResFloors_6F7A54 = highestPreset
	texturedFloors_5ACD4C = true
	guiCon.translucent = highestPreset
	noxClient.r.Part.RenderGlow = highDetail
	legacy.SetFadeObjects_59ABC4(bool2int(highDetail))
	if highDetail {
		noxflags.SetEngine(noxflags.EngineSoftShadowEdge)
	} else {
		noxflags.UnsetEngine(noxflags.EngineSoftShadowEdge)
	}
	legacy.Set_nox_client_renderBubbles_80844(bool2int(highDetail))

	viewportSizePercent := 100
	switch presetMHz {
	case 0:
		viewportSizePercent = 75
	case 200:
		viewportSizePercent = 85
	}
	selectFloorDrawFunctions_481420()
	if !noxflags.HasEngine(noxflags.EngineWindowed) {
		videoUpdateGameMode(image.Pt(noxDefaultWidth, noxDefaultHeight))
	}
	setViewportCutPercent_4766A0(viewportSizePercent)
	if noxflags.HasGame(noxflags.GameSessionLoopActive) {
		noxClient.resizeGameplayViewport_476700(viewportSizePercent, 0)
	}
	videoHardwareProfiled_699174 = true
}
