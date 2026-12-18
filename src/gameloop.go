package opennox

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/env"
	"github.com/opennox/libs/log"
	"github.com/opennox/libs/platform"

	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/serial"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var (
	debugMainloop                       = os.Getenv("NOX_DEBUG_MAINLOOP") == "true"
	scriptMusicScopePushed              bool
	gameConnectionAccepted_4017F5       bool   // GAME.EXE keeps the accepted connection in ESI.
	mainloopContinue                    = true // nox_continue_mainloop_93196
	menuOrHostLoopEnabled_59DC10        = true // GAME.EXE VA 0x59DC10, PE32 file offset 0x19DC10.
	initialGameplayStateSwitched_611CE0 bool   // GAME.EXE 00413809 sets the one-time transition gate.
	mainloopStopError                   bool
	mainloopNoSkip                      bool
	useFrameLimit                       = true
	mainloopHook                        func()
)

func nox_client_getIntroScreenDuration_44E3B0() int {
	if env.IsE2EVirtualTime() {
		return 10
	}
	return 25
}

func nox_client_getBriefDuration() int {
	if env.IsE2EVirtualTime() {
		return 10
	} else if env.IsDevMode() {
		return 3000
	}
	return 15000
}

// setMenuOrHostLoopEnabled_43DDD0 controls whether the outer loop returns to
// the menu or starts another host session. GAME.EXE PE32 file offset 0x03DDD0.
func setMenuOrHostLoopEnabled_43DDD0(enabled int) {
	if debugMainloop {
		log.Println("setMenuOrHostLoopEnabled_43DDD0 =", enabled)
	}
	menuOrHostLoopEnabled_59DC10 = enabled != 0
}

func setEnableFrameLimit(enable bool) {
	useFrameLimit = enable
}

func nox_game_exit_xxx_43DE60() {
	if debugMainloop {
		log.Println("nox_game_exit_xxx_43DE60")
	}
	mainloopContinue = false
	setClientConnected_43C720(false)
}

func nox_game_exit_xxx2() {
	noxTelnet.stop()
	setMenuOrHostLoopEnabled_43DDD0(0)
	nox_game_exit_xxx_43DE60()
}

const gameFrameInterval = time.Second / 30

const (
	joinedInputPoll         = 2 * time.Millisecond
	joinedInputAdvance      = gameFrameInterval / 2
	joinedSnapshotMargin    = 3 * time.Millisecond
	joinedSnapshotMaxMargin = 20 * time.Millisecond
	joinedMarginIncrease    = 750 * time.Microsecond
	joinedMarginDecrease    = 250 * time.Microsecond
	joinedFramePhaseStep    = time.Millisecond
	joinedFramePacingSlack  = 3 * time.Millisecond
	joinedPresentLead       = 7 * time.Millisecond
	joinedPresentRateRange  = time.Millisecond
	joinedPresentPhaseStep  = 500 * time.Microsecond
	joinedPresentSpin       = 500 * time.Microsecond
	joinedSnapshotWait      = 1500 * time.Microsecond
	joinedDrawReserve       = 250 * time.Microsecond
	joinedDrawBudgetDecay   = 250 * time.Microsecond
)

func nextFrameDeadline(previous, now time.Duration) time.Duration {
	// Carry small timer overruns into the next frame. Rebase after a missed
	// interval so a long stall does not cause a run of catch-up frames.
	if previous == 0 || now >= previous+gameFrameInterval {
		return now + gameFrameInterval
	}
	return previous + gameFrameInterval
}

type localHostFramePacing struct {
	started        time.Duration
	deadline       time.Duration
	lastPresent    time.Duration
	lastUploadCost time.Duration
	uploadEstimate time.Duration
}

func (p *localHostFramePacing) start(now time.Duration) {
	p.started = now
	p.deadline = nextFrameDeadline(p.deadline, now)
}

func (p *localHostFramePacing) presentDelay(now time.Duration) time.Duration {
	if p.lastPresent == 0 {
		return 0
	}
	const minPresentInterval = gameFrameInterval - 5*time.Millisecond
	delay := max(0, p.lastPresent+minPresentInterval-now-p.uploadEstimate)
	if delay > 0 {
		// Shift the tick schedule with the delayed draw. The next tick can
		// then sample input at its usual point before presenting.
		p.deadline = max(p.deadline, p.started+delay+gameFrameInterval)
	}
	return delay
}

func (p *localHostFramePacing) recordPresent(started, finished time.Duration) {
	cost := finished - started
	if p.lastPresent != 0 {
		// One slow upload should not inflate the expected cost of the next one.
		p.uploadEstimate = min(p.lastUploadCost, cost)
	}
	p.lastUploadCost = cost
	p.lastPresent = finished
}

type joinedPresentationPacing struct {
	deadline       time.Time
	lastPresent    time.Time
	drawStarted    time.Time
	drawBudget     time.Duration
	snapshotMargin time.Duration
}

func (p *joinedPresentationPacing) nextBuild(now, arrival time.Time, interval, margin time.Duration) time.Time {
	next := p.deadline.Add(interval)
	if !arrival.IsZero() {
		if p.snapshotMargin == 0 {
			p.snapshotMargin = joinedSnapshotMargin
		}
		// Grow headroom across several slots and shed it slowly. Treat this
		// change separately from phase alignment so a whole tick stays paired
		// even if the target margin increases suddenly.
		change := max(-joinedMarginDecrease, min(joinedMarginIncrease, margin-p.snapshotMargin))
		p.snapshotMargin += change
		next = next.Add(change)
		// Reserve time for drawing after the expected state has arrived.
		// Follow slow clock drift without copying packet jitter to the screen.
		offset := arrival.Add(p.snapshotMargin).Sub(next.Add(-joinedPresentLead))
		step := joinedFramePhaseCorrection(offset, interval)
		next = next.Add(max(-joinedPresentPhaseStep, min(joinedPresentPhaseStep, step)))
	}
	if !p.lastPresent.IsZero() {
		earliest := p.lastPresent.Add(gameFrameInterval - joinedFramePacingSlack)
		if next.Before(earliest) {
			next = earliest
		}
	}
	if !next.After(now) {
		// A wholly missed slot should start preparing immediately.
		next = now.Add(joinedPresentLead)
	}
	p.deadline = next
	return next.Add(-joinedPresentLead)
}

func (p *joinedPresentationPacing) snapshotDeadline(now time.Time) time.Time {
	// Leave room to apply the snapshot and prepare the frame before its slot.
	reserve := max(joinedPresentLead-joinedSnapshotWait, p.drawBudget+joinedDrawReserve)
	deadline := p.deadline.Add(-reserve)
	if limit := now.Add(joinedSnapshotWait); limit.Before(deadline) {
		deadline = limit
	}
	return deadline
}

