package opennox

import (
	"errors"
	"fmt"
	"image"
	"log/slog"
	"net/http"
	_ "net/http/pprof"
	"os"
	"path/filepath"
	"strings"
	"time"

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

// recoverGameExit must be deferred directly by runArgs. Only the game's
// explicit exit signal becomes a return value.
func recoverGameExit(result *error) {
	switch r := recover().(type) {
	case ErrExit:
		if r != 0 {
			*result = r
		}
	case nil:
		// Keep the ordinary return value.
	default:
		panic(r)
	}
}

func runArgs(args []string, loopFunc func() error) (gerr error) {
	defer recoverGameExit(&gerr)
	options, err := parseStartupOptions(args)
	if err != nil {
		return err
	}
	log := log.NewSlog(slog.Default())
	reportDir := os.Getenv(diagnostics.SessionDirEnv)
	var runtimeLogPath string
	if !env.IsE2E() || reportDir != "" {
		if path, finish, err := openRuntimeLog(options.logsDir, reportDir); err != nil {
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
	if env.IsDevMode() || version.IsDev() || env.IsE2E() || options.pprofHost != "" {
		go func() {
			host := options.pprofHost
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
	restoreGameFlags := noxflags.BindGameFlagState(&noxServer.GameFlags, &noxServer.ServerRuleWords().Dirty_5D5360)
	defer restoreGameFlags()
	noxClient, err = NewClient(log.Logger, noxConsole, noxServer)
	if err != nil {
		return err
	}
	if err := readConfig(options.configFile); err != nil {
		return fmt.Errorf("cannot read config: %w", err)
	}
	if reportDir != "" || viper.GetBool(configDiagnosticsEnabled) {
		if !options.frameTimingSet {
			options.frameTiming = 40 * time.Millisecond
		}
		if !options.mouseTimingSet {
			options.mouseTiming = true
		}
		log.Info("diagnostic timing enabled", "slow_frame", options.frameTiming, "mouse", options.mouseTiming)
	}
	if reportDir != "" {
		mode := "configured"
		switch {
		case options.fullscreen:
			mode = "fullscreen"
		case options.smallWindow:
			mode = "small window"
		case options.window:
			mode = "windowed"
		}
		language := languageEnglish
		if strings.EqualFold(strings.TrimSpace(viper.GetString(configGameLanguage)), languageKorean) {
			language = languageKorean
		}
		if err := diagnostics.SaveSettings(reportDir, diagnostics.Settings{
			VideoWidth: viper.GetInt(configVideoWidth), VideoHeight: viper.GetInt(configVideoHeight),
			DisplayMode: mode, Language: language, AudioDisabled: options.noAudio || options.safeMode || options.serverOnly,
			MouseTiming: options.mouseTiming, SlowFrameMillis: options.frameTiming.Milliseconds(),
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
		options.noFrameLimit = e2eFrameLimitDisabled(options.noFrameLimit)
		mainloopHook = e2eRun
	}
	if err := selectStartupDataPath(options.dataPath); err != nil {
		return err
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
	isServer = options.autoServer
	isServerQuest = options.autoQuest
	serverExec = strings.Split(options.autoExec, ";")
	noxClient.language, err = loadGameLanguage(noxServer.Strings(), datapath.Data(), languagePreference, log.Logger)
	if err != nil {
		return fmt.Errorf("failed to load strings file: %w", err)
	}
	noxClient.language.preferOriginalEnglishFont = preferOriginalEnglishFont
	if !options.serverOnly && !options.noDraw {
		err = noxClient.initSeat(image.Point{X: noxDefaultWidth, Y: noxDefaultHeight})
		if err != nil {
			return err
		}
		if options.mouseTiming && noxClient.Inp != nil {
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
		if options.frameTiming > 0 {
			noxClient.frameTiming = newFrameTiming(log.Logger, options.frameTiming)
			defer noxClient.frameTiming.close()
		}
		graphicsOwner := noxClient
		defer func() {
			if err := graphicsOwner.Close(); err != nil {
				gerr = errors.Join(gerr, fmt.Errorf("close graphics: %w", err))
			}
		}()
	}
	applyStartupWindowOptions(options)

	legacy.SetWorldDrawSuppressed_85B7C4(0)
	if !isDedicatedServer {
		noxClient.GameAddStateCode(client.StateMovies)
	}
	noxflags.ResetGame()
	noxflags.OnGameSet(func(f noxflags.GameFlag) {
		noxServer.Log.Debug("game flag set", "flag", f)
		legacy.Nox_xxx_guiChatShowHide_445730(noxflags.GetGame().Mode() != noxflags.GameModeChat)
		if f.Has(noxflags.GameSuddenDeath) && noxflags.HasGame(noxflags.GameHost) {
			noxServer.NetPrintLineToAll("Settings.c:SuddenDeathStart")
		}
	})
	noxflags.OnGameUnset(func(f noxflags.GameFlag) {
		noxServer.Log.Debug("game flag unset", "flag", f)
	})
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient)
	noxflags.SetEngine(noxflags.EngineSoftShadowEdge)
	legacy.ResetInternetGameFlag_43AF50()
	noxServer.SetTickRate(30)
	noxServer.SetInitialFrame()
	noxServer.ResetFrameClock_416D40()
	noxServer.SetUpdateFunc(nil)
	noxClient.SetClientIdleDrawCallback_43DE20(nil)
	noxServer.SetMainLoopCallback_43DE40(nil)
	noxflags.SetGame(noxflags.GameModeArena)
	if options.noFrameLimit {
		useFrameLimit = false
	}
	if options.serverOnly {
		nox_enable_audio = 0
		noxflags.SetEngine(noxflags.EngineNoRendering |
			noxflags.EngineNoTextRendering |
			noxflags.EngineNoFloorRendering)
	}
	if v := options.packetDrop; v != 0 {
		noxServer.NetStr.PacketDrop = v
	}
	if options.noText {
		noxflags.SetEngine(noxflags.EngineNoTextRendering)
	}
	if options.lockResolution {
		noxflags.SetEngine(noxflags.EngineLockResolution)
	}
	if options.safeMode {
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
		noxClient.setConfiguredGameResolution(mode)
		videoSetMenuMode(mode)
	}
	if options.noAudio {
		nox_enable_audio = 0
	}
	if options.noMMX {
		*memmap.PtrUint32(0x5D4594, disableMMXOffset_699164) = 1
	}
	if options.noThreads {
		nox_enable_threads = false
	}
	if options.noFloor {
		noxflags.SetEngine(noxflags.EngineNoFloorRendering)
	}
	if options.noDraw {
		noxflags.SetEngine(noxflags.EngineNoRendering)
	}
	if v := options.serverPort; v > 0 {
		noxServer.SetServerPort(v)
	}
	if v := options.clientPort; v > 0 {
		setClientNetworkPort_40A410(v)
	}
	if options.noSoftLights {
		noxflags.SetEngine(noxflags.EngineNoSoftLights)
	}
	if fname := options.recordFile; fname != "" {
		if err := noxServer.startReplayRecording_4D3370(fname); err != nil {
			return err
		}
	} else if fname = options.replayFile; fname != "" {
		if err := noxServer.openReplayPlayback_4D34C0(fname, options.oldReplayInput); err != nil {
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
	resetServerSettingsDefaults_416500()
	if err := readLegacyConfig_4317B0("nox.cfg", false); err != nil {
		return fmt.Errorf("failed to load config file: %w", err)
	}
	if env.IsE2E() {
		noxClient.setConfiguredGameResolution(image.Point{X: 1024, Y: 768})
	} else {
		noxClient.setConfiguredGameResolution(image.Point{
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
	if err := loadStartupMedia(); err != nil {
		return err
	}
	if err := loadGameDataFiles_415470(); err != nil {
		thingsLog.Println(err)
		return fmt.Errorf("failed to load bin files: %w", err)
	}
	if err := initializeClientInput_430190(); err != nil {
		return fmt.Errorf("failed to init input: %w", err)
	}
	if noxServer.Walls.Init() == 0 {
		return fmt.Errorf("failed to init map")
	}
	noxServer.Floor.Init()
	legacy.Nox_xxx_initSinCosTables_414C90()
	legacy.LoadMapCycle_4D0A30()
	legacy.BuildQuestMapHistory_4D0E00()
	noxServer.NetList.Init()
	noxServer.NetXfer.Reset(common.MaxPlayers)
	noxServer.NetXfer.OnReceive(xferDataCallback)
	legacy.InitStartupPauseState_4134D0()
	legacy.RegisterPauseFocusCallbacks_413920()
	initScreenParticles_431390()
	mainloopNoSkip = options.noFrameSkip
	if host := options.rconHost; host != "" {
		rconLog.Println("starting rcon at", host)
		rcon, err := NewRemoteConsole(host, execConsoleCmdAuthed, RconOptions{
			Pass: options.rconPass,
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
	defer legacy.CancelWOLGameresUpload()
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

// GAME.EXE VA 0x43BEB0, PE32 file offset 0x03BEB0.
func queryGameVideoMode_43BEB0(width, height, depth *int) {
	mode := noxClient.configuredGameResolution()
	if width != nil {
		*width = mode.X
	}
	if height != nil {
		*height = mode.Y
	}
	if depth != nil {
		*depth = 16
	}
}

func videoUpdateGameMode(mode image.Point) {
	noxClient.setConfiguredGameResolution(mode)
	syncLegacyConfigWindowMode()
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
	legacy.FreeWorldFloorTiles_410FC0(noxServer.Server)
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
