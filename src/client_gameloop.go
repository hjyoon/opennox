//go:build !server

package opennox

import (
	"image"
	"time"

	"github.com/opennox/libs/platform"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/client/render"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func (c *Client) drawAndPresent() {
	if menuShellActive_69B5B0 != 0 {
		gui.AnimTick()
		winWestwoodOnline.pollLogin()
		winWestwoodLobby.poll()
		noxflags.UnsetEngine(noxflags.EnginePause)
		if !noxflags.HasEngine(noxflags.EngineNoRendering) {
			c.emitMenuMouseSparks_43E464()
		}
	}
	if !noxflags.HasEngine(noxflags.EnginePause | noxflags.EngineNoRendering) {
		c.mainloopDrawAndPresent()
	}
}

// beginClientMapDownload_4AB5E0 opens the progress dialog and starts the
// transfer loop. GAME.EXE PE32 file offset 0xAB5E0.
func (c *Client) beginClientMapDownload_4AB5E0() {
	c.clearClientMapState_467DF0(true)
	c.ShowMapDownloadDialog_4CC770()
	c.mapsend.setDownloadInProgress_4AB560(true)
	c.mapsend.setCanLoadDownloadedMap_4AB570(true)
	if _, err := c.pollMapDownload_4AB609(true); err != nil {
		c.mapsend.log.Error("download failed", "err", err)
	}
}

const (
	mapDownloadFrameRate_4AB609        = 30
	mapDownloadKeepAliveDivisor_4AB67D = 30
)

// pollMapDownload_4AB609 processes a map download iteration.
// GAME.EXE PE32 file offset 0xAB609.
func (c *Client) pollMapDownload_4AB609(firstFrame bool) (bool, error) {
	if !c.mapsend.Downloading() {
		return true, c.finishClientMapDownload_4AB6C5()
	}

	c.srv.SetRateLimit(mapDownloadFrameRate_4AB609)
	c.processInput()
	processClientNetworkFrame_43CCA0()

	if firstFrame {
		c.beginMapDownloadTransport()
	}

	if c.mapsend.useUDPTransfer {
		if firstFrame {
			c.Nox_xxx_netRequestMap_43CA50()
		}
		// GAME.EXE 004AB686 skips the keep-alive when the remainder is zero.
		if c.srv.Frame()%mapDownloadKeepAliveDivisor_4AB67D != 0 {
			c.Nox_xxx_netKeepAliveSocket_43CA20()
		}
	} else {
		if done, err := c.mapsend.pollHTTPMapDownload(); done {
			if err != nil {
				return true, err
			}
			return true, c.finishClientMapDownload_4AB6C5()
		}
		if !c.mapsend.Downloading() {
			return true, c.finishClientMapDownload_4AB6C5()
		}
	}

	// GAME.EXE 004AB68D draws the last UDP iteration before 004AB6B8
	// reads the download flag changed by incoming packets.
	c.GUI.Draw()
	c.nox_client_drawCursorAndTooltips_477830()
	c.copyPixBuffer()

	if !c.mapsend.Downloading() {
		return true, c.finishClientMapDownload_4AB6C5()
	}
	// continue
	return false, nil
}

func (c *Client) mainloopDrawAndPresent() {
	timing := c.currentFrameTiming()
	var drawStarted time.Time
	if timing != nil {
		drawStarted = time.Now()
	}
	drawViewportChatBubbles_437180()
	if legacy.QuestStartOverlayActive_750424() == 0 {
		c.GUI.Draw() // Draw game windows
	}
	c.DrawSparks()
	if !noxflags.HasEngine(noxflags.EngineNoRendering) || noxflags.HasEngine(noxflags.EngineProgressOverlay) || menuShellActive_69B5B0 != 0 {
		c.nox_client_drawCursorAndTooltips_477830() // Draw cursor
	}
	c.r.DrawFade(true)
	c.maybeScreenshot()
	if timing != nil {
		timing.draw += time.Since(drawStarted)
	}
	if !noxflags.HasEngine(noxflags.EngineNoRendering) || noxflags.HasEngine(noxflags.EngineProgressOverlay) || menuShellActive_69B5B0 != 0 {
		c.presentGameFrame()
	}
}

