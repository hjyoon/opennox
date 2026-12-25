//go:build !server

package opennox

import (
	"image"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

func e2eRebuildClientLightGrid(vp *noxrender.Viewport) bool {
	noxClient.updateVisibleLightGrid_468F80(vp)
	return true
}

func e2eRunClientPolygonDrawColor() bool {
	legacy.UpdateCameraPolygonLightingAndAudioInWorld_421B80(noxClient.srv.Server)
	return true
}

func e2eClientPolygonMinimapZone(drawable *client.Drawable) (int, bool) {
	return legacy.ClientMinimapZoneInWorld_472540(drawable, noxClient.Client), true
}

func e2eClientDrawMinimap(drawable *client.Drawable) bool {
	legacy.DrawMinimap4Sprite4725C0(drawable)
	return true
}

func e2eClientHUDMeter(index int) (e2eHUDMeterState, bool) {
	state, ok := legacy.Nox_client_guiHealthManaState(index)
	if !ok {
		return e2eHUDMeterState{}, false
	}
	return e2eHUDMeterState{
		Current:         state.Current,
		Maximum:         state.Maximum,
		PrimaryColor:    state.PrimaryColor,
		SecondaryColor:  state.SecondaryColor,
		Poisoned:        state.Poisoned,
		MeterPos:        image.Pt(state.MeterX, state.MeterY),
		RootPos:         image.Pt(state.RootX, state.RootY),
		PoisonTubeReady: state.PoisonTubeReady,
	}, true
}
