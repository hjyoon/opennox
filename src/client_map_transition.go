package opennox

import (
	"errors"
	"fmt"
	"image/color"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func (s *Server) hasPendingClientMapFlags(flags noxflags.GameFlag) bool {
	if s == nil || s == noxServer {
		return noxflags.HasGame(flags)
	}
	return s.pendingClientMapFlags.Has(flags)
}

func (s *Server) markClientMapPending(flags noxflags.GameFlag) {
	if s == nil || s == noxServer {
		noxflags.SetGame(flags)
		return
	}
	s.pendingClientMapFlags |= flags
}

func (s *Server) clearClientMapPending(flags noxflags.GameFlag) {
	if s == nil || s == noxServer {
		noxflags.UnsetGame(flags)
		return
	}
	s.pendingClientMapFlags &^= flags
}

// changeClientMap_43DEB0 advances the map handoff before the gameplay frame.
// A pending transfer returns false with no error. GAME.EXE PE32 offset 0x3DEB0.
func (c *Client) changeClientMap_43DEB0() (ready bool, err error) {
	if c.mapsend.Downloading() {
		return c.pollMapDownload_4AB609(false)
	}
	if c.srv.hasPendingClientMapFlags(noxflags.GameMapChangePending) {
		if err := c.loadAnnouncedClientMap_43DECE(); err != nil {
			return false, err
		}
	}
	if c.srv.hasPendingClientMapFlags(noxflags.GameMapDownloadPending) {
		return c.beginClientMapDownload_4AB5E0()
	}
	c.srv.clearClientMapPending(noxflags.GameMapDownloadPending | noxflags.GameMapChangePending)
	return true, nil
}

// loadAnnouncedClientMap_43DECE checks local availability and advances the map
// handoff. GAME.EXE PE32 file offset 0x03DECE.
func (c *Client) loadAnnouncedClientMap_43DECE() error {
	c.Nox_client_setCursorType(gui.CursorBusy)
	state := legacy.SoloMapRestoreInWorld(c.srv.Server)
	mapFilename := c.srv.clientMapFilenameForLoad_43DED8()
	gameLog.Printf("nox_xxx_gameChangeMap_43DEB0: %q", mapFilename)
	expectedCRC := c.srv.publishedMapCRC_409B00()
	mapPath := mapFilename
	useRemoteMapCache := state.UseSavedMap_751F48 == 0 && !noxflags.HasGame(noxflags.GameHost)
	var mapStatus int
	if useRemoteMapCache {
		filename := remoteMapFilename(mapFilename)
		if filename == "" {
			return errors.New("empty remote map name")
		}
		mapPath = remoteMapPath(filename)
		mapStatus = remoteClientMapStatus_43DEF6(mapPath, expectedCRC)
	} else {
		mapStatus = legacy.ValidateMapCRC_4CF470(mapPath, expectedCRC)
	}
	if mapStatus&legacy.MapFileOpened == 0 {
		gameLog.Printf("nox_xxx_mapValidateMB_4CF470: invalid or missing map file: %q", mapFilename)
	}
	if mapStatus&legacy.MapFileCRCMatches == 0 {
		gameLog.Printf("nox_xxx_mapValidateMB_4CF470: CRC check failed: %q (expected: 0x%x)", mapFilename, expectedCRC)
	}
	gameLog.Println("nox_xxx_mapValidateMB_4CF470:", uint32(mapStatus))

	if mapStatus&validLocalMapStatus_43DF00 == validLocalMapStatus_43DF00 {
		return c.loadVerifiedClientMap_43DF12(mapPath)
	}
	if !noxflags.HasGame(noxflags.GameHost) {
		if mapStatus&legacy.MapFileReadOnly != 0 && mapStatus&legacy.MapFileCRCMatches == 0 {
			c.showMapOverwriteWarning_43E05B()
		} else {
			c.srv.markClientMapPending(noxflags.GameMapDownloadPending)
		}
		return nil
	}
	if !isDedicatedServer {
		legacy.FinishPlayerMapLoad_4DD180(server.HostPlayerIndex)
	}
	if !noxflags.HasEngine(noxflags.EngineNoRendering) {
		legacy.SetWorldDrawSuppressed_85B7C4(1)
		c.r.FadeClearScreen(true, color.Black)
	}
	return nil
}

// loadVerifiedClientMap_43DF12 installs a checked map before notifying the
// host and restoring play. GAME.EXE PE32 file offset 0x03DF12.
func (c *Client) loadVerifiedClientMap_43DF12(mapPath string) error {
	serviceAudioDuringBlockingWork_43F140(500)
	err := c.loadClientMap_4AC2B0(mapPath)
	serviceDigitalAudio_43F1A0() // GAME.EXE 0043DF27 services audio after the load.
	if err != nil {
		err = fmt.Errorf("change map failed: %w", err)
		gameLog.Println("client read map:", err)
		c.MarkDrawableLoadError_4356E0()
		return err
	}
	c.completeClientMapLoad_43DF4B()
	if mapModeFlags(legacy.MapMetadataInWorld_974880(c.srv.Server).ModeFlags())&mapModeChat != 0 {
		legacy.ShowChatMapEntryMessages_43DF81()
	}
	if !noxflags.HasEngine(noxflags.EngineNoRendering) {
		c.Log.Info("fade due to map change")
		legacy.SetWorldDrawSuppressed_85B7C4(1)
		c.r.FadeClearScreen(true, color.Black)
	}
	return nil
}

// completeClientMapLoad_43DF4B marks a loaded map ready on both load paths.
// GAME.EXE PE32 file offset 0x03DF4B.
func (c *Client) completeClientMapLoad_43DF4B() {
	if noxflags.HasGame(noxflags.GameHost) {
		legacy.FinishPlayerMapLoad_4DD180(server.HostPlayerIndex)
	} else {
		c.SendClientMapReady_43C9F0()
	}
	c.setClientConnected_43C720(true)
}

// showMapOverwriteWarning_43E05B asks before replacing a read-only map with a
// different CRC. GAME.EXE PE32 file offset 0x3E05B.
func (c *Client) showMapOverwriteWarning_43E05B() {
	c.srv.clearClientMapPending(noxflags.GameMapDownloadPending | noxflags.GameMapChangePending)
	setInGameHUDHidden_477530(true)
	legacy.Nox_xxx_gui_43E1A0(1)
	const sourceFile = "C:\\NoxPost\\src\\Client\\System\\gameloop.c"
	overwriteMessage := c.Strings().GetStringInFile("OverwriteReadOnly", sourceFile)
	warningTitle := c.Strings().GetStringInFile("Warning", sourceFile)
	NewDialogWindow(nil, warningTitle, overwriteMessage, gui.DialogYesButton|gui.DialogNoButton,
		c.confirmMapOverwrite_43E230, cancelMapOverwrite_43E200)
}

// confirmMapOverwrite_43E230 grants write access, then starts the transfer.
// GAME.EXE PE32 file offset 0x3E230.
func (c *Client) confirmMapOverwrite_43E230() {
	setInGameHUDHidden_477530(false)
	if err := makeMapFilesWritable_43E230(c.srv.selectedMapFilename_409B30); err != nil {
		gameLog.Println("cannot make map files writable:", err)
		cancelMapOverwrite_43E200()
		return
	}
	c.srv.markClientMapPending(noxflags.GameMapDownloadPending)
	dismissActiveDialog_44A400()
}

// cancelMapOverwrite_43E200 dismisses the warning and leaves the game.
// GAME.EXE PE32 file offset 0x3E200.
func cancelMapOverwrite_43E200() {
	setInGameHUDHidden_477530(false)
	legacy.Nox_xxx_gui_43E1A0(0)
	nox_game_exit_xxx2()
	dismissActiveDialog_44A400()
}

// finishClientMapDownload_4AB6C5 exits the transfer dialog and loads the
// downloaded map. GAME.EXE 004AB6C5 (PE32 file offset 0xAB6C5) closes the
// dialog and 0043E011 runs the transfer before loading the map.
func (c *Client) finishClientMapDownload_4AB6C5(transferErr error) (bool, error) {
	c.mapsend.closeMapDownloadDialog_4CC930()
	c.mapsend.cancelHTTPMapDownload()
	if transferErr != nil || !c.mapsend.canLoadDownloadedMap_5B1514 {
		c.srv.clearClientMapPending(noxflags.GameMapDownloadPending | noxflags.GameMapChangePending)
		if transferErr != nil {
			return false, fmt.Errorf("map download failed: %w", transferErr)
		}
		return false, errors.New("map download failed")
	}

	if mode := c.configuredGameResolution(); mode.X == 0 || mode.Y == 0 {
		mode.X = noxDefaultWidth
		mode.Y = noxDefaultHeight
		videoUpdateGameMode(mode)
	}
	if err := c.loadDownloadedClientMap_43E011(); err != nil {
		return false, err
	}
	return true, nil
}

// loadDownloadedClientMap_43E011 installs the downloaded map before sending
// the same ready response used when loading a map from disk.
func (c *Client) loadDownloadedClientMap_43E011() error {
	legacy.Nox_xxx_gui_43E1A0(0)
	if !noxflags.HasEngine(noxflags.EngineNoRendering) {
		c.Log.Info("fade after map download")
		legacy.SetWorldDrawSuppressed_85B7C4(1)
		c.r.FadeClearScreen(true, color.Black)
	}
	path, err := c.mapsend.validateDownloadedMap()
	if err == nil {
		err = c.loadClientMap_4AC2B0(path)
	}
	if err != nil {
		c.srv.clearClientMapPending(noxflags.GameMapDownloadPending | noxflags.GameMapChangePending)
		c.MarkDrawableLoadError_4356E0()
		return fmt.Errorf("load downloaded map: %w", err)
	}
	c.completeClientMapLoad_43DF4B()
	c.srv.clearClientMapPending(noxflags.GameMapDownloadPending | noxflags.GameMapChangePending)
	return nil
}