func (p *joinedPresentationPacing) recordPreparation(now time.Time) {
	if p.drawStarted.IsZero() {
		return
	}
	// Account for expensive frames promptly and let the budget fall back
	// gradually. A single stall should only suppress the wait briefly.
	cost := min(now.Sub(p.drawStarted), joinedPresentLead+joinedSnapshotWait)
	p.drawBudget = max(cost, p.drawBudget-joinedDrawBudgetDecay)
	p.drawStarted = time.Time{}
}

func localHostInGame() bool {
	const playing = noxflags.GameHost | noxflags.GameClient | noxflags.GameSessionLoopActive
	return noxflags.GetGame().HasAll(playing) && !noxflags.HasEngine(noxflags.EngineNoRendering)
}

func localHostPacingActive() bool {
	return useFrameLimit && localHostInGame() && gameGetPlayState() == 3 && nox_client_isConnected() &&
		menuShellActive_69B5B0 == 0 && !noxflags.HasGame(noxflags.GamePause) &&
		!noxflags.HasEngine(noxflags.EngineReplayRead|noxflags.EngineReplayWrite) && !env.IsE2EVirtualTime()
}

func (c *Client) usesLocalHostPacing() bool {
	return c.hostFramePacing.deadline != 0 && localHostPacingActive()
}

func joinedClientPacingActive() bool {
	const playing = noxflags.GameClient | noxflags.GameSessionLoopActive
	return noxflags.GetGame()&(playing|noxflags.GameHost) == playing &&
		!noxflags.HasEngine(noxflags.EngineNoRendering) && nox_client_isConnected()
}

func (c *Client) usesJoinedFramePacing() bool {
	return useFrameLimit && c.joinedFrameDeadline != 0 && joinedClientPacingActive()
}

func (c *Client) prepareFrameLimit() {
	c.srv.SetRateLimit(30)
	if localHostPacingActive() {
		c.hostFramePacing.start(platform.Ticks())
	} else if c.hostFramePacing.deadline != 0 {
		c.hostFramePacing = localHostFramePacing{}
		if localHostInGame() {
			// Start the legacy frame clock from the current tick when handing pacing back to it.
			nox_ticks_reset_416D40()
		}
	}
	if !useFrameLimit || !joinedClientPacingActive() {
		c.joinedFrameDeadline = 0
		c.joinedDrawStarted = 0
		c.joinedDrawDeadline = time.Time{}
		c.joinedPresentation = joinedPresentationPacing{}
		return
	}
	c.joinedFrameDeadline = nextFrameDeadline(c.joinedFrameDeadline, platform.Ticks())
}

func (c *Client) canAdvanceJoinedFrame() bool {
	if c.Client == nil || c.Inp == nil || c.GUI == nil || c.Conn == nil ||
		gameGetPlayState() != 3 || menuShellActive_69B5B0 != 0 || c.mapsend.Downloading() ||
		noxflags.HasGame(noxflags.GameRoundEnded|noxflags.GamePause) ||
		noxflags.HasEngine(noxflags.EngineReplayRead|noxflags.EngineReplayWrite) || env.IsE2EVirtualTime() {
		return false
	}
	modal := c.GUI.StackHead()
	return c.GUI.Focused() == nil && c.GUI.Captured() == nil &&
		(modal == nil || modal == c.guiFPS.win)
}

func joinedFramePhaseCorrection(offset, interval time.Duration) time.Duration {
	// Use the nearest slot in the server's cadence. Correct the phase a
	// little at a time so a delayed packet cannot move a whole draw slot.
	offset %= interval
	if offset > interval/2 {
		offset -= interval
	} else if offset < -interval/2 {
		offset += interval
	}
	return max(-joinedFramePhaseStep, min(joinedFramePhaseStep, offset))
}

func (c *Client) waitForJoinedFrame() {
	c.joinedDrawDeadline = time.Time{}
	now := platform.Ticks()
	target := c.joinedFrameDeadline - now
	interactive := c.canAdvanceJoinedFrame()
	wall := time.Now()
	interval := gameFrameInterval
	var arrival time.Time
	var margin time.Duration
	if interactive {
		var period, variation time.Duration
		arrival, period, variation = c.Conn.GameFrameEstimate(wall)
		if !arrival.IsZero() {
			// Follow sustained rate differences near 30 Hz so the playout
			// margin does not drain while every slot is correcting its phase.
			interval += max(-joinedPresentRateRange, min(joinedPresentRateRange, period-interval))
			// Allow more time for variable arrivals while keeping the added
			// playout delay well below one server tick.
			margin = min(joinedSnapshotMaxMargin, joinedSnapshotMargin+4*variation)
		}
	}
	if interactive && !c.joinedPresentation.deadline.IsZero() {
		target = c.joinedPresentation.nextBuild(wall, arrival, interval, margin).Sub(wall)
	} else {
		c.joinedPresentation = joinedPresentationPacing{}
		if !arrival.IsZero() {
			target += joinedFramePhaseCorrection(arrival.Add(joinedSnapshotMargin).Sub(wall)-target, interval)
		}
		if c.joinedDrawStarted != 0 {
			target = max(target, c.joinedDrawStarted+gameFrameInterval-joinedFramePacingSlack-now)
		}
	}
	c.joinedFrameDeadline = now + target
	if target <= 0 || !interactive {
		c.srv.LoopSleep(target)
		return
	}
	deadline := wall.Add(target)
	c.srv.LoopSleep(time.Until(deadline) - joinedInputAdvance)
	for {
		dt := time.Until(deadline)
		if dt <= 0 {
			return
		}
		if !joinedClientPacingActive() || !c.canAdvanceJoinedFrame() {
			c.srv.LoopSleep(dt)
			return
		}
		if c.Inp.PollPendingControls() || !mainloopContinue {
			// The next frame can send controls early. Its draw still uses
			// the scheduled slot and whatever server state has arrived then.
			c.joinedDrawDeadline = deadline
			return
		}
		c.srv.LoopSleep(min(time.Until(deadline), joinedInputPoll))
	}
}

func (c *Client) waitForJoinedDraw() {
	deadline := c.joinedDrawDeadline
	c.joinedDrawDeadline = time.Time{}
	if !useFrameLimit || !mainloopContinue {
		return
	}
	if !deadline.IsZero() {
		c.srv.WaitForDraw(time.Until(deadline))
	}
	c.joinedDrawStarted = platform.Ticks()
	p := &c.joinedPresentation
	if !c.usesJoinedFramePacing() || !c.canAdvanceJoinedFrame() {
		return
	}
	started := time.Now()
	if p.deadline.IsZero() {
		p.deadline = started.Add(joinedPresentLead)
	} else if deadline := p.snapshotDeadline(started); deadline.After(started) {
		c.Conn.WaitForGameFrame(deadline)
		started = time.Now()
	}
	p.drawStarted = started
}

