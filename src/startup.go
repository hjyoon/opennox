package opennox

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"os"
	"runtime"
	"time"

	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/env"
	"github.com/spf13/viper"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

type startupOptions struct {
	configFile     string
	dataPath       string
	serverOnly     bool
	window         bool
	smallWindow    bool
	fullscreen     bool
	minimize       bool
	noFrameLimit   bool
	packetDrop     int
	noText         bool
	lockResolution bool
	safeMode       bool
	noAudio        bool
	noMMX          bool
	noThreads      bool
	noFloor        bool
	noDraw         bool
	serverPort     int
	clientPort     int
	noSoftLights   bool
	noFrameSkip    bool
	autoServer     bool
	autoQuest      bool
	autoExec       string
	recordFile     string
	replayFile     string
	oldReplayInput bool
	pprofHost      string
	rconHost       string
	rconPass       string
	logsDir        string
	frameTiming    time.Duration
	mouseTiming    bool
	frameTimingSet bool
	mouseTimingSet bool
}

func parseStartupOptions(args []string) (startupOptions, error) {
	flags := flag.NewFlagSet("", flag.ContinueOnError)
	// TODO: add missing flag descriptions
	rconDefault := ""
	if env.IsDevMode() {
		rconDefault = rconDefaultHost
	}
	var options startupOptions
	flags.StringVar(&options.configFile, "config", "", "use specified config file")
	flags.StringVar(&options.dataPath, "data", "", "explicitly set Nox data dir")
	flags.BoolVar(&options.serverOnly, "serveronly", isDedicatedServer, "run the server only")
	flags.BoolVar(&options.window, "window", false, "window")
	flags.BoolVar(&options.smallWindow, "swindow", false, "swindow")
	flags.BoolVar(&options.fullscreen, "fullscreen", false, "fullscreen")
	flags.BoolVar(&options.minimize, "minimize", false, "minimize")
	flags.BoolVar(&options.noFrameLimit, "nolimit", false, "nolimit")
	flags.IntVar(&options.packetDrop, "drop", 0, "drop given percent of network packets")
	flags.BoolVar(&options.noText, "notext", false, "notext")
	flags.BoolVar(&options.lockResolution, "lock", false, "lock")
	flags.BoolVar(&options.safeMode, "safe", false, "run in safe mode")
	flags.BoolVar(&options.noAudio, "noaudio", false, "disable audio")
	flags.BoolVar(&options.noMMX, "noMMX", false, "noMMX")
	flags.BoolVar(&options.noThreads, "nothread", false, "nothread")
	flags.BoolVar(&options.noFloor, "noFloor", false, "noFloor")
	flags.BoolVar(&options.noDraw, "noDraw", false, "noDraw")
	flags.IntVar(&options.serverPort, "port", common.GamePort, "server port number to use")
	flags.IntVar(&options.clientPort, "clientport", 0, "clientport")
	flags.BoolVar(&options.noSoftLights, "nosoft", false, "nosoft")
	flags.BoolVar(&options.noFrameSkip, "noskip", false, "noskip")
	// TODO: replace with -serveronly once we figure out all the details
	flags.BoolVar(&options.autoServer, "autosrv", isDedicatedServer, "automatically start the server")
	flags.BoolVar(&options.autoQuest, "autoquest", false, "automatically start the quest game")
	flags.StringVar(&options.autoExec, "autoexec", "load estate", "run the specified command at server startup")
	flags.StringVar(&options.recordFile, "record", "", "record the game to a given file")
	flags.StringVar(&options.replayFile, "replay", "", "replay game recording from a given file")
	flags.BoolVar(&options.oldReplayInput, "replay-opennox-input", false, "use OpenNox spell input for an older unmarked OpenNox recording")
	flags.StringVar(&options.pprofHost, "pprof", "", "enable pprof")
	flags.StringVar(&options.rconHost, "rcon", rconDefault, "enable remote console")
	flags.StringVar(&options.rconPass, "rcon-pass", "", "remote console password")
	flags.StringVar(&options.logsDir, "logs", "", "directory for logs")
	flags.DurationVar(&options.frameTiming, "frame-timing", 0, "log slow in-game frame intervals and timing summaries (e.g. 40ms, 0 disables)")
	flags.BoolVar(&options.mouseTiming, "mouse-timing", false, "record mouse input, controls and frame timing")
	if err := flags.Parse(args[1:]); err != nil {
		return startupOptions{}, err
	}
	if options.frameTiming < 0 {
		return startupOptions{}, errors.New("-frame-timing must be zero or a positive duration")
	}
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "frame-timing":
			options.frameTimingSet = true
		case "mouse-timing":
			options.mouseTimingSet = true
		}
	})
	return options, nil
}

func selectStartupDataPath(path string) error {
	if path != "" {
		datapath.SetData(path)
	} else if path = os.Getenv("NOX_DATA"); path != "" {
		datapath.SetData(path)
	} else if path = viper.GetString(configNoxDataPath); path != "" {
		datapath.SetData(resolveGameDataPath(configPath, path))
		if saved := gameDataPathForConfig(configPath, path); saved != path {
			viper.Set(configNoxDataPath, saved)
			writeConfigLater()
		}
	} else {
		path = datapath.FindData()
		if path == "" {
			err := errors.New("cannot find Nox data dir")
			datapath.Log.Println(err)
			if runtime.GOOS == "windows" {
				errorMessage("Nox game data directory not found. Please install Nox from Origin or GoG.\nIf the problem persists, please check https://opennox.github.io/opennox-docs/opennox/install/windows/index.html")
			} else {
				errorMessage("Nox game data directory not found. Please install Nox from GoG (via Lutris or Heroic).\nIf the problem persists, please check https://opennox.github.io/opennox-docs/opennox/install/linux/index.html")
			}
			return err
		}
		datapath.SetData(path)
		viper.Set(configNoxDataPath, gameDataPathForConfig(configPath, datapath.Data()))
		writeConfigLater()
	}
	return nil
}

func applyStartupWindowOptions(options startupOptions) {
	if options.window {
		smallWindowMode_699178 = false
		noxClient.UpdateFullScreen(-3)
	}
	if options.smallWindow {
		smallWindowMode_699178 = true
		noxClient.UpdateFullScreen(-3)
	}
	if options.fullscreen {
		noxClient.UpdateFullScreen(-1)
	}
	if options.minimize {
		*memmap.PtrUint32(0x5D4594, 805864) = 1
	}
}

func loadStartupMedia() error {
	if !isDedicatedServer {
		setClampedVideoCanvasSize(image.Point{})
		if err := noxClient.gameResetVideoMode(true, true); err != nil {
			return fmt.Errorf("failed to update video mode: %w", err)
		}
		noxClient.r.ClearScreen(color.Black)
	} else {
		enableGUIDrawing(false)
		videoInitStub()
	}
	if err := noxClient.r.Bag.ReadVideoBag(); err != nil {
		return err
	}
	if legacy.InitTextInputHelper_431370() == 0 {
		return fmt.Errorf("failed to initialize text input helper")
	}
	if nox_audio_initall(nox_enable_audio) == 0 && nox_enable_audio != 0 {
		return fmt.Errorf("failed to init audio")
	}
	return nil
}