const (
	creditsFPS           = 144
	creditsFrameInterval = (time.Second + creditsFPS - 1) / creditsFPS
)

func (c *Client) presentGameFrame() {
	timing := c.currentFrameTiming()
	var presentation *render.PresentationTiming
	if timing != nil && c.frameTimingActive() {
		timing.work = time.Since(timing.started)
		presentation = &timing.presentation
		defer c.frameTiming.record(c.srv.Frame(), noxflags.HasGame(noxflags.GameHost))
	} else if timing != nil {
		c.frameTiming.reset()
		timing = nil
	}
	menuCreditsActive := winCreditsNative != nil && c.GUI.Captured() == winCreditsNative
	endingCreditsActive := legacy.BriefingMode_450570() == legacy.BriefingModeCredits && legacy.BriefingActive_450560() != 0
	if menuCreditsActive || endingCreditsActive {
		c.copyGameFrame(presentation, func() {
			// Start each interval at submission so a late frame cannot cause a burst.
			c.srv.WaitForDraw(time.Until(c.creditsPresentDeadline))
			c.creditsPresentDeadline = time.Now().Add(creditsFrameInterval)
		})
		return
	}
	c.creditsPresentDeadline = time.Time{}

	joined := &c.joinedPresentation
	if mainloopContinue && !joined.deadline.IsZero() && c.usesJoinedFramePacing() && c.canAdvanceJoinedFrame() {
		before := c.Win.Ticks()
		c.copyGameFrame(presentation, func() {
			c.waitForJoinedPresentation(joined, timing)
		})
		if c.Win.Ticks() != before {
			joined.lastPresent = time.Now()
		}
		return
	}
	*joined = joinedPresentationPacing{}

	if !mainloopContinue || !c.usesLocalHostPacing() {
		c.copyGameFrame(presentation, nil)
		return
	}
	p := &c.hostFramePacing
	c.waitForPresentation(p.presentDelay(platform.Ticks()), timing)
	before := c.Win.Ticks()
	started := platform.Ticks()
	c.copyGameFrame(presentation, nil)
	if c.Win.Ticks() != before {
		p.recordPresent(started, platform.Ticks())
	}
}

func (c *Client) waitForJoinedPresentation(p *joinedPresentationPacing, timing *frameTimingStages) {
	started := time.Now()
	p.recordPreparation(started)
	delay := p.deadline.Sub(started)
	// Wake before the slot so short timer overshoots do not delay submission.
	// Only the last fraction of a millisecond uses the monotonic clock.
	c.srv.WaitForDraw(delay - joinedPresentSpin)
	for time.Now().Before(p.deadline) {
	}
	if timing != nil {
		timing.requestedWait = max(0, delay)
		timing.presentWait = time.Since(started)
	}
}

func (c *Client) waitForPresentation(delay time.Duration, timing *frameTimingStages) {
	var waitStarted time.Time
	if timing != nil {
		timing.requestedWait = delay
		waitStarted = time.Now()
	}
	c.srv.WaitForDraw(delay)
	if timing != nil {
		timing.presentWait = time.Since(waitStarted)
	}
}

func (c *Client) DrawSparks() {
	if menuShellActive_69B5B0 != 0 {
		sz := videoCanvasSize()
		vp, rdrFree := alloc.New(noxrender.Viewport{})
		defer rdrFree()
		vp.Screen.Min = image.Pt(0, 0)
		vp.Screen.Max = sz
		vp.Size = sz
		legacy.DrawScreenParticles_431720(vp)
	} else {
		vp := c.Viewport()
		legacy.DrawScreenParticles_431720(vp)
	}
}