func (c *Client) mainloopFrameLimit() {
	if !useFrameLimit {
		return
	}
	if c.usesJoinedFramePacing() {
		c.waitForJoinedFrame()
		return
	}
	if c.usesLocalHostPacing() {
		c.srv.LoopSleep(c.hostFramePacing.deadline - platform.Ticks())
		return
	}
	if localHostInGame() {
		// Award/book effects freeze the server frame, so its synchronization
		// deadline cannot pace rendering while gameplay is paused.
		if noxflags.HasGame(noxflags.GamePause) {
			c.srv.RateWait()
			return
		}
		if noxflags.HasEngine(noxflags.EnginePause) {
			return
		}
		if dt := nox_ticks_getNext(); dt > 0 {
			c.srv.LoopSleep(dt)
		}
		return
	}
	noxServer.RateWait()
}

func mainloopStop() {
	mainloopStopError = true
}

type clientLoopPhase uint8

const (
	clientLoopMenu clientLoopPhase = iota
	clientLoopGame
)

func (c *Client) mainloop_43E290() {
	if debugMainloop {
		log.Printf("mainloop_43E290 (%s)\n", caller(1))
		defer func() {
			log.Printf("mainloop_43E290 exit (%s -> %s)\n", caller(1), caller(2))
		}()
	}
	phase := clientLoopMenu
	timing := c.beginClientLoopPhase()
	for mainloopContinue && !mainloopStopError {
		legacy.PumpWOLNetUtil_40DF90()
		c.westwoodJoin.applyRoundID()
		if c.runClientFrame(timing) {
			continue
		}
		if timing != nil {
			timing.reset()
		}

		if phase == clientLoopGame {
			if debugMainloop {
				log.Println("MAINLOOP_EXIT")
			}
			if err := mainloopReset(); err != nil {
				log.Println("mainloopReset:", err)
				continue
			}
			if c.prepareClientMenuLoop() {
				phase = clientLoopMenu
				timing = c.beginClientLoopPhase()
			}
			continue
		}

		if !menuOrHostLoopEnabled_59DC10 || mainloopStopError {
			cleanup()
			nox_exit(0)
		}
		again, err := mainloopConnectOrHost()
		if err != nil {
			log.Println(err)
			if again && c.prepareClientMenuLoop() {
				timing = c.beginClientLoopPhase()
			}
			continue
		}
		if again {
			phase = clientLoopGame
			timing = c.beginClientLoopPhase()
		}
	}
}

func (c *Client) beginClientLoopPhase() *frameTiming {
	mainloopStopError = false
	mainloopContinue = true
	menuOrHostLoopEnabled_59DC10 = true
	c.resetClientFramePacing()
	c.pendingGameResolution = image.Point{}
	timing := c.frameTiming
	if timing != nil {
		timing.reset()
	}
	c.srv.mainloopInit()
	c.mapsend.setDownloadInProgress_4AB560(false)
	return timing
}

func (c *Client) resetClientFramePacing() {
	c.hostFramePacing = localHostFramePacing{}
	c.joinedFrameDeadline = 0
	c.joinedDrawStarted = 0
	c.joinedDrawDeadline = time.Time{}
	c.joinedPresentation = joinedPresentationPacing{}
}

// runClientFrame advances the current phase. GAME.EXE validates the announced
// map at PE32 file offset 0x03E2D3 before processing the frame input.
func (c *Client) runClientFrame(timing *frameTiming) bool {
	if timing != nil {
		timing.current = frameTimingStages{started: time.Now()}
	}
	// Paced play already services loop hooks and UDP between frames.
	readyOnly := c.usesLocalHostPacing() || c.usesJoinedFramePacing() && c.canAdvanceJoinedFrame()
	c.srv.mainloopPre(readyOnly)

	if c.mapsend.Downloading() {
		if timing != nil {
			timing.reset()
		}
		c.resetClientFramePacing()
		if done, err := c.pollMapDownload_4AB609(false); !done {
			return true
		} else if err != nil {
			log.Println(err)
			mainloopContinue = false
			menuOrHostLoopEnabled_59DC10 = false
			if debugMainloop {
				log.Println("mapDownloadLoop exit")
			}
			return false
		}
	} else if err := c.changeClientMap_43DEB0(); err != nil {
		if err != ErrMapDownload {
			gameLog.Println("change game map:", err)
		}
		if c.mapsend.Downloading() {
			return true
		}
		mainloopContinue = false
		menuOrHostLoopEnabled_59DC10 = false
		if debugMainloop {
			log.Println("nox_xxx_gameChangeMap_43DEB0 exit")
		}
		return false
	}
	c.prepareFrameLimit()
	c.processInput()
	if err := c.applyPendingGameResolution(); err != nil {
		videoLog.Printf("cannot restore game resolution: %v", err)
		mainloopStopError = true
		return false
	}
	c.switchInitialGameplayState_413800()

	var serverStarted time.Time
	if timing != nil {
		if c.frameTimingActive() {
			serverStarted = time.Now()
		} else {
			timing.reset()
		}
	}
	if !c.srv.Update() {
		return false
	}
	if !serverStarted.IsZero() {
		timing.current.serverUpdate = time.Since(serverStarted)
	}
	if !c.Update() {
		return false
	}

	c.mainloopFrameLimit()
	return mainloopContinue && !mainloopStopError
}

func (s *Server) mainloopInit() {
	*memmap.PtrUint32(0x5D4594, nextServerRulesPublishFrameOffset_69BAA4) = s.SecToFrames(60)
}

func (s *Server) mainloopPre(readyOnly bool) {
	cntMainloop.Inc()
	if mainloopHook != nil {
		mainloopHook()
	}
	if readyOnly {
		s.RunReadyLoopHooks()
	} else {
		s.RunLoopHooks()
	}
}

func (s *Server) MainLoop() error {
	return s.runDedicatedServer(dedicatedServerStartup{
		loadGameData: loadServerStartupData_4D1630,
		startSession: s.startServerSession_4D1660,
		loadFirstMap: s.loadFirstServerMap_4D17F0,
	})
}

type dedicatedServerStartup struct {
	loadGameData func() int
	startSession func() error
	loadFirstMap func() error
}

