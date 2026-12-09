//go:build !server

package opennox

import (
	"context"
	"errors"
	"fmt"
	"image"
	"math"
	"strings"
	"time"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/maps"
	"github.com/opennox/libs/platform"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/client/render"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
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
		if c.finishClientMapDownload_4AB6C5() == 0 {
			return true, errors.New("map download failed")
		}
		return true, nil
	}

	c.srv.SetRateLimit(mapDownloadFrameRate_4AB609)
	c.processInput()
	processClientNetworkFrame_43CCA0()

	if firstFrame {
		ctx, cancel := context.WithCancel(context.Background())

		hport := server.InferHTTPPort(legacy.SelectedLobbyPort_43B320())
		srv := fmt.Sprintf("%s:%d", clientGetServerHost(), hport)
		c.mapsend.log.Info("checking map download API on server", "addr", srv)
		cli, err := maps.NewClient(ctx, c.Log, srv)
		if err != nil {
			if err == maps.ErrAPIUnsupported {
				c.mapsend.log.Info("map API check", "err", err)
			} else {
				c.mapsend.log.Warn("cannot check map API", "err", err)
			}
			cancel()
			c.mapsend.useUDPTransfer = true
		} else {
			c.mapsend.log.Info("map API supported")
			errc := make(chan error, 1)
			c.mapsend.cancelHTTP = cancel
			c.mapsend.httpResult = errc
			c.mapsend.useUDPTransfer = false

			name := strings.TrimSuffix(remoteMapFilename(clientMapFilenameForLoad_43DED8()), maps.Ext)
			c.mapsend.log.Info("download start", "proto", "http", "name", name)
			go func() {
				defer cli.Close()
				defer close(errc)

				err := cli.DownloadMap(ctx, datapath.Data(maps.Dir), name)
				if err != nil {
					c.mapsend.log.Error("download failed", "err", err)
					errc <- err
				} else {
					c.mapsend.log.Info("download complete")
				}
			}()
		}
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
		select {
		case err := <-c.mapsend.httpResult:
			c.mapsend.setDownloadInProgress_4AB560(false)
			if err != nil {
				c.mapsend.setCanLoadDownloadedMap_4AB570(false)
				return true, err
			}
			c.mapsend.setCanLoadDownloadedMap_4AB570(true)
			c.mapsend.showMapDownloadProgress_4CC900(100)
			if c.finishClientMapDownload_4AB6C5() == 0 {
				return true, errors.New("map download failed")
			}
			return true, nil
		default:
		}
	}
	if !c.mapsend.Downloading() {
		if c.finishClientMapDownload_4AB6C5() == 0 {
			return true, errors.New("map download failed")
		}
		return true, nil
	}

	c.GUI.Draw()
	c.nox_client_drawCursorAndTooltips_477830()
	c.copyPixBuffer()

	if !c.mapsend.Downloading() {
		if c.finishClientMapDownload_4AB6C5() == 0 {
			return true, errors.New("map download failed")
		}
		return true, nil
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
	if legacy.Get_nox_client_gui_flag_1556112() == 0 {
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
		sz := videoGetWindowSize()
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

// The menu spark state lives in the original 0x5D4594 region.
const (
	mouseSparkClickLatchOffset_69BAB4  = 816416
	mouseSparkOriginXOffset_69BAB8     = 816420
	mouseSparkOriginYOffset_69BABC     = 816424
	mouseSparkTrailActiveOffset_69BAC0 = 816428
)

// The original main loop emits menu sparks at 0043E464.
func (c *Client) emitMenuMouseSparks_43E464() {
	if memmap.Uint32(0x5D4594, legacy.MouseSparksDisabledOffset_69BAAC) != 0 {
		return
	}

	cursorPosition := c.Inp.GetMousePos()
	// emit sparks when passing a certain distance
	const sparksPerPixel = 0.25
	dx := cursorPosition.X - int(memmap.Uint32(0x5D4594, mouseSparkOriginXOffset_69BAB8))
	dy := cursorPosition.Y - int(memmap.Uint32(0x5D4594, mouseSparkOriginYOffset_69BABC))
	distanceSquared := dx*dx + dy*dy
	if memmap.Uint32(0x5D4594, mouseSparkTrailActiveOffset_69BAC0) != 0 {
		sparkCount := int(math.Sqrt(float64(distanceSquared)) * sparksPerPixel)
		for i := sparkCount; i > 0; i-- {
			segmentPercent := c.srv.Rand.Other.Int(0, 100)
			sparkX := int(memmap.Uint32(0x5D4594, mouseSparkOriginXOffset_69BAB8)) + dx*segmentPercent/100
			sparkY := int(memmap.Uint32(0x5D4594, mouseSparkOriginYOffset_69BABC)) + dy*segmentPercent/100
			resizeInterval := c.srv.Rand.Other.Int(2, 5)
			radius := c.srv.Rand.Other.Int(2, 5)
			velocityY := c.srv.Rand.Other.Int(-7, 2)
			velocityX := c.srv.Rand.Other.Int(-5, 5)
			legacy.SpawnScreenParticle_431540(4, sparkX, sparkY, velocityX, velocityY, 1, radius, resizeInterval, 2, 1)
		}
		if distanceSquared < 10 {
			*memmap.PtrUint32(0x5D4594, mouseSparkTrailActiveOffset_69BAC0) = 0
		}
		*memmap.PtrUint32(0x5D4594, mouseSparkOriginXOffset_69BAB8) = uint32(cursorPosition.X)
		*memmap.PtrUint32(0x5D4594, mouseSparkOriginYOffset_69BABC) = uint32(cursorPosition.Y)
	} else if distanceSquared > 64 {
		*memmap.PtrUint32(0x5D4594, mouseSparkTrailActiveOffset_69BAC0) = 1
	}
	// explode with sparks when clicking
	const clickSparkCount = 75
	if c.Inp.IsMousePressed(seat.MouseButtonLeft) {
		c.srv.Rand.Other.Int(0, 2)
		if memmap.Uint32(0x5D4594, mouseSparkClickLatchOffset_69BAB4) == 0 {
			*memmap.PtrUint32(0x5D4594, mouseSparkClickLatchOffset_69BAB4) = 1
			clientPlaySoundSpecial(sound.SoundShellMouseBoom, 100)
			for i := clickSparkCount; i > 0; i-- {
				directionIndex := c.srv.Rand.Other.Int(0, 255)
				speed := c.srv.Rand.Other.Int(6, 12)
				burstVelocity := sincosTable16[directionIndex].Mul(speed).Div(16).Add(image.Point{Y: -6})
				resizeInterval := c.srv.Rand.Other.Int(2, 5)
				radius := c.srv.Rand.Other.Int(2, 5)
				legacy.SpawnScreenParticle_431540(4, burstVelocity.X+cursorPosition.X, burstVelocity.Y+cursorPosition.Y, burstVelocity.X, burstVelocity.Y, 1, radius, resizeInterval, 2, 1)
			}
		}
	} else {
		*memmap.PtrUint32(0x5D4594, mouseSparkClickLatchOffset_69BAB4) = 0
	}
}
