package opennox

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"log/slog"
	"net/http"
	_ "net/http/pprof"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/opennox/libs/platform"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/spf13/viper"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/common"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/env"
	"github.com/opennox/libs/log"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/serial"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/diagnostics"
	"github.com/opennox/opennox/v1/internal/inputtrace"
	"github.com/opennox/opennox/v1/internal/version"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/legacy/music"
)

func init() {
	http.Handle("/metrics", promhttp.Handler())
	viper.SetDefault(configManualSpellCastDelay, 0.5)
	viper.SetDefault(configDiagnosticsEnabled, false)
	promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "opennox_version",
		Help: "OpenNox version",
	}, []string{"vers", "commit"}).WithLabelValues(
		version.Version(), version.Commit(),
	).Inc()
}

const (
	configManualSpellCastDelay = "extensions.spells.manual_cast.timeout"
	configDiagnosticsEnabled   = "diagnostics.enabled"
	disableMMXOffset_699164    = 0x699164 - 0x5D4594 // Read by GAME.EXE 00430D40.
)

var (
	isServer      bool
	isServerQuest bool
	serverExec    []string
	onDataPathSet []func()
)

func registerOnDataPathSet(fnc func()) {
	onDataPathSet = append(onDataPathSet, fnc)
}

func runArgs(args []string, loopFunc func() error) (gerr error) {
	defer func() {
		switch r := recover().(type) {
		case ErrExit:
			if r != 0 {
				gerr = r
			}
		default:
			panic(r)
		case nil:
			// ok
		}
	}()
	flags := flag.NewFlagSet("", flag.ContinueOnError)
	// TODO: add missing flag descriptions
	rconDefHost := ""
	if env.IsDevMode() {
		rconDefHost = rconDefaultHost
	}
	var (
		fConfig     = flags.String("config", "", "use specified config file")
		fData       = flags.String("data", "", "explicitly set Nox data dir")
		fServer     = flags.Bool("serveronly", isDedicatedServer, "run the server only")
		fWindow     = flags.Bool("window", false, "window")
		fSWindow    = flags.Bool("swindow", false, "swindow")
		fFullScreen = flags.Bool("fullscreen", false, "fullscreen")
		fMinimize   = flags.Bool("minimize", false, "minimize")
		fNoLimit    = flags.Bool("nolimit", false, "nolimit")
		fDrop       = flags.Int("drop", 0, "drop given percent of network packets")
		fNoText     = flags.Bool("notext", false, "notext")
		fLock       = flags.Bool("lock", false, "lock")
		fSafe       = flags.Bool("safe", false, "run in safe mode")
		fNoAudio    = flags.Bool("noaudio", false, "disable audio")
		fNoMMX      = flags.Bool("noMMX", false, "noMMX")
		fNoThreads  = flags.Bool("nothread", false, "nothread")
		fNoFloor    = flags.Bool("noFloor", false, "noFloor")
		fNoDraw     = flags.Bool("noDraw", false, "noDraw")
		fPort       = flags.Int("port", common.GamePort, "server port number to use")
		fClientPort = flags.Int("clientport", 0, "clientport")
		fNoSoft     = flags.Bool("nosoft", false, "nosoft")
		fNoSkip     = flags.Bool("noskip", false, "noskip")
		// TODO: replace with -serveronly once we figure out all the details
		fAutoServer = flags.Bool("autosrv", isDedicatedServer, "automatically start the server")
		fAutoQuest  = flags.Bool("autoquest", false, "automatically start the quest game")
		fAutoExec   = flags.String("autoexec", "load estate", "run the specified command at server startup")
		fRecord     = flags.String("record", "", "record the game to a given file")
		fReplay     = flags.String("replay", "", "replay game recording from a given file")
		fPProf      = flags.String("pprof", "", "enable pprof")
		fRcon       = flags.String("rcon", rconDefHost, "enable remote console")
		fRconPass   = flags.String("rcon-pass", "", "remote console password")
		fLogs       = flags.String("logs", "", "directory for logs")
	)
	fFrameTiming := flags.Duration("frame-timing", 0, "log slow in-game frame intervals and timing summaries (e.g. 40ms, 0 disables)")
	fMouseTiming := flags.Bool("mouse-timing", false, "record mouse input, controls and frame timing")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if *fFrameTiming < 0 {
		return errors.New("-frame-timing must be zero or a positive duration")
	}
	log := log.NewSlog(slog.Default())
	reportDir := os.Getenv(diagnostics.SessionDirEnv)
	var runtimeLogPath string
	if !env.IsE2E() || reportDir != "" {
		if path, finish, err := openRuntimeLog(*fLogs, reportDir); err != nil {
			slog.Warn("cannot persist logs", "err", err)
		} else {
			runtimeLogPath = path
			slog.Info("writing logs to", "path", path)
			defer func() {
				if gerr != nil {
					slog.Error("OpenNox stopped", "err", gerr)
				}
				finish()
			}()
		}
	}
	if env.IsE2E() {
		e2eInit()
		defer e2eStop()
	}
	version.LogVersion()

	handles.Init()
	defer handles.Release()
	if !isDedicatedServer {
		go version.Latest() // prefetch
	}
	if env.IsDevMode() || version.IsDev() || env.IsE2E() || *fPProf != "" {
		go func() {
			host := *fPProf
			if host == "" {
				host = "127.0.0.1:6060"
			}
			log.Printf("starting pprof server on %q", host)
			if err := http.ListenAndServe(host, nil); err != nil {
				log.Printf("failed to start pprof: %v", err)
			}
		}()
	}
	noxServer = NewServer(log.Logger, noxConsole, strMan)
	var err error
	noxClient, err = NewClient(log.Logger, noxConsole, noxServer)
	if err != nil {
		return err
	}
	if err := readConfig(*fConfig); err != nil {
		return fmt.Errorf("cannot read config: %w", err)
	}
	if reportDir != "" || viper.GetBool(configDiagnosticsEnabled) {
		frameSet, mouseSet := false, false
		flags.Visit(func(f *flag.Flag) {
			frameSet = frameSet || f.Name == "frame-timing"
			mouseSet = mouseSet || f.Name == "mouse-timing"
		})
		if !frameSet {
			*fFrameTiming = 40 * time.Millisecond
		}
		if !mouseSet {
			*fMouseTiming = true
		}
		log.Info("diagnostic timing enabled", "slow_frame", *fFrameTiming, "mouse", *fMouseTiming)
	}
	if reportDir != "" {
		mode := "configured"
		switch {
		case *fFullScreen:
			mode = "fullscreen"
		case *fSWindow:
			mode = "small window"
		case *fWindow:
			mode = "windowed"
		}
		language := languageEnglish
		if strings.EqualFold(strings.TrimSpace(viper.GetString(configGameLanguage)), languageKorean) {
			language = languageKorean
		}
		if err := diagnostics.SaveSettings(reportDir, diagnostics.Settings{
			VideoWidth: viper.GetInt(configVideoWidth), VideoHeight: viper.GetInt(configVideoHeight),
			DisplayMode: mode, Language: language, AudioDisabled: *fNoAudio || *fSafe || *fServer,
			MouseTiming: *fMouseTiming, SlowFrameMillis: fFrameTiming.Milliseconds(),
		}); err != nil {
			log.Warn("cannot persist diagnostic settings", "err", err)
		}
	}
	defer maybeWriteConfig()
	if cur := viper.GetString(configNoxSerial); cur == "" {
		cur = serial.Generate()
		viper.Set(configNoxSerial, cur)
		writeConfigLater()
	}
	if env.IsE2E() {
		*fNoLimit = e2eFrameLimitDisabled(*fNoLimit)
		mainloopHook = e2eRun
	}
	if path := *fData; path != "" {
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
	maybeWriteConfig()
	languagePreference := viper.GetString(configGameLanguage)
	preferOriginalEnglishFont := strings.EqualFold(strings.TrimSpace(viper.GetString(configEnglishFont)), englishFontOriginal)
	if env.IsE2E() {
		viper.Reset() // defaults only
		serial.SetSerial(serial.Generate())
	} else {
		cur := viper.GetString(configNoxSerial)
		if cur == "" {
			cur = serial.Generate()
		}
		serial.SetSerial(cur)
	}
	for _, fnc := range onDataPathSet {
		fnc()
	}
	if err := os.Chdir(datapath.Data()); err != nil {
		return err
	}
	legacy.InitBlobData()
	isServer = *fAutoServer
	isServerQuest = *fAutoQuest
	serverExec = strings.Split(*fAutoExec, ";")
	noxClient.language, err = loadGameLanguage(noxServer.Strings(), datapath.Data(), languagePreference, log.Logger)
	if err != nil {
		return fmt.Errorf("failed to load strings file: %w", err)
	}
	noxClient.language.preferOriginalEnglishFont = preferOriginalEnglishFont
	if !*fServer && !*fNoDraw {
		err = noxClient.initSeat(image.Point{X: noxDefaultWidth, Y: noxDefaultHeight})
		if err != nil {
			return err
		}
		if *fMouseTiming && noxClient.Inp != nil {
			noxClient.Inp.EnableMouseTiming()
			if runtimeLogPath != "" {
				path := filepath.Join(filepath.Dir(runtimeLogPath), inputtrace.Filename)
				out, err := diagnostics.OpenLog(path)
				if errors.Is(err, os.ErrExist) && reportDir == "" {
					// An explicit -logs directory can be reused between runs.
					path = filepath.Join(filepath.Dir(path), time.Now().UTC().Format("20060102T150405.000000000Z")+"-"+inputtrace.Filename)
					out, err = diagnostics.OpenLog(path)
				}
				if err != nil {
					log.Warn("cannot record input trace", "err", err)
				} else {
					trace := inputtrace.New(out)
					noxClient.startMouseInputTrace(trace)
					log.Info("writing input trace", "path", path)
					defer func() {
						if err := trace.Close(); err != nil {
							log.Warn("cannot close input trace", "err", err)
						}
					}()
				}
			}
		}
		if *fFrameTiming > 0 {
			noxClient.frameTiming = newFrameTiming(log.Logger, *fFrameTiming)
			defer noxClient.frameTiming.close()
		}
		graphicsOwner := noxClient
		defer func() {
			if err := graphicsOwner.Close(); err != nil {
				gerr = errors.Join(gerr, fmt.Errorf("close graphics: %w", err))
			}
		}()
	}
	if *fWindow {
		smallWindowMode_699178 = false
		noxClient.UpdateFullScreen(-3)
	}
	if *fSWindow {
		smallWindowMode_699178 = true
		noxClient.UpdateFullScreen(-3)
	}
	if *fFullScreen {
		noxClient.UpdateFullScreen(-1)
	}
	if *fMinimize {
		*memmap.PtrUint32(0x5D4594, 805864) = 1
	}

	legacy.SetWorldDrawSuppressed_85B7C4(0)
	if !isDedicatedServer {
		noxClient.GameAddStateCode(client.StateMovies)
	}
	noxflags.ResetGame()
	noxflags.OnGameChange(func(f noxflags.GameFlag) {
		if f.Has(noxflags.GameServerSettings) {
			legacy.MarkServerSettingsDirty_40A670()
		}
	})
	noxflags.OnGameSet(func(f noxflags.GameFlag) {
		noxServer.Log.Debug("game flag set", "flag", f)
		legacy.Nox_xxx_guiChatShowHide_445730(noxflags.GetGame().Mode() != noxflags.GameModeChat)
		if f.Has(noxflags.GameSuddenDeath) && noxflags.HasGame(noxflags.GameHost) {
			noxServer.NetPrintLineToAll("Settings.c:SuddenDeathStart")
		}
	})
	noxflags.OnGameUnset(func(f noxflags.GameFlag) {
		noxServer.Log.Debug("game flag unset", "flag", f)
		if f.Has(noxflags.GameSuddenDeath) {
			noxServer.matchCountdownOverride_5D539C = false
		}
	})
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient)
	noxflags.SetEngine(noxflags.EngineSoftShadowEdge)
	legacy.ResetInternetGameFlag_43AF50()
	noxServer.SetTickRate(30)
	noxServer.SetInitialFrame()
	nox_ticks_reset_416D40()
	noxServer.SetUpdateFunc(nil)
	noxClient.SetDrawFunc(nil)
	noxServer.SetUpdateFunc2(nil)
	noxflags.SetGame(noxflags.GameModeArena)
	if *fNoLimit {
		useFrameLimit = false
	}
	if *fServer {
		nox_enable_audio = 0
		noxflags.SetEngine(noxflags.EngineNoRendering |
			noxflags.EngineNoTextRendering |
			noxflags.EngineNoFloorRendering)
	}
	if v := *fDrop; v != 0 {
		noxServer.NetStr.PacketDrop = v
	}
	if *fNoText {
		noxflags.SetEngine(noxflags.EngineNoTextRendering)
	}
	if *fLock {
		noxflags.SetEngine(noxflags.EngineLockResolution)
	}
	if *fSafe {
		noxflags.UnsetEngine(noxflags.EngineSoftShadowEdge)
		noxflags.SetEngine(noxflags.EngineWindowed)
		nox_enable_audio = 0
		legacyUnlockSurface = true
		*memmap.PtrUint32(0x5D4594, disableMMXOffset_699164) = 1
		nox_enable_threads = false
		mode := image.Point{
			X: noxDefaultWidth,
			Y: noxDefaultHeight,
		}
		noxClient.videoSetGameMode(mode)
		videoSetMenuMode(mode)
	}
	if *fNoAudio {
		nox_enable_audio = 0
	}
	if *fNoMMX {
		*memmap.PtrUint32(0x5D4594, disableMMXOffset_699164) = 1
	}
	if *fNoThreads {
		nox_enable_threads = false
	}
	if *fNoFloor {
		noxflags.SetEngine(noxflags.EngineNoFloorRendering)
	}
	if *fNoDraw {
		noxflags.SetEngine(noxflags.EngineNoRendering)
	}
	if v := *fPort; v > 0 {
		noxServer.SetServerPort(v)
	}
	if v := *fClientPort; v > 0 {
		setClientNetworkPort_40A410(v)
	}
	if *fNoSoft {
		noxflags.SetEngine(noxflags.EngineNoSoftLights)
	}
	if fname := *fRecord; fname != "" {
		if err := noxServer.startReplayRecording_4D3370(fname); err != nil {
			return err
		}
	} else if fname = *fReplay; fname != "" {
		if err := noxServer.openReplayPlayback_4D34C0(fname); err != nil {
			return err
		}
	}
	legacy.SetServerPlayerLimit_409F80(32)

	// manual spell cast timeout (in seconds)
	msmul := viper.GetFloat64(configManualSpellCastDelay)
	// manual spell cast timeout (in frames)
	spellTimeout = noxServer.SecToFramesF(msmul)

	if err := scanMapCatalog_4D07F0(noxServer.Log); err != nil {
		return fmt.Errorf("cannot find maps: %w", err)
	}
	keyBinding = keybind.New(noxClient.Strings())
	nox_xxx_mapSetDataDefault_416500()
	if err := readLegacyConfig_4317B0("nox.cfg", false); err != nil {
		return fmt.Errorf("failed to load config file: %w", err)
	}
	if env.IsE2E() {
		noxClient.videoSetGameMode(image.Point{X: 1024, Y: 768})
	} else {
		noxClient.videoSetGameMode(image.Point{
			X: viper.GetInt(configVideoWidth),
			Y: viper.GetInt(configVideoHeight),
		})
	}
	if err := gameexReadConfig("game_ex.cfg"); err != nil {
		return fmt.Errorf("failed to load gameex config file: %w", err)
	}
	clearInputSlotFrames_416190()
	noxServer.Rand.Reset()
	legacy.Nox_xxx_loadLook_415D50()
	legacy.Nox_xxx_loadModifyers_4158C0()
	initConsole(noxServer.Strings())
	legacy.InitRemoteConsoleGrants_4D11A0()
	if !isDedicatedServer {
		videoResizeView(image.Point{})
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
	if err := nox_xxx_loadAllBinFiles_415470(); err != nil {
		thingsLog.Println(err)
		return fmt.Errorf("failed to load bin files: %w", err)
	}
	if err := initializeClientInput_430190(); err != nil {
		return fmt.Errorf("failed to init input: %w", err)
	}
	if noxServer.Walls.Init() == 0 {
		return fmt.Errorf("failed to init map")
	}
	if legacy.Nox_xxx_tileAlloc_410F60_init() == 0 {
		return fmt.Errorf("failed to init tiles")
	}
	legacy.Nox_xxx_initSinCosTables_414C90()
	legacy.LoadMapCycle_4D0A30()
	platform.RandSeedTime()
	legacy.BuildQuestMapHistory_4D0E00()
	noxServer.NetList.Init()
	noxServer.NetXfer.Reset(common.MaxPlayers)
	noxServer.NetXfer.OnReceive(xferDataCallback)
	legacy.InitStartupPauseState_4134D0()
	if v := noxClient.Strings().Lang(); v == 6 || v == 8 {
		noxClient.r.SetBold(false)
	}
	legacy.RegisterPauseFocusCallbacks_413920()
	initScreenParticles_431390()
	mainloopNoSkip = *fNoSkip
	if host := *fRcon; host != "" {
		rconLog.Println("starting rcon at", host)
		rcon, err := NewRemoteConsole(host, execConsoleCmdAuthed, RconOptions{
			Pass: *fRconPass,
		})
		if err != nil {
			if !env.IsDevMode() {
				return err
			}
			rconLog.Println(err)
		} else {
			defer rcon.Close()
			consoleMux.Add(rcon)
			go func() {
				if err := rcon.Serve(); err != nil {
					rconLog.Println(err)
				}
			}()
		}
	}
	return loopFunc()
}

func RunArgs(args []string) error {
	return runArgs(args, func() error {
		noxClient.cmainLoop()
		return nil
	})
}

func RunServerArgs(args []string) error {
	return runArgs(args, func() error {
		return noxServer.MainLoop()
	})
}

type ErrExit int

func (e ErrExit) Error() string {
	return fmt.Sprintf("exit code: %d", int(e))
}

func nox_exit(exitCode int) {
	panic(ErrExit(exitCode))
}

func nox_xxx_gameGetScreenBoundaries_43BEB0_get_video_mode(w, h, d *int) {
	mode := noxClient.videoGetGameMode()
	if w != nil {
		*w = mode.X
	}
	if h != nil {
		*h = mode.Y
	}
	if d != nil {
		*d = 16
	}
}

func videoUpdateGameMode(mode image.Point) {
	noxClient.videoSetGameMode(mode)
	changeWindowedOrFullscreen()
}

func startOptionsMenuSlideOut_4AA9C0() int {
	legacy.Dialogs.ClearDialogRequest_44D8F0()
	if !env.IsE2E() {
		videoUpdateGameMode(guiOptionsRes)
	}
	writeLegacyConfig_433290("nox.cfg")
	legacy.ShellOptionsAnimation_7141C0().SetState(gui.AnimOut)
	gui.SetAnimGlobalState(gui.AnimOut)
	clientPlaySoundSpecial(sound.SoundShellSlideOut, 100)
	return 1
}

func cleanup() {
	slog.Info("cleanup")
	writeLegacyConfig_433290("nox.cfg")
	freeScreenParticles_4314D0()
	clearCoopPause_413960()
	legacy.ReleaseTextInputHelpers_431380()
	noxServer.Modif.FreeModifierDefinitions_413060()
	shutdownClientAudio_4311B0()
	noxClient.releaseFloorBuffer_430EC0()
	releaseKeyboardInput_430210()
	legacy.Nox_xxx_tileFree_410FC0_free()
	noxServer.Walls.Free()
	freeVideoBag_42F4D0()
	legacy.ResetFocusCallbacks_42EDC0()
	noxClient.ctrl.Reset()
	Nox_strman_free_410020()
	noxServer.NetList.Free()
	legacy.ClearRemoteConsoleGrants_4D11D0()
	legacy.ClearMapCycle_4D0DA0()
	noxServer.NetXfer.Reset(common.MaxPlayers)
	legacy.FreeMapList_4D0970()
	ail.Shutdown()
}

func shutdownClientAudio_4311B0() {
	drainMusicPlayback_43DCC0()
	stopClientPlayback_4312B0()
	shutdownMusicPlayback_43D970()
	legacy.Dialogs.ShutdownDialogAudio_44D8C0()
	legacy.ReleaseAudioEventService_451970()
	if legacySoundBank_6991F0 != nil {
		legacySoundBank_6991F0.Free()
		legacySoundBank_6991F0 = nil
	}
	shutdownNativeAudio()
	legacy.ReleasePlaybackAudioContext_431270()
	// GAME.EXE 00486F80 destroys contexts before devices and clears the ready word.
	if audioRuntimeReady_6F7B0C != 0 {
		legacy.DestroyAllAudioContexts_4875F0()
		legacy.DestroyAllAudioDevices_4870A0()
		audioRuntimeReady_6F7B0C = 0
	}
}

func stopClientPlayback_4312B0() {
	legacy.StopPlaybackAudioVoices_431290()
	legacy.Dialogs.ClearDialogRequest_44D8F0()
	legacy.QueueMusicStop_43D990()
}

func shutdownMusicPlayback_43D970() {
	if legacy.MusicInitialized_69BA68() != 0 {
		drainMusicPlayback_43DCC0()
		legacy.SetMusicInitialized_69BA68(0)
	}
}

func drainMusicPlayback_43DCC0() {
	if legacy.MusicEnabledFlag_59DBE4() == 0 {
		return
	}
	if legacy.MusicInitialized_69BA68() == 0 {
		return
	}
	legacy.QueueMusicStop_43D990()
	if env.IsE2EVirtualTime() {
		// The virtual clock stops at the final quit event. Close the stream
		// so teardown can finish with a fade still pending.
		legacy.MusicModule.CloseMusicStream_43D650()
		legacy.SetMusicPlaybackPhase_69BA70(music.PlaybackIdle)
		return
	}
	for legacy.MusicPlaybackPhase_69BA70() != music.PlaybackIdle {
		if legacy.MusicPlaybackPhase_69BA70() == music.PlaybackPaused {
			legacy.MusicModule.CloseMusicStream_43D650()
			legacy.SetMusicPlaybackPhase_69BA70(music.PlaybackIdle)
		}
		noxClient.updateClientAudio_4312C0()
	}
}