func (s *Server) runDedicatedServer(startup dedicatedServerStartup) error {
	recording := noxflags.HasEngine(noxflags.EngineReplayWrite)
	playing := noxflags.HasEngine(noxflags.EngineReplayRead)
	if recording {
		defer s.stopReplayRecording_4D33B0()
	}
	quest := isServerQuest
	var initial replayInitialPlayer
	if playing {
		defer func() {
			if replay.playbackReader != nil {
				s.stopReplayPlayback_4D3530()
			}
		}()
		var err error
		initial, err = readReplayInitialPlayer(replay.playbackReader)
		if err != nil {
			return err
		}
		if !initial.dedicated() {
			return errors.New("recording is missing dedicated replay startup information")
		}
		replay.playbackOpenNoxInput = true
		quest = initial.options.JoinFlags&replayQuestHost != 0
	}
	noxflags.SetGame(noxflags.GameHost)
	noxflags.SetGame(noxflags.GameOnline)
	// Match startServer so ordinary multiplayer spells/abilities are awarded.
	noxflags.SetEngine(noxflags.EngineAdmin)
	noxflags.UnsetEngine(noxflags.EngineGodMode)
	s.initDedicatedHostQuest(quest)
	s.setCurrentMapFilename_409D70("so_beach.map")
	setVersionCode(NOX_CLIENT_VERS_CODE)
	// RunServerArgs bypasses the menu/startServer path. Initialize the same
	// balance, class stats, abilities and monster data before accepting players.
	if startup.loadGameData() == 0 {
		return errors.New("failed to initialize dedicated-server game data")
	}
	s.Rand.Reset()
	s.SetInitialFrame()
	if err := startup.startSession(); err != nil {
		return err
	}
	if playing {
		s.Rand.Logic.Reset(int(initial.logicIndex))
		if err := s.readDedicatedReplayMapStart(); err != nil {
			return err
		}
	} else if recording {
		options := PlayerOpts{JoinFlags: replayNoLocalPlayer}
		if quest {
			options.JoinFlags |= replayQuestHost
		}
		if err := s.syncReplayPlayerOptions_4D3860(&options); err != nil {
			return fmt.Errorf("record dedicated replay options: %w", err)
		}
		if err := s.prepareReplayMapStart_4D38D0(); err != nil {
			return fmt.Errorf("record dedicated replay map: %w", err)
		}
	}
	//if err := initGameSession435CC0(); err != nil {
	//	return err
	//}
	if err := startup.loadFirstMap(); err != nil {
		return err
	}
	legacy.PrepareWOLServerPosting_43AA70()
	initDedicatedHostSettings(legacy.RefreshGameSettings_4161E0)
	execGameStartupCommands(context.Background())
	s.mainloopInit()
	// Console exit and the normal server shutdown path clear this flag too.
	// The dedicated loop must honor it just like the client-host loop does.
	for mainloopContinue && !mainloopStopError {
		s.mainloopPre(false)

		s.SetRateLimit(30)
		if !s.Update() {
			break
		}
		s.RateWait()
	}
	if recording {
		return s.recordReplaySessionEnd_4D39B0()
	}
	if playing {
		return replay.playbackError
	}
	return nil
}

func mainloopConnectOrHost() (again bool, _ error) {
	legacy.PushScriptMusicScope_43DB60()
	legacy.QueueMusicStop_43D990()
	scriptMusicScopePushed = true
	serviceAudioDuringBlockingWork_43F140(800)
	defer func() {
		if !again {
			serviceDigitalAudio_43F1A0()
		}
	}()
	noxServer.Rand.Reset()
	noxServer.SetInitialFrame()
	if gameConnectionAccepted_4017F5 {
		if debugMainloop {
			log.Println("CONNECT_RESULT_OK retry")
		}
		err := enterConnectedGameplay_4017F5()
		return true, err
	}
	if noxflags.HasGame(noxflags.GameHost) {
		if err := noxServer.startServerSession_4D1660(); err != nil {
			return false, err
		}
	}
	if !initializeClientSession_4357D0(mainloopNoSkip) {
		return false, nil
	}
	if noxflags.HasGame(noxflags.GameHost) && noxflags.HasGame(noxflags.GameMapGeneration) && noxflags.HasEngine(noxflags.EngineGenerateMapAtStartup) {
		legacy.InitializeMapgenAreaArchive_4D39F0(datapath.Data())
		if legacy.Nox_xxx_mapGenStart_4D4320() == 0 {
			noxServer.resetServerMapState_4D12E0(legacy.MapCleanupDiscardPlayerState)
			return false, nil
		}
		noxServer.releaseMapgenStaging_4D3C30()
		noxflags.UnsetGame(noxflags.GameMapGeneration)
	}
	err := establishGameSession_435A10()
	return true, err
}

func mainloopReset() error {
	if debugMainloop {
		log.Println("mainloopReset")
	}
	noxflags.UnsetGame(noxflags.GameSessionLoopActive)
	noxflags.UnsetGame(noxflags.GameModeMask | noxflags.GameIndividualLadder | noxflags.GameClanLadder)
	noxflags.UnsetGame(noxflags.GameMapChangePending | noxflags.GameMapDownloadPending)
	serviceAudioDuringBlockingWork_43F140(300)
	legacy.QueueMusicStop_43D990()
	_ = noxServer.recordReplaySessionEnd_4D39B0()
	if noxflags.HasGame(noxflags.GameHost) {
		legacy.ResetPlayersAtRoundExit_4D23C0()
	}
	if noxflags.HasGame(noxflags.GameClient) {
		noxClient.teardownClientSession_435EB0()
	}
	if err := gameUpdateVideoMode(true); err != nil {
		serviceDigitalAudio_43F1A0()
		if debugMainloop {
			log.Printf("gameUpdateVideoMode: %v (%s)", err, caller(0))
		}
		return err
	}
	gameConnectionAccepted_4017F5 = false
	if noxflags.HasGame(noxflags.GameHost) {
		noxServer.closeServerSession_4D3200()
	}
	if noxflags.HasGame(noxflags.GameClient) {
		noxClient.releaseClientSession_437190()
	}
	clearInputSlotFrames_416190()
	if noxflags.HasEngine(noxflags.EngineGameLoopMemdump) {
		legacy.Nox_xxx_gameLoopMemDump_413E30()
	}
	return nil
}

// switchInitialGameplayState_413800 enters gameplay the first time through
// the main loop. GAME.EXE PE32 file offset 0x13800.
func (c *Client) switchInitialGameplayState_413800() {
	if initialGameplayStateSwitched_611CE0 {
		return
	}
	initialGameplayStateSwitched_611CE0 = true
	legacy.ResumeStartupMusic_4137E0()
	if !c.GameStateSwitch() {
		nox_game_exit_xxx2()
	}
}

const (
	clientDefaultNameOffset_69A6A4    = 0x69A6A4 - 0x5D4594 // GAME.EXE 004357FD selects the random name destination.
	hostSceneSkipEnabledOffset_59BEDC = 0x59BEDC - 0x587000 // GAME.EXE 00435835 clears the gate read by 00436132.
)

// storeClientDefaultName_4357FD copies one NUL-terminated name into the
// original data slot. GAME.EXE PE32 file offset 0x0357FD.
func storeClientDefaultName_4357FD(name string) {
	name, _, _ = strings.Cut(name, "\x00")
	destination := memmap.Slice(0x5D4594, clientDefaultNameOffset_69A6A4)[:len(name)+1]
	alloc.StrCopy(destination, name)
}

