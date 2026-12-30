package opennox

import (
	"errors"
	"image"

	"github.com/opennox/libs/env"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// applyOptionsVideoMode synchronizes the legacy save checkpoint on close.
func applyOptionsVideoMode() {
	if noxClient.canApplyGameResolution() {
		syncLegacyConfigWindowMode()
		return
	}
	if !env.IsE2E() {
		videoUpdateGameMode(guiOptionsRes)
	}
}

func (c *Client) canApplyGameResolution() bool {
	return c != nil && c.Client != nil && c.Win != nil && c.Inp != nil && gameGetPlayState() == 3 &&
		noxflags.GetGame().HasAll(noxflags.GameClient|noxflags.GameSessionLoopActive) &&
		!noxflags.HasEngine(noxflags.EngineNoRendering) && !c.mapsend.Downloading()
}

type gameVideoView struct {
	canvasSize    image.Point
	cut           int
	mouse         image.Point
	options       *gui.Window
	optionsOrigin image.Point
}

func (c *Client) applyPendingGameResolution() error {
	resolution := c.pendingGameResolution
	c.pendingGameResolution = image.Point{}
	if resolution == (image.Point{}) || !c.canApplyGameResolution() {
		return nil
	}
	previousResolution, previousCanvasSize := c.configuredGameResolution(), videoCanvasSize()
	if resolution == previousResolution && resolution == previousCanvasSize {
		return nil
	}
	// The render reset restores the default light, while the map still
	// caches the camera's current lighting zone.
	lightColor := c.r.Data().GetLightColor()
	defer func() {
		c.r.Data().SetLightColor_434990(lightColor)
	}()
	view := gameVideoView{
		canvasSize: previousCanvasSize,
		cut:        viewportCutPercent_4766D0(),
		mouse:      c.Inp.GetMousePos(),
		options:    c.GUI.ChildByID(300),
	}
	view.optionsOrigin = view.options.GlobalPos()
	c.setConfiguredGameResolution(resolution)
	if err := c.gameResetVideoMode(false, false); err != nil {
		videoLog.Printf("cannot apply game resolution %v: %v", resolution, err)
		c.setConfiguredGameResolution(previousResolution)
		if restoreErr := c.gameResetVideoMode(false, true); restoreErr != nil {
			return errors.Join(err, restoreErr)
		}
		c.resizeGameplayViewport_476700(view.cut, 0)
		nox_video_setMenuOptions(c.GUI.ChildByID(300))
		return nil
	}
	c.resizeGameVideoView(view, videoCanvasSize())
	storeOptionsResolution(resolution)
	syncLegacyConfigWindowMode()
	if err := writeLegacyConfig_433290("nox.cfg"); err != nil {
		configLog.Printf("cannot save game resolution: %v", err)
	}
	return nil
}

func (c *Client) resizeGameVideoView(previous gameVideoView, canvasSize image.Point) {
	if canvasSize == previous.canvasSize {
		return
	}
	c.Sight.Free()
	c.Sight.Init(canvasSize.X, canvasSize.Y)
	c.resizeGameplayViewport_476700(previous.cut, 0)
	c.GUI.ResizeCanvas(previous.canvasSize, canvasSize)
	c.Win.UpdateViewport(canvasSize)
	mouse := previous.mouse
	if previous.options != nil && !previous.options.GetFlags().Has(gui.StatusHidden) {
		mouse = mouse.Add(previous.options.GlobalPos().Sub(previous.optionsOrigin))
	}
	c.Inp.ChangeMousePos(mouse, true)
	if noxflags.HasGame(noxflags.GameHost) {
		if player := c.srv.Players.ByInd(server.HostPlayerIndex); player != nil {
			player.ViewportHalfWidth, player.ViewportHalfHeight = uint16(canvasSize.X/2), uint16(canvasSize.Y/2)
		}
	}
}
