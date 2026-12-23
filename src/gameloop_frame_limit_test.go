package opennox

import (
	"testing"
	"time"

	"github.com/opennox/libs/platform"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

// Freeze the platform independently of the actual Go timer. A passing wait
// must consume real wall time through the production LoopSleep, not advance
// an injected simulation clock or server frame.
type frameLimitTestClock struct {
	platform.Platform
	now   time.Duration
	reads int
}

func (p *frameLimitTestClock) Ticks() time.Duration {
	p.reads++
	return p.now
}

func frameLimitTestClient(t *testing.T) (*Client, *frameLimitTestClock) {
	t.Helper()
	consoleCommandTestFlags(t)
	previousServer, previousPlatform := noxServer, platform.Get()
	previousEnabled := useFrameLimit
	previousTicks, previousFrame := nox_gameTicks_371764, nox_gameFrame_371772
	t.Cleanup(func() {
		noxServer = previousServer
		platform.Set(previousPlatform)
		useFrameLimit = previousEnabled
		nox_gameTicks_371764, nox_gameFrame_371772 = previousTicks, previousFrame
	})
	p := &frameLimitTestClock{Platform: previousPlatform, now: 9 * time.Second}
	platform.Set(p)
	s := &Server{Server: &server.Server{}}
	s.SetFrame(480)
	noxServer = s
	useFrameLimit = true
	nox_gameFrame_371772 = s.Frame()
	nox_gameTicks_371764 = platformTicks() - 500
	noxflags.SetGame(noxflags.GameHost | noxflags.GameClient | noxflags.GameFlag29)
	return &Client{srv: s}, p
}

func frameLimitTestWait(t *testing.T, c *Client) {
	t.Helper()
	frame, ticks, anchor := c.srv.Frame(), nox_gameTicks_371764, nox_gameFrame_371772
	c.srv.SetRateLimit(30)
	started := time.Now()
	c.mainloopFrameLimit()
	elapsed := time.Since(started)
	if elapsed < 30*time.Millisecond {
		t.Fatalf("30 FPS deadline was bypassed: waited %s with frozen game frame %d", elapsed, frame)
	}
	if c.srv.Frame() != frame || nox_gameTicks_371764 != ticks || nox_gameFrame_371772 != anchor {
		t.Fatal("frame limiter advanced simulation or reset the synchronization anchor")
	}
	t.Logf("production frame limiter waited %s; game frame remains %d", elapsed, frame)
}

func TestMainloopFrameLimitGamePauseWithFrozenFrame(t *testing.T) {
	for _, enginePause := range []bool{false, true} {
		name := "rendering"
		if enginePause {
			name = "stale_render_catchup"
		}
		t.Run(name, func(t *testing.T) {
			c, _ := frameLimitTestClient(t)
			noxflags.SetGame(noxflags.GamePause)
			if enginePause {
				noxflags.SetEngine(noxflags.EnginePause)
			}
			if dt := nox_ticks_getNext(); dt >= 0 {
				t.Fatalf("fixture must reproduce an expired simulation deadline: %s", dt)
			}
			game, engine := noxflags.GetGame(), noxflags.GetEngine()
			frameLimitTestWait(t, c)
			if noxflags.GetGame() != game || noxflags.GetEngine() != engine {
				t.Fatal("frame pacing changed gameplay/render pause flags")
			}
		})
	}
}

func TestMainloopFrameLimitGamePauseEveryIteration(t *testing.T) {
	c, _ := frameLimitTestClient(t)
	noxflags.SetGame(noxflags.GamePause)
	for i := 0; i < 4; i++ {
		frameLimitTestWait(t, c)
	}
}

func TestMainloopFrameLimitGamePauseResumePreservesCatchup(t *testing.T) {
	c, clock := frameLimitTestClient(t)
	noxflags.SetGame(noxflags.GamePause)
	frameLimitTestWait(t, c)
	noxflags.UnsetGame(noxflags.GamePause)
	noxflags.SetEngine(noxflags.EnginePause)
	reads := clock.reads
	c.mainloopFrameLimit()
	if clock.reads != reads {
		t.Fatal("unpaused render catch-up did not keep its original no-wait return")
	}
	noxflags.UnsetEngine(noxflags.EnginePause)
	if dt := nox_ticks_getNext(); dt >= 0 {
		t.Fatal("resume fixture unexpectedly reset the expired simulation deadline")
	}
	c.mainloopFrameLimit()
}

func TestMainloopFrameLimitGamePauseHonorsDisabledLimiter(t *testing.T) {
	_, clock := frameLimitTestClient(t)
	noxflags.SetGame(noxflags.GamePause)
	useFrameLimit = false
	noxServer = nil
	reads := clock.reads
	// A disabled limiter must not touch either a client or the server timer.
	var c *Client
	c.mainloopFrameLimit()
	if clock.reads != reads {
		t.Fatal("disabled limiter accessed the clock")
	}
}

func TestMainloopFrameLimitOtherTopologiesKeepRateWait(t *testing.T) {
	for _, name := range []string{"server_only", "client_only", "ordinary_host_client", "no_rendering"} {
		t.Run(name, func(t *testing.T) {
			c, _ := frameLimitTestClient(t)
			noxflags.SetGame(noxflags.GamePause)
			switch name {
			case "server_only":
				noxflags.UnsetGame(noxflags.GameClient)
			case "client_only":
				noxflags.UnsetGame(noxflags.GameHost)
			case "ordinary_host_client":
				noxflags.UnsetGame(noxflags.GameFlag29)
			case "no_rendering":
				noxflags.SetEngine(noxflags.EngineNoRendering)
			}
			frameLimitTestWait(t, c)
		})
	}
}

func TestMainloopFrameLimitLegacySimulationDeadline(t *testing.T) {
	c, _ := frameLimitTestClient(t)
	nox_gameTicks_371764 = platformTicks()
	nox_gameFrame_371772 = c.srv.Frame() - 1
	if dt := nox_ticks_getNext(); dt != 33*time.Millisecond {
		t.Fatalf("original one-frame synchronization deadline changed: %s", dt)
	}
	frameLimitTestWait(t, c)
}

func TestMainloopFrameLimitPlayingLocalHost(t *testing.T) {
	c, clock := frameLimitTestClient(t)
	playState, guiFlag := nox_game_playState_811372, menuShellActive_69B5B0
	previousConnected := legacy.ClientConnectionWord_43C700()
	t.Cleanup(func() {
		nox_game_playState_811372, menuShellActive_69B5B0 = playState, guiFlag
		legacy.SwapClientConnectionWord_69B828(previousConnected)
	})
	nox_game_playState_811372, menuShellActive_69B5B0 = 3, 0
	legacy.SwapClientConnectionWord_69B828(1)
	c.prepareFrameLimit()
	if want := clock.now + gameFrameInterval; c.hostFramePacing.deadline != want {
		t.Fatalf("local host deadline = %s, want %s", c.hostFramePacing.deadline, want)
	}
	frameLimitTestWait(t, c)

	for _, excluded := range []noxflags.GameFlag{noxflags.GameHost, noxflags.GameClient, noxflags.GameFlag29} {
		noxflags.UnsetGame(excluded)
		if c.usesLocalHostPacing() {
			t.Fatalf("local host pacing active without %v", excluded)
		}
		noxflags.SetGame(excluded)
	}
	for _, replay := range []noxflags.EngineFlag{noxflags.EngineReplayRead, noxflags.EngineReplayWrite} {
		noxflags.SetEngine(replay)
		if c.usesLocalHostPacing() {
			t.Fatalf("local host pacing active with %v", replay)
		}
		noxflags.UnsetEngine(replay)
	}
	noxflags.SetGame(noxflags.GamePause)
	c.prepareFrameLimit()
	if c.hostFramePacing != (localHostFramePacing{}) {
		t.Fatal("paused game retained its prior host presentation time and deadline")
	}
	frameLimitTestWait(t, c)
	noxflags.UnsetGame(noxflags.GamePause)
	clock.now += time.Second
	c.prepareFrameLimit()
	if want := clock.now + gameFrameInterval; c.hostFramePacing.deadline != want {
		t.Fatalf("deadline after resuming = %s, want %s", c.hostFramePacing.deadline, want)
	}
	useFrameLimit = false
	if c.usesLocalHostPacing() {
		t.Fatal("local host pacing active with the limiter disabled")
	}
}

func TestLocalHostFramePacingRecoversAfterSlowFrame(t *testing.T) {
	const work = 5 * time.Millisecond
	var p localHostFramePacing
	p.start(time.Second)
	p.lastPresent = time.Second + work

	wake := p.deadline + time.Millisecond
	p.start(wake)
	if wait := p.presentDelay(wake + work); wait != 0 {
		t.Fatalf("ordinary timer jitter waited an extra %s", wait)
	}
	if want := time.Second + 2*gameFrameInterval; p.deadline != want {
		t.Fatalf("ordinary timer jitter shifted the deadline to %s, want %s", p.deadline, want)
	}
	// A one-off delay during the tick should not impose a second delay
	// on the first completed frame. The next frame needs new spacing.
	latePresent := wake + 65*time.Millisecond + work
	if wait := p.presentDelay(latePresent); wait != 0 {
		t.Fatalf("late frame waited an extra %s", wait)
	}
	p.lastPresent = latePresent
	wake = latePresent + time.Millisecond
	p.start(wake)
	wait := p.presentDelay(wake + work)
	if gap := wake + work + wait - p.lastPresent; gap < 28*time.Millisecond {
		t.Fatalf("presentation gap after the stall was only %s", gap)
	}
	if want := wake + wait + gameFrameInterval; p.deadline != want {
		t.Fatalf("recovery deadline = %s, want %s", p.deadline, want)
	}

	// If the next tick also takes longer than the budget, it can present
	// as soon as it is ready.
	p.lastPresent = wake + work + wait
	wake = p.deadline
	p.start(wake)
	if wait := p.presentDelay(wake + 45*time.Millisecond); wait != 0 {
		t.Fatalf("continued overload waited an extra %s", wait)
	}
}

func TestLocalHostFramePacingAllowsTimeForUpload(t *testing.T) {
	const upload = 12 * time.Millisecond
	var p localHostFramePacing
	start := time.Second
	p.start(start)
	p.recordPresent(start, start+upload)
	start += gameFrameInterval
	p.recordPresent(start, start+upload)

	start += gameFrameInterval
	p.start(start)
	if wait := p.presentDelay(start); wait != 0 {
		t.Fatalf("steady uploads would be throttled by %s", wait)
	}
	p.recordPresent(start, start+80*time.Millisecond)
	start = p.lastPresent + 4*time.Millisecond
	p.start(start)
	wait := p.presentDelay(start)
	if gap := start + wait + upload - p.lastPresent; gap < 28*time.Millisecond {
		t.Fatalf("presentation gap after the upload stalled was only %s", gap)
	}
}

func TestMainloopFrameLimitJoinedClientKeepsItsDeadline(t *testing.T) {
	c, clock := frameLimitTestClient(t)
	noxflags.UnsetGame(noxflags.GameHost)
	previousConnected := legacy.ClientConnectionWord_43C700()
	t.Cleanup(func() { legacy.SwapClientConnectionWord_69B828(previousConnected) })
	legacy.SwapClientConnectionWord_69B828(1)

	c.prepareFrameLimit()
	first := clock.now + gameFrameInterval
	if c.joinedFrameDeadline != first {
		t.Fatalf("first joined frame deadline = %s, want %s", c.joinedFrameDeadline, first)
	}
	clock.now = first + 2*time.Millisecond
	c.prepareFrameLimit()
	second := first + gameFrameInterval
	if c.joinedFrameDeadline != second {
		t.Fatalf("timer overrun shifted the deadline to %s, want %s", c.joinedFrameDeadline, second)
	}
	clock.now = second + time.Second
	c.prepareFrameLimit()
	if want := clock.now + gameFrameInterval; c.joinedFrameDeadline != want {
		t.Fatalf("deadline after a stall = %s, want %s", c.joinedFrameDeadline, want)
	}

	useFrameLimit = false
	c.joinedPresentation.deadline = time.Now()
	c.prepareFrameLimit()
	if c.joinedFrameDeadline != 0 || !c.joinedPresentation.deadline.IsZero() {
		t.Fatal("disabling the limiter must discard the previous deadline")
	}
	useFrameLimit = true
	c.prepareFrameLimit()
	if c.joinedFrameDeadline != clock.now+gameFrameInterval {
		t.Fatal("re-enabling the limiter must start a new deadline")
	}
	legacy.SwapClientConnectionWord_69B828(0)
	c.prepareFrameLimit()
	if c.joinedFrameDeadline != 0 {
		t.Fatal("disconnecting must discard the joined game deadline")
	}
}

func TestJoinedFramePhaseCorrectionIsBounded(t *testing.T) {
	for _, test := range []struct {
		offset, correction time.Duration
	}{
		{0, 0},
		{400 * time.Microsecond, 400 * time.Microsecond},
		{13 * time.Millisecond, joinedFramePhaseStep},
		{-13 * time.Millisecond, -joinedFramePhaseStep},
		{gameFrameInterval - 500*time.Microsecond, -500 * time.Microsecond},
		{-gameFrameInterval + 500*time.Microsecond, 500 * time.Microsecond},
	} {
		if got := joinedFramePhaseCorrection(test.offset, gameFrameInterval); got != test.correction {
			t.Errorf("phase correction for %s = %s, want %s", test.offset, got, test.correction)
		}
	}
}

func TestJoinedFramePacingBoundsCatchupAfterLateDraw(t *testing.T) {
	c, clock := frameLimitTestClient(t)
	c.joinedFrameDeadline = clock.now + time.Millisecond
	c.joinedDrawStarted = clock.now - 10*time.Millisecond
	want := c.joinedDrawStarted + gameFrameInterval - joinedFramePacingSlack
	start := time.Now()
	c.waitForJoinedFrame()
	if c.joinedFrameDeadline != want || time.Since(start) < want-clock.now {
		t.Fatalf("catch-up deadline = %s after %s, want %s", c.joinedFrameDeadline, time.Since(start), want)
	}
}

func TestJoinedPresentationKeepsAbsoluteSlots(t *testing.T) {
	first := time.Unix(100, 0)
	p := joinedPresentationPacing{deadline: first, lastPresent: first.Add(time.Millisecond)}
	next := first.Add(gameFrameInterval)
	if build := p.nextBuild(p.lastPresent, time.Time{}, gameFrameInterval, 0); !build.Equal(next.Add(-joinedPresentLead)) {
		t.Fatalf("build = %v, deadline = %v, want preparation before %v", build, p.deadline, next)
	}
	if !p.deadline.Equal(next) {
		t.Fatalf("ordinary wake-up jitter moved the presentation deadline to %v", p.deadline)
	}
	p.lastPresent = next
	following := next.Add(gameFrameInterval)
	build := p.nextBuild(next, following.Add(-joinedPresentLead-joinedSnapshotMargin+5*time.Millisecond), gameFrameInterval, joinedSnapshotMargin)
	if want := following.Add(joinedPresentPhaseStep); !p.deadline.Equal(want) || !build.Equal(want.Add(-joinedPresentLead)) {
		t.Fatalf("snapshot phase moved build/deadline to %v/%v, want %v lead before %v", build, p.deadline, joinedPresentLead, want)
	}
	const hostInterval = 34 * time.Millisecond
	p.lastPresent = p.deadline
	next = p.lastPresent.Add(hostInterval)
	build = p.nextBuild(p.lastPresent, next.Add(-joinedPresentLead-joinedSnapshotMargin), hostInterval, joinedSnapshotMargin)
	if !p.deadline.Equal(next) || !build.Equal(next.Add(-joinedPresentLead)) {
		t.Fatalf("presentation did not follow the estimated host interval of %s: deadline %v, want %v", hostInterval, p.deadline, next)
	}
}

func TestJoinedPresentationAdjustsSnapshotMarginGradually(t *testing.T) {
	slot := time.Unix(100, 0)
	p := joinedPresentationPacing{deadline: slot, lastPresent: slot, snapshotMargin: joinedSnapshotMargin}
	arrival := slot.Add(gameFrameInterval - joinedPresentLead - joinedSnapshotMargin)
	p.nextBuild(slot, arrival, gameFrameInterval, joinedSnapshotMaxMargin)
	if want := slot.Add(gameFrameInterval + joinedMarginIncrease); !p.deadline.Equal(want) {
		t.Fatalf("deadline after a jitter spike = %v, want %v", p.deadline, want)
	}
	slot = p.deadline
	p.lastPresent = slot
	p.nextBuild(slot, arrival.Add(gameFrameInterval), gameFrameInterval, joinedSnapshotMargin)
	if want := slot.Add(gameFrameInterval - joinedMarginDecrease); !p.deadline.Equal(want) {
		t.Fatalf("deadline after jitter subsided = %v, want %v", p.deadline, want)
	}
}

func TestJoinedPresentationRecoversAfterAMissedSlot(t *testing.T) {
	first := time.Unix(100, 0)
	finished := first.Add(20 * time.Millisecond)
	p := joinedPresentationPacing{deadline: first, lastPresent: finished}
	p.nextBuild(finished, time.Time{}, gameFrameInterval, 0)
	if want := finished.Add(gameFrameInterval - joinedFramePacingSlack); !p.deadline.Equal(want) {
		t.Fatalf("next presentation after late frame = %v, want %v", p.deadline, want)
	}
	wake := p.deadline.Add(2 * gameFrameInterval)
	if build := p.nextBuild(wake, time.Time{}, gameFrameInterval, 0); !build.Equal(wake) || !p.deadline.Equal(wake.Add(joinedPresentLead)) {
		t.Fatalf("build/deadline after missed slots = %v/%v, want build starting at %v", build, p.deadline, wake)
	}
}

func TestJoinedSnapshotWaitReservesPreparationTime(t *testing.T) {
	now := time.Unix(100, 0)
	p := joinedPresentationPacing{deadline: now.Add(joinedPresentLead)}
	if got := p.snapshotDeadline(now); !got.Equal(now.Add(joinedSnapshotWait)) {
		t.Fatalf("snapshot cutoff = %s from start, want %s", got.Sub(now), joinedSnapshotWait)
	}
	p.drawStarted = now.Add(-6 * time.Millisecond)
	p.recordPreparation(now)
	if got := p.snapshotDeadline(now); !got.Equal(now.Add(750 * time.Microsecond)) {
		t.Fatalf("snapshot cutoff with a 6ms draw = %s from start, want 750µs", got.Sub(now))
	}
	p.drawStarted = now.Add(-joinedPresentLead)
	p.recordPreparation(now)
	if p.snapshotDeadline(now).After(now) {
		t.Fatal("waiting for a snapshot would cut into the measured draw budget")
	}
}