// initializeClientSession_4357D0 resets the player binding and prepares the
// HUD and network queues. GAME.EXE PE32 file offset 0x0357D0.
func initializeClientSession_4357D0(disableSceneSkip bool) bool {
	c := noxClient
	c.Log.Info("reset client state")
	legacy.ClientSetPlayerNetCode(0)
	c.setClientPlayerUnit(nil)
	setCurPlayer(nil)
	storeClientDefaultName_4357FD(legacy.RandomClientName_4358A0())
	if disableSceneSkip {
		*memmap.PtrUint32(0x587000, hostSceneSkipEnabledOffset_59BEDC) = 0
	}
	*memmap.PtrUint32(0x5D4594, legacy.ClientHUDVisibilityAppliedOffset_69A5CC) = uint32(bool2int(renderGUIEnabled_59ABBC))
	noxServer.NetList.ResetAll()
	if !noxflags.HasGame(noxflags.GameHost) {
		noxServer.Players.ResetAll()
	}
	if !allocateClientChatBubbles_48D7D0() {
		return false
	}
	legacy.ResetImportantRateControls_4E4EF0()
	legacy.InitClientSequenceQueue_48D740()
	setClientConnected_43C720(false)
	legacy.SetWorldDrawSuppressed_85B7C4(0)
	legacy.LoadClientStatusAnimations_473930()
	legacy.SetVoteIndicatorMode_48D4B0(0)
	return true
}

// allocateClientChatBubbles_48D7D0 creates the 64-slot chat bubble pool.
// GAME.EXE PE32 file offset 0x08D7D0.
func allocateClientChatBubbles_48D7D0() bool {
	legacy.SetChatBubbleAllocator_6F8AC8(alloc.NewClass("Chat", legacy.ChatBubbleSize(), 64).UPtr())
	return legacy.ChatBubbleAllocator_6F8AC8() != nil
}

func caller(skip int) string {
	pc, file, line, ok := runtime.Caller(skip + 1)
	if !ok {
		return "<unknown>"
	}
	fnc := "<unknown>"
	if f := runtime.FuncForPC(pc); f != nil {
		fnc = f.Name()
		if i := strings.LastIndexByte(fnc, '.'); i >= 0 {
			fnc = fnc[i+1:]
		}
	}
	return fmt.Sprintf("%s, %s:%d", fnc, filepath.Base(file), line)
}

func (c *Client) cmainLoop() {
	if debugMainloop {
		log.Printf("cmainLoop (%s)\n", caller(1))
		defer func() {
			log.Printf("cmainLoop exit (%s -> %s)\n", caller(1), caller(2))
		}()
	}
	if c.prepareClientMenuLoop() {
		c.mainloop_43E290()
	}
}

func (c *Client) prepareClientMenuLoop() bool {
	serviceAudioDuringBlockingWork_43F140(300)
	defer serviceDigitalAudio_43F1A0()
	if !isDedicatedServer && !c.initializeClientPresentation_43C060() {
		return false
	}
	if !beginClientMenuWait_43BFE0() {
		return false
	}
	if scriptMusicScopePushed {
		legacy.PopScriptMusicScope_43DBA0()
		scriptMusicScopePushed = false
	}
	return true
}

// GAME.EXE 00435B52 copies the WOL team name into the client acceptance payload.
const wolPrivateTeamNameOffset_85DC97 = 10395

// establishGameSession_435A10 prepares the player options and either adds the
// local host or connects to a remote host. GAME.EXE PE32 file offset 0x035A10.
func establishGameSession_435A10() error {
	if debugMainloop {
		log.Println("establishGameSession_435A10")
		defer func() {
			log.Printf("establishGameSession_435A10 exit (%s -> %s)\n", caller(1), caller(2))
		}()
	}
	playerOptions := prepareGameSessionPlayerOptions_435A28()
	if noxflags.HasGame(noxflags.GameHost) {
		if err := startLocalHostSession_435BCF(&playerOptions); err != nil {
			handleGameConnectionFailure_401822(err)
			return fmt.Errorf("sync replay player options: %w", err)
		}
	} else {
		host := clientGetServerHost()
		port := legacy.SelectedLobbyPort_43B320()
		if err := noxClient.connectToGameServer_43C7B0(host, port, &playerOptions); err != nil {
			handleGameConnectionFailure_401822(err)
			return fmt.Errorf("connect to server failed: %w", err)
		}
	}
	if err := enterConnectedGameplay_4017F5(); err != nil {
		return fmt.Errorf("connect result: %w", err)
	}
	return nil
}

// GAME.EXE 00435A28 (PE32 0x035A28) builds the common player options
// before branching to the local host or opening the remote connection.
func prepareGameSessionPlayerOptions_435A28() PlayerOpts {
	screenSize := noxClient.configuredGameResolution()
	characterSave := clientCurSave()
	connectionProfile := legacy.ClientHostProfile_431770()
	character := &characterSave.Player
	connectionProfile.SetName(character.Name())
	connectionProfile.SetPlayerClass(character.PlayerClass())
	connectionProfile.SetIsFemale(character.IsFemaleVal)
	connectionProfile.Colors.Skin = character.SkinColor
	connectionProfile.Colors.Hair = character.HairColor
	connectionProfile.Colors.Mustache = character.MustacheColor
	connectionProfile.Colors.Goatee = character.GoateeColor
	connectionProfile.Colors.Beard = character.BeardColor
	connectionProfile.Colors.Pants = character.PantsColor
	connectionProfile.Colors.Shirt1 = character.Shirt1Color
	connectionProfile.Colors.Shirt2 = character.Shirt2Color
	connectionProfile.Colors.Shoes1 = character.Shoes1Color
	connectionProfile.Colors.Shoes2 = character.Shoes2Color
	legacy.InitClientSequenceQueue_48D740()

	var playerOptions PlayerOpts
	playerOptions.Screen = screenSize
	if serialNumber, ok := serial.Serial(); ok {
		playerOptions.Serial = serialNumber
	}
	playerOptions.JoinFlags = byte(bool2int(!hasSoloCampaignMaps_40ABD0()))
	if characterSave.Flags&0x4 != 0 {
		playerOptions.JoinFlags |= 0x80
	}
	playerOptions.PrivateTeamName = memmap.String(0x85B3FC, wolPrivateTeamNameOffset_85DC97)
	playerOptions.WOLLoginName = legacy.WOLLoginName_41FA40()
	if lobby := winWestwoodLobby; noxServer.Announce && lobby != nil {
		playerOptions.WOLLoginName = lobby.profile.Name
	}
	playerOptions.PrivateTeamID = int(legacy.WOLPrivateTeamID_85DC54())
	if game := noxClient.westwoodJoin.game; game != nil {
		// 00435B7B reads the saved account name, while the UDP join uses the
		// nickname copied from the channel's own-user record at 00438B2D.
		playerOptions.WOLLoginName = game.LoginName()
		playerOptions.PrivateTeamID = int(int32(game.SquadID))
		playerOptions.setWestwoodSquadAbbrev(game.SquadAbbrev)
	}
	playerOptions.Info = *connectionProfile
	return playerOptions
}

