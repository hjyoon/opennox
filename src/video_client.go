//go:build !server

package opennox

import (
	"errors"
	"image"
	"image/color"

	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxmovie"
	"github.com/opennox/opennox/v1/client/render"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

// DrawGeneral implements the movie playback entry at GAME.EXE 004B0340.
func (c *Client) DrawGeneral(escapeOnly bool) error {
	moviePlaybackActive_714A54 = true
	*memmap.PtrUint32(0x5D4594, movieEscapeOnlyOffset_714A50) = uint32(bool2int(escapeOnly))
	videoLog.Println("DrawGeneralStart")
	if noxflags.HasEngine(noxflags.EngineNoRendering) {
		videoLog.Println("DrawGeneralSkip")
		finishMoviePlayback_4B05D0()
		return nil
	}
	legacy.StopPlaybackAudioVoices_431290()
	legacy.MusicModule.PushMusicPause_43DBD0()
	legacy.Dialogs.ClearDialogRequest_44D8F0()
	for legacy.MusicModule.MusicStreamActive_43DC40() || legacy.Dialogs.DialogAudioActive_44D930() {
		c.updateClientAudio_4312C0()
	}
	wasCursorVisible := setSoftwareCursorVisible_48B3E0(false)
	//inpHandler.UnacquireMouse()

	playQueuedMovies_4B04C6(c.playMovieFile)

	legacy.MusicModule.PopMusicPause_43DBE0()
	//inpHandler.AcquireMouse()
	setSoftwareCursorVisible_48B3E0(wasCursorVisible)
	finishMoviePlayback_4B05D0()
	return nil
}

// playQueuedMovies_4B04C6 visits each path in slot order and decrements the
// live queue count after each playback attempt. GAME.EXE PE32 offset 0x0B04C6.
func playQueuedMovies_4B04C6(play func(string)) {
	for slot := 0; queuedMovieCount_714A4C != 0; slot++ {
		play(queuedMoviePaths_714A58[slot])
		queuedMovieCount_714A4C--
	}
}

func (c *Client) playMovieFile(name string) {
	videoLog.Printf("playMovieFile: %q", name)
	f, err := ifs.Open(name)
	if err != nil {
		videoLog.Printf("cannot open movie %q: %v", name, err)
		return
	}
	defer f.Close()
	player, err := noxmovie.NewPlayerWithHandle(f, noxClient.Seat, digitalAudioDriver_69BAC4)
	if err != nil {
		videoLog.Printf("cannot start movie %q: %v", name, err)
		return
	}
	defer player.Close()
	player.SetAudioGain(configGetVolumeGain(VolumeMusic))
	player.Start()
	player.Play()
}

func (c *Client) clientDraw() bool {
	return c.runClientFrame_435F80()
}

func (c *Client) copyPixBuffer() {
	copyVideoBackBuffer(c.Win.TryCopyBuffer)
}

func (c *Client) copyGameFrame(timing *render.PresentationTiming, beforePresent func()) {
	if timing == nil && beforePresent == nil {
		c.copyPixBuffer()
		return
	}
	copyVideoBackBuffer(func(img *noximage.Image16) bool {
		return c.Win.TryCopyBufferScheduled(img, timing, beforePresent)
	})
}

func (c *Client) resetRenderer(sz image.Point, init bool) error {
	if nox_video_renderTargetFlags&4 == 0 && !init {
		if err := c.Win.Reset(sz); err != nil {
			return err
		}
	}
	if setBackBufferRowLayout_48A3D0(sz) == 0 {
		return errors.New("nox_video_setBackBufSizes_48A3D0 failed")
	}
	return nil
}

func (c *Client) gameResetVideoMode(inMenu, force bool) error {
	var mode image.Point
	if inMenu {
		if debugMainloop {
			videoLog.Printf("gameUpdateVideoMode: menu (%s)", caller(1))
		}
		mode = videoGetMenuMode()
	} else {
		if debugMainloop {
			videoLog.Printf("gameUpdateVideoMode: game (%s)", caller(1))
		}
		mode = c.videoGetGameMode()
	}
	videoLog.Printf("mode switch: %+v (menu: %v)", mode, inMenu)
	videoResizeView(mode)
	mode = videoGetWindowSize()
	if force || mode != noxPixBuffer.img.Size() {
		if err := recreateBuffersAndTarget(mode); err != nil {
			return err
		}
		c.initializeDefaultRenderPalette_4A96C0()
		legacy.RefreshPlayerSpriteColors_461520()
	}
	if c.Win != nil {
		c.Win.SetWindowedSize(mode, !inMenu)
	}
	return nil
}

func (c *Client) initializeDefaultRenderPalette_4A96C0() {
	initializeDefaultRenderColors_4A94A0()
	for materialIndex := 0; materialIndex < 6; materialIndex++ {
		c.r.Data().SetMaterial(materialIndex, color.White)
	}
}

func (c *Client) initializeClientPresentation_43C060() bool {
	c.initializeDefaultRenderPalette_4A96C0()
	c.guiLoadBorderImages()
	c.loadMainMenuBackground_4A2210()
	c.Nox_client_setCursorType(gui.CursorSelect)
	setSoftwareCursorVisible_48B3E0(true)
	c.Nox_video_stopAllFades44E040()
	legacy.SetMouseSparksDisabled_43E8C0(0)
	return legacy.LoadMapgenCompassImages_4A9C80() != 0
}

const (
	backBufferBytePitchOffset_973FA0    = 0x973FA0 - 0x973F18 // GAME.EXE 0048A451 stores the surface descriptor's pitch.
	backBufferDwordsPerRowOffset_974844 = 0x974844 - 0x973F18 // GAME.EXE 0048A4BD stores width / 2 in 16-bit modes.
	backBufferCanFlipOffset_974858      = 0x974858 - 0x973F18 // GAME.EXE 0048A45F sets the DDSCAPS_FLIP path.
)

func setBackBufferRowLayout_48A3D0(size image.Point) int {
	*memmap.PtrUint32(0x973F18, backBufferCanFlipOffset_974858) = 0

	*memmap.PtrUint32(0x973F18, backBufferBytePitchOffset_973FA0) = uint32(2 * size.X)
	*memmap.PtrUint32(0x973F18, backBufferCanFlipOffset_974858) = 1

	*memmap.PtrUint32(0x973F18, backBufferDwordsPerRowOffset_974844) = uint32(size.X / 2)
	return 1
}
