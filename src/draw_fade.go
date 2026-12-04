package opennox

import (
	"image/color"

	"github.com/opennox/libs/env"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy"
)

func suppressWorldDrawAfterFade_44E000() {
	if !noxClient.r.CheckFade(noxrender.FadeOutScreenKey) {
		legacy.SetWorldDrawSuppressed_85B7C4(1)
	}
}

func resumeCoopAfterFade_44E020() {
	if !noxClient.r.CheckFade(noxrender.FadeInScreenKey) {
		setCoopPaused_413A00(0)
	}
}

func (c *Client) Nox_video_stopAllFades44E040() {
	stopFadeOutScreen()
	stopFadeInScreen()
	noxClient.r.StopFade(noxrender.FadeClearScreenKey)
	legacy.SetWorldDrawSuppressed_85B7C4(0)
	setCoopPaused_413A00(0)
}

func stopFadeOutScreen() {
	noxClient.r.StopFade(noxrender.FadeOutScreenKey)
}

func stopFadeInScreen() {
	noxClient.r.StopFade(noxrender.FadeInScreenKey)
}

func nox_xxx_cliPlayMapIntro_44E0B0(menuLayer int) {
	stopFadeOutScreen()
	stopFadeInScreen()
	legacy.SetWorldDrawSuppressed_85B7C4(1)
	noxClient.r.FadeClearScreen(menuLayer != 0, color.Black)
}

func getFadeDuration() int {
	if env.IsE2EVirtualTime() {
		return 10
	} else if env.IsDevMode() {
		return 5
	}
	return 25
}

func (r *NoxRender) FadeInScreen(durationFrames int, menuLayer bool, onComplete func()) bool {
	if legacy.WorldDrawSuppressed_85B7C4() == 1 {
		if onComplete != nil {
			onComplete()
		}
		return true
	}
	return r.NoxRender.FadeInScreen(durationFrames, menuLayer, onComplete)
}

func (c *Client) clientPacketFade(menuLayer bool, fadeOut bool) {
	if fadeOut {
		c.r.FadeOutScreen(getFadeDuration(), menuLayer, resumeCoopAfterFade_44E020)
	} else {
		c.r.FadeInScreen(getFadeDuration(), menuLayer, suppressWorldDrawAfterFade_44E000)
	}
}

func nox_video_inFadeTransition_44E0D0() int {
	if noxClient.r.CheckFade(noxrender.FadeOutScreenKey) {
		return 1
	}
	if noxClient.r.CheckFade(noxrender.FadeInScreenKey) {
		return 1
	}
	return bool2int(legacy.WorldDrawSuppressed_85B7C4() != 0)
}