// GAME.EXE 00435BCF (PE32 0x035BCF) synchronizes the local player's
// options before creating that player and processing the initial packets.
func startLocalHostSession_435BCF(playerOptions *PlayerOpts) error {
	// Put the same guest name in the host's MSG_NEW_PLAYER as in XWIS.
	if guestLogin := noxServer.srvReg.srv.GuestLogin(); guestLogin != "" {
		playerOptions.WOLLoginName = guestLogin
	}
	if err := noxServer.syncReplayPlayerOptions_4D3860(playerOptions); err != nil {
		return err
	}
	if !isDedicatedServer {
		legacy.ClientSetPlayerNetCode(noxServer.newPlayer(server.HostPlayerIndex, playerOptions))
	}
	setVersionCode(NOX_CLIENT_VERS_CODE)
	if !isDedicatedServer {
		noxClient.nox_netlist_receiveCli_494E90()
	}
	gameSetPlayState(2)
	return nil
}

// connectToGameServer_43C7B0 opens the game stream after the lobby accepts a
// join. GAME.EXE PE32 file offset 0x03C7B0.
func (c *Client) connectToGameServer_43C7B0(host string, port int, playerOptions *PlayerOpts) error {
	s := c.srv
	if debugMainloop {
		log.Println("connectToGameServer_43C7B0", host, port)
		defer func() {
			log.Printf("connectToGameServer_43C7B0 exit (%s -> %s)\n", caller(1), caller(2))
		}()
	}
	streamOptions := &netstr.Options{
		BufferSize:          2048,
		Port:                port,
		ExtendedPlayerInput: true,
		OnReceive:           receiveServerStreamDatagram_43C860,
		OnJoin:              noxnetJoinCheck,
		CheckPass:           noxnetCheckPassword,
	}
	// GAME.EXE 0043C7D0 and 0043C7DA clear both display latches at stream setup.
	disconnectIndicatorActive_69B7EC = false
	disconnectDialogActive_69B7F0 = false
	s.SetUpdateFunc2(s.checkPingLimits)
	conn, err := s.NetStr.NewClient(streamOptions)
	if err != nil {
		return err
	}
	c.Conn = conn

	if err := conn.Dial(host, port, clientNetworkPort_40A420(), playerOptions); err != nil {
		return err
	}
	if err := s.waitForInitialServerMap_435C5D(conn); err != nil {
		return err
	}

	if protocolVersion := getVersionCode(); protocolVersion != NOX_CLIENT_VERS_CODE {
		err := fmt.Errorf("invalid client version: %x", int(protocolVersion))
		log.Println(err)
		return netstr.NewConnectErr(-20, err)
	}
	gameSetPlayState(2)
	if !noxflags.HasGame(noxflags.GameHost) {
		s.TeamsReset()
	}
	return nil
}

// GAME.EXE 00435C5D (PE32 0x035C5D) resets host-packet state and the
// map announcement frame before waiting for the new connection's map.
func (s *Server) waitForInitialServerMap_435C5D(conn *netstr.Client) error {
	if !noxflags.HasGame(noxflags.GameHost) {
		*legacy.ImportantRecipientMaskPtr_85B404() |= 0x80000000
	}
	s.NetList.ResetByInd(server.HostPlayerIndex, netlist.Kind0)
	legacy.SetLastGameSettingsFrame_40A340(0)
	setMapAnnouncementFrame_40A360(0)

	return conn.DialWait(10*time.Second, func() {
		s.flushQueuedGamePackets_40EE10(conn.Conn, server.HostPlayerIndex, netlist.Kind0)
	}, func() bool {
		return mapAnnouncementFrame_40A370() != 0
	})
}

// handleGameConnectionFailure_401822 releases the partial session and shows
// its connection error. GAME.EXE PE32 file offset 0x001822.
func handleGameConnectionFailure_401822(err error) {
	errorCode := 0
	if connectFailure, ok := err.(*netstr.ConnectFailErr); ok {
		errorCode = connectFailure.Code
	}
	if debugMainloop {
		log.Printf("handleGameConnectionFailure_401822 %d (%s)\n", errorCode, caller(1))
		defer func() {
			log.Printf("handleGameConnectionFailure_401822 exit (%s -> %s)\n", caller(1), caller(2))
		}()
	}
	noxflags.UnsetGame(noxflags.GameMapDownloadPending)
	gameConnectionAccepted_4017F5 = false
	if noxflags.HasGame(noxflags.GameHost) {
		noxServer.closeServerSession_4D3200()
	}
	if noxflags.HasGame(noxflags.GameClient) {
		noxClient.releaseClientSession_437190()
	}
	clearInputSlotFrames_416190()
	if noxflags.HasEngine(noxflags.EngineGameLoopMemdump) {
		legacy.Nox_xxx_gameLoopMemDump_413E30()
	}
	showConnectionError_43D0A0(errorCode)
	return
}

// showConnectionError_43D0A0 selects the localized connection error dialog.
// GAME.EXE PE32 file offset 0x03D0A0.
func showConnectionError_43D0A0(errorCode int) {
	const strfile = "netclint.c"
	title := strMan.GetStringInFile("ConnectionError", strfile)
	var desc string
	switch errorCode + 23 {
	case 0:
		desc = strMan.GetStringInFile("ConnectAckTimeout", strfile)
	case 1:
		desc = strMan.GetStringInFile("SocketCreate", strfile)
	case 2:
		desc = strMan.GetStringInFile("WinsockInit", strfile)
	case 3:
		desc = strMan.GetStringInFile("VersionConflict", strfile)
	case 4:
		desc = strMan.GetStringInFile("Timeout", strfile)
	case 5:
		desc = strMan.GetStringInFile("JoinConnTooManyUsers", strfile)
	case 8:
		desc = strMan.GetStringInFile("InvalidPort", strfile)
	case 10:
		desc = strMan.GetStringInFile("JoinConnUserNotAllowed", strfile)
	case 11:
		desc = strMan.GetStringInFile("JoinConnUserBanned", strfile)
	case 17:
		desc = strMan.GetStringInFile("JoinConnRefused", strfile)
	case 19:
		desc = strMan.GetStringInFile("InvalidAddress", strfile)
	case 20:
		desc = strMan.GetStringInFile("InvalidHandle", strfile)
	default:
		desc = strMan.GetStringInFile("UnknownConnError", strfile)
	}
	NewDialogWindow(nil, title, desc, gui.DialogOKButton|gui.DialogCloseOnResponse, nil, nil)
	setModalDialogFont_44A360(1)
}

