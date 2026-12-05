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
	if noxClient.canApplyGameVideoMode() {
		cfgUpdateFullScreen()
		return
	}
	if !env.IsE2E() {
		videoUpdateGameMode(guiOptionsRes)
		if noxClient.Win != nil {
			noxClient.Win.SetWindowedSize(guiOptionsRes, true)
		}
	}
}

func (c *Client) canApplyGameVideoMode() bool {
	return c != nil && c.Client != nil && c.Win != nil && c.Inp != nil && gameGetPlayState() == 3 &&
		noxflags.GetGame().HasAll(noxflags.GameClient|noxflags.GameSessionLoopActive) &&
		!noxflags.HasEngine(noxflags.EngineNoRendering) && !c.mapsend.Downloading()
}

func (c *Client) applyPendingGameVideoMode() error {
	mode := c.pendingGameVideoMode
	c.pendingGameVideoMode = image.Point{}
	if mode == (image.Point{}) || !c.canApplyGameVideoMode() {
		return nil
	}
	previousMode, previousSize := c.videoGetGameMode(), videoGetWindowSize()
	if mode == previousMode && mode == previousSize {
		return nil
	}
	// The render reset restores the default light, while the map still
	// caches the camera's current lighting zone.
	lightColor := c.r.Data().GetLightColor()
	defer func() {
		c.r.Data().SetLightColor(lightColor)
	}()
	cut := nox_video_getCutSize()
	mouse := c.Inp.GetMousePos()
	options := c.GUI.ChildByID(300)
	optionsOrigin := options.GlobalPos()
	c.videoSetGameMode(mode)
	if err := c.gameResetVideoMode(false, false); err != nil {
		videoLog.Printf("cannot apply game resolution %v: %v", mode, err)
		c.videoSetGameMode(previousMode)
		if restoreErr := c.gameResetVideoMode(false, true); restoreErr != nil {
			return errors.Join(err, restoreErr)
		}
		c.nox_draw_setCutSize(cut, 0)
		nox_video_setMenuOptions(c.GUI.ChildByID(300))
		return nil
	}
	size := videoGetWindowSize()
	if size != previousSize {
		c.Sight.Free()
		c.Sight.Init(size.X, size.Y)
		c.nox_draw_setCutSize(cut, 0)
		c.GUI.ResizeCanvas(previousSize, size)
		c.Win.UpdateViewport(size)
		if options != nil && !options.GetFlags().Has(gui.StatusHidden) {
			mouse = mouse.Add(options.GlobalPos().Sub(optionsOrigin))
		}
		c.Inp.ChangeMousePos(mouse, true)
		if noxflags.HasGame(noxflags.GameHost) {
			if player := c.srv.Players.ByInd(server.HostPlayerIndex); player != nil {
				player.ViewportHalfWidth, player.ViewportHalfHeight = uint16(size.X/2), uint16(size.Y/2)
			}
		}
	}
	storeOptionsResolution(mode)
	cfgUpdateFullScreen()
	if err := writeLegacyConfig_433290("nox.cfg"); err != nil {
		configLog.Printf("cannot save game resolution: %v", err)
	}
	return nil
}
