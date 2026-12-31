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

// resumeCoopAfterFade_44E020 is the MSG_FADE_BEGIN completion callback
// installed at GAME.EXE 0048F9C2 for the fade-out branch.
func resumeCoopAfterFade_44E020() {
	if !noxClient.r.CheckFade(noxrender.FadeInScreenKey) {
		setCoopPaused_413A00(0)
	}
}

func (c *Client) Nox_video_stopAllFades44E040() {
	c.stopScreenFadeOut_44E070()
	c.stopScreenFadeIn_44E090()
	c.r.StopFade(noxrender.FadeClearScreenKey)
	legacy.SetWorldDrawSuppressed_85B7C4(0)
	setCoopPaused_413A00(0)
}

func (c *Client) stopScreenFadeOut_44E070() {
	c.r.StopFade(noxrender.FadeOutScreenKey)
	c.r.StopFade(noxrender.FadeDecreaseLightKey)
}

func (c *Client) stopScreenFadeIn_44E090() {
	c.r.StopFade(noxrender.FadeInScreenKey)
	c.r.StopFade(noxrender.FadeIncreaseLightKey)
}

// showBlackScreen_44E0B0 stops the screen fades, suppresses world drawing
// and queues a black fill on the selected layer. PE32 file offset 0x04E0B0.
func (c *Client) showBlackScreen_44E0B0(menuLayer bool) {
	c.stopScreenFadeOut_44E070()
	c.stopScreenFadeIn_44E090()
	legacy.SetWorldDrawSuppressed_85B7C4(1)
	c.r.FadeClearScreen(menuLayer, color.Black)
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