// enterConnectedGameplay_4017F5 finishes initialization after the game
// connection succeeds. GAME.EXE PE32 file offset 0x17F5.
func enterConnectedGameplay_4017F5() error {
	if debugMainloop {
		log.Printf("CONNECT_RESULT_OK (%s)\n", caller(1))
		defer func() {
			log.Printf("CONNECT_RESULT_OK exit (%s -> %s)\n", caller(1), caller(2))
		}()
	}
	gameConnectionAccepted_4017F5 = true
	if err := noxServer.prepareReplayMapStart_4D38D0(); err != nil {
		return fmt.Errorf("nox_xxx_replayStartReadingOrSaving_4D38D0: %w", err)
	}
	if !noxflags.HasGame(noxflags.GameHost) {
		noxServer.SetGameTickHandler_43DDF0(nil)
	} else if err := noxServer.loadFirstServerMap_4D17F0(); err != nil {
		gameLog.Println(err)
		return errors.New("nox_xxx_servInitialMapLoad_4D17F0 exit")
	}
	if !noxflags.HasGame(noxflags.GameClient) {
		noxClient.SetDrawFunc(nil)
	} else {
		if !noxflags.HasGame(noxflags.GameMapDownloadPending) {
			if mode := noxClient.configuredGameResolution(); mode.X == 0 || mode.Y == 0 {
				mode.X = noxDefaultWidth
				mode.Y = noxDefaultHeight
				videoUpdateGameMode(mode)
			}
			if err := gameUpdateVideoMode(false); err != nil {
				return fmt.Errorf("gameUpdateVideoMode: %w", err)
			}
		}
		if err := initGameSession435CC0(); err != nil {
			return fmt.Errorf("failed to init game session: %w", err)
		}
	}
	if noxflags.HasEngine(noxflags.EngineGameLoopMemdump) {
		legacy.Nox_xxx_gameLoopMemDump_413E30()
	}
	if noxflags.HasGame(noxflags.GameOnline) && noxflags.HasGame(noxflags.GameHost) && legacy.WOLHostSelectionActive_43AF40() != 0 {
		legacy.PrepareWOLServerPosting_43AA70()
	}
	serviceDigitalAudio_43F1A0()
	noxflags.SetGame(noxflags.GameSessionLoopActive)
	return nil
}

func CONNECT_RESULT_OK() error { return enterConnectedGameplay_4017F5() }

const nextServerRulesPublishFrameOffset_69BAA4 = 0x69BAA4 - 0x5D4594 // GAME.EXE 0043E446 schedules the next rules publish.

func publishPendingServerSettings_43E3B5() {
	if menuShellActive_69B5B0 != 0 {
		return
	}
	if !noxflags.HasGame(noxflags.GameOnline) {
		return
	}
	if legacy.ServerSettingsDirty_40A680() != 0 {
		legacy.BroadcastGameSettings_4DEF00()
		legacy.ClearServerSettingsDirty_40A690()
	} else if legacy.ServerOptionsDirty_459D60() != 0 && !noxflags.HasGame(noxflags.GameMapChangePending|noxflags.GameMapDownloadPending) {
		if legacy.ServerOptionsOpen_459DA0() != 0 {
			legacy.PublishChangedServerGUISettings_4DF020()
		}
		legacy.SetServerOptionsDirty_459D50(0)
	}
	if noxServer.Frame() >= memmap.Uint32(0x5D4594, nextServerRulesPublishFrameOffset_69BAA4) {
		legacy.RefreshGameSettings_4161E0()
		legacy.PublishUpdatedWOLRules_416690()
		*memmap.PtrUint32(0x5D4594, nextServerRulesPublishFrameOffset_69BAA4) = noxServer.Frame() + noxServer.SecToFrames(60)
	}
}

// GAME.EXE 0043BFF1 reads this one-shot flag before switching the client state.
const skipClientMenuStateSwitchOffset_59D6C0 = 0x59D6C0 - 0x587000

// beginClientMenuWait_43BFE0 installs the menu tick and disables the game
// draw callback. GAME.EXE PE32 file offset 0x03BFE0.
func beginClientMenuWait_43BFE0() bool {
	if debugMainloop {
		log.Println("gameStateFunc = tickClientMenuWait_43C020")
	}
	noxServer.SetUpdateFunc(tickClientMenuWait_43C020)
	noxClient.SetDrawFunc(nil)
	if memmap.Uint32(0x587000, skipClientMenuStateSwitchOffset_59D6C0) != 0 {
		*memmap.PtrUint32(0x587000, skipClientMenuStateSwitchOffset_59D6C0) = 0
		menuShellActive_69B5B0 = 1
		return true
	}
	if !noxClient.GameStateSwitch() {
		return false
	}
	menuShellActive_69B5B0 = 1
	return true
}

// tickClientMenuWait_43C020 advances frames until the menu closes.
// GAME.EXE PE32 file offset 0x03C020.
func tickClientMenuWait_43C020() bool {
	noxServer.IncFrame()
	if menuShellActive_69B5B0 != 0 {
		return true
	}
	if !isDedicatedServer {
		noxClient.r.ClearScreen(color.Black)
	}
	return false
}

// releaseClientSession_437190 clears connection and presentation state on
// return to the menu. GAME.EXE PE32 file offset 0x037190.
func (c *Client) releaseClientSession_437190() {
	c.westwoodJoin.leave()
	c.clearClientSessionPresentation_43719F()
	c.clearClientSessionNetwork_4371CC()
	legacy.RemoveActiveTeams_417CF0()
	legacy.ClientSetPlayerNetCode(0)
	c.setClientPlayerUnit(nil)
	setCurPlayer(nil)
	noxWorldClearSelectedServer()
}

// GAME.EXE 0043719F–004371C7 (PE32 0x03719F–0x0371C7) releases
// presentation and roster state before closing the client connection.
func (c *Client) clearClientSessionPresentation_43719F() {
	legacy.ClearClientStatusAnimations_473960()
	c.srv.Players.ResetAll()
	legacy.DestroyCTFHUD_455EE0()
	legacy.DestroyFlagBallHUD_456240()
	legacy.FreeClientChatBubbles_48D800()
	legacy.FreeHealthChangeIndicators_49A8C0()
	resetRankView_470550()
	c.GUI.DestroyAll()
	c.r.FadeDisable()
}

// GAME.EXE 004371CC–00437224 (PE32 0x0371CC–0x037224) releases the
// connection and its queues with separate reads of the current host flag.
func (c *Client) clearClientSessionNetwork_4371CC() {
	if !noxflags.HasGame(noxflags.GameHost) {
		c.closeClientConnection_43CC80()
	}
	gameSetPlayState(0)
	if !noxflags.HasGame(noxflags.GameHost) {
		legacy.ResetImportantPacketQueue_4E4DE0()
	}
	c.srv.resetLocalGameSettings_40A380()
	clientSetServerHost("")
	legacy.ReleaseIncomingTransferBuffer_446580(legacy.ClientMOTDTransferSlot)
	legacy.ReleaseClientSequenceQueue_48D760()
	if !noxflags.HasGame(noxflags.GameHost) {
		c.srv.NetList.ResetAll()
	}
}

func showRoundEndRankView_470510() {
	if legacy.RankWindow_6DE794() != nil {
		if legacy.RankViewMode_6DE7DC() == legacy.RankViewTeamsAndPlayers {
			legacy.SetRankWindowDirty_5AA900(1)
		} else {
			legacy.SetPendingRankViewMode_5AA904(legacy.RankViewMode_6DE7DC())
			legacy.SetRankViewMode_6DE7DC(legacy.RankViewClosed)
			cycleRankView_4703F0()
		}
	}
}

// resetRankView_470550 closes the leaderboard before client session teardown.
// The direct close also dismisses the portable Westwood ladder.
func resetRankView_470550() {
	if legacy.RankWindow_6DE794() != nil && legacy.RankViewMode_6DE7DC() != legacy.RankViewClosed {
		setRankView(legacy.RankViewClosed)
	}
}

// GAME.EXE 004703F0 (PE32 file offset 0x703F0) uses signed DWORD arithmetic to walk the views.
func nextRankView(current int, quest, westwood bool) int {
	next := int((int32(current) + 1) % (legacy.RankViewLadder + 1))
	if next == legacy.RankViewQuest && !quest {
		return legacy.RankViewTeamsAndPlayers
	}
	if next == legacy.RankViewLadder && !westwood {
		return legacy.RankViewClosed
	}
	return next
}

func cycleRankView_4703F0() {
	// The Go Westwood browser keeps the transport in Network mode.
	westwood := legacy.ConnectionMode_43AF70() != 0 || noxServer.Announce
	setRankView(nextRankView(legacy.RankViewMode_6DE7DC(), noxflags.HasGame(noxflags.GameModeQuest), westwood))
}

func setRankView(mode int) {
	legacy.SetRankViewMode_6DE7DC(mode)
	switch mode {
	case legacy.RankViewClosed:
		noxClient.GUI.Focus(nil)
		legacy.RankWindow_6DE794().Hide()
		legacy.PlayerRankLabel_6DE7C8().Hide()
		legacy.SetRankPageInputEnabled_4704D1(false)
	case legacy.RankViewQuest, legacy.RankViewTeamsAndPlayers:
		legacy.RankWindow_6DE794().ShowModal()
		rankLabel := legacy.PlayerRankLabel_6DE7C8()
		rankLabel.ShowModal()
		rankLabel.Show()
		legacy.SetRankPageInputEnabled_4704D1(true)
		legacy.SetRankWindowDirty_5AA900(1)
	case legacy.RankViewTeams, legacy.RankViewTopThree, legacy.RankViewLadder:
		legacy.SetRankWindowDirty_5AA900(1)
	}
}

const localGameResetFilenameOffset_5D53AC = 0x5D53AC - 0x5D4594 // GAME.EXE 0040A38E passes the filename used during reset.

func (s *Server) resetLocalGameSettings_40A380() {
	legacy.SetLastGameSettingsFrame_40A340(0)
	setMapAnnouncementFrame_40A360(0)
	filename := memmap.String(0x5D4594, localGameResetFilenameOffset_5D53AC)
	s.setCurrentMapFilename_409D70(filename)
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient)
	noxflags.UnsetGame(noxflags.GameLobbySession | noxflags.GameRoundEnded | noxflags.GameModeMask | noxflags.GameInitialMapLoaded) // TODO
	legacy.MarkServerSettingsDirty_40A670()
}

func (s *Server) setCurrentMapFilename_409D70(filename string) {
	log.Printf("set map path: %q", filename)
	legacy.SetCurrentMapFilename_409D70(filename)
}

func (c *Client) teardownClientSession_435EB0() {
	legacy.CancelWOLLadderRequests()
	c.mapsend.cancelHTTPMapDownload()
	writeLegacyConfig_433290("nox.cfg")
	if noxflags.HasGame(noxflags.GameHost) {
		c.srv.preparePlayerDeparture_4DE530(server.HostPlayerIndex, server.PlayerDisconnectNormal)
	} else {
		c.Nox_xxx_cliSendOutgoingClient_43CB50()
	}
	legacy.ReleaseReflectiveShieldDrawables_499450()
	c.clearClientMapState_467DF0(false)
	freeDrawableEffectPool_495AE0()
	legacy.FreeClientFriendList_4959D0()
	c.FreeDrawableLists()
	c.Sight.Free()
	destroyGameplayWindows_473840()
	c.Nox_things_free_44C580()
	c.Objs.Free()
	legacy.FreeClientPixelSpans_49AEA0()
	c.Server.NPCs.Init()
	legacy.ResetAllyHealthTracking_4951C0()
	gameSetPlayState(2)
}

// GAME.EXE VA 0x445490, PE32 file offset 0x045490.
func printCenteredMessage_445490(str string) {
	if len(str) == 0 {
		return
	}
	legacy.Nox_xxx_printCentered_445490(str)
}

// GAME.EXE VA 0x43B360, PE32 file offset 0x03B360.
func finishLobbyGameJoin_43B360() int {
	noxflags.SetGame(noxflags.GameLobbySession)
	noxflags.UnsetGame(noxflags.GameHost)
	serverForEndpoint := legacy.GetSelectedLobbyServer_69B3B4()
	serverHost := alloc.GoString(&serverForEndpoint.IPv4AddressText[0])
	if serverHost == "" {
		clientSetServerHost("localhost")
	} else {
		serverPort := legacy.SelectedLobbyPort_43B320()
		serverEndpoint := fmt.Sprintf("%s:%d", serverHost, serverPort)
		legacy.StoreClientServerEndpoint_431790(serverEndpoint)
		clientSetServerHost(serverHost)
	}
	writeLegacyConfig_433290("nox.cfg")
	selectedServer := legacy.GetSelectedLobbyServer_69B3B4()
	videoSetMaxSize(lobbyJoinVideoMaxSize_43B3E1(server.ServerFlags2(selectedServer.ResolutionAndFlags)))
	dismissActiveDialog_44A400()
	legacy.CloseLobbyBrowser_43A9D0()
	destroyMenuShell_4A24A0()
	return 1
}

// GAME.EXE 0043B3E1 uses the advertised display mode when its limit bit is set.
func lobbyJoinVideoMaxSize_43B3E1(resolution server.ServerFlags2) image.Point {
	maxSize := defaultVideoMaxSize()
	if resolution.Has(server.ServerLimitMaxRes) {
		if size, ok := videoModeByID(resolution.DisplayMode()); ok && size.X <= maxSize.X && size.Y <= maxSize.Y {
			return size
		}
	}
	return maxSize
}

func destroyMenuShell_4A24A0() int {
	destroyOptionsBackWindow_4A1BD0()
	noxClient.GUI.DestroyAll()
	menuShellActive_69B5B0 = 0
	return 1
}

func destroyOptionsBackWindow_4A1BD0() {
	optionsBackWindow_713830.Destroy()
	optionsBackWindow_713830 = nil
}

func requestClientQuit_4460C0() {
	switch {
	case !noxflags.HasGame(noxflags.GameModeQuest):
		requestShutdown_446140()
	case noxflags.HasGame(noxflags.GameHost):
		beginQuestShutdownSaves_4DCD40()
	case questQuitSaveRequested_4460B0():
		setQuestQuitSaveRequested_4460A0(0)
		requestShutdown_446140()
	default:
		legacy.RequestPlayerSave_41CE00()
		setQuestQuitSaveRequested_4460A0(1)
	}
}

func clearCoopPause_413960() {
	legacy.SetTimedPauseDeadline_611CF4(0)
	setCoopPaused_413A00(0)
}
