//go:build !server

package ail

import (
	"testing"

	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

func initTimerTest(t *testing.T) {
	t.Helper()
	handles.InitHigh()
	audioTimers.reset()
	t.Cleanup(handles.Release)
	t.Cleanup(audioTimers.reset)
}

func TestMilesTimerOrderAndElapsedCap(t *testing.T) {
	initTimerTest(t)
	var order []byte
	record := func(value uint32) { order = append(order, byte(value)) }
	game, driver := RegisterTimer(record), RegisterTimer(record)
	game.SetUserData('G')
	driver.SetUserData('D')
	game.SetFrequency(30)
	driver.SetFrequency(100)
	game.Start()
	driver.Start()

	// Captured by running Miles 210013B0 on the same clock samples.
	for _, step := range []struct {
		nowMS    uint32
		order    string
		gameUS   uint32
		driverUS uint32
	}{
		{1000, "", 0, 0},
		{1005, "", 5000, 5000},
		{1010, "D", 10000, 0},
		{1033, "DD", 33000, 3000},
		{1034, "G", 667, 4000},
		{1039, "", 5667, 9000},
		{1066, "DDD", 32667, 6000},
		{1067, "G", 334, 7000},
		{1101, "GDDDD", 1001, 1000},
		{1211, "GGGDDDDDDDDDD", 1002, 1000},
		{1216, "", 6002, 6000},
		{1540, "GGGDDDDDDDDDD", 6003, 6000},
	} {
		order = order[:0]
		audioTimers.service_210013B0(step.nowMS)
		gameUS := audioTimers.timer(game).elapsedUS
		driverUS := audioTimers.timer(driver).elapsedUS
		if string(order) != step.order || gameUS != step.gameUS || driverUS != step.driverUS {
			t.Errorf("at %d ms got order %q and remainders %d/%d, want %q and %d/%d",
				step.nowMS, order, gameUS, driverUS, step.order, step.gameUS, step.driverUS)
		}
	}
}

func TestMilesTimerPauseResumeAndFrequencyChange(t *testing.T) {
	initTimerTest(t)
	var gameTicks, defaultTicks int
	game := RegisterTimer(func(uint32) { gameTicks++ })
	defaultTimer := RegisterTimer(func(uint32) { defaultTicks++ })
	game.SetFrequency(30)
	game.Start()
	defaultTimer.Start()
	audioTimers.service_210013B0(1000)
	audioTimers.service_210013B0(1013)
	audioTimers.service_210013B0(1023)
	game.Stop()
	audioTimers.service_210013B0(1039)
	game.Start()
	audioTimers.service_210013B0(1049)
	game.Start()
	if gameTicks != 0 || defaultTicks != 4 || audioTimers.timer(game).elapsedUS != 33000 {
		t.Fatalf("pause/resume lost the remainder: ticks = %d/%d", gameTicks, defaultTicks)
	}
	audioTimers.service_210013B0(1050)
	game.SetFrequency(60)
	game.SetFrequency(0)
	game.SetFrequency(1_000_001)
	audioTimers.service_210013B0(1060)
	audioTimers.service_210013B0(1070)
	if state := audioTimers.timer(game); gameTicks != 2 || defaultTicks != 7 ||
		state.periodUS != 16666 || state.elapsedUS != 3334 {
		t.Fatalf("frequency change got ticks %d/%d, period %d and remainder %d",
			gameTicks, defaultTicks, state.periodUS, state.elapsedUS)
	}
}

func TestMilesTimerSlotCapacityAndReuse(t *testing.T) {
	initTimerTest(t)
	var allocated [milesTimerSlotCount]Timer
	for i := range allocated {
		allocated[i] = RegisterTimer(func(uint32) {})
		if allocated[i] == InvalidTimer {
			t.Fatalf("registration failed in slot %d", i)
		}
	}
	if got := RegisterTimer(func(uint32) {}); got != InvalidTimer {
		t.Fatalf("full timer table returned %v, want InvalidTimer", got)
	}
	allocated[4].SetUserData(0x10203040)
	allocated[9].Release()
	allocated[4].Release()
	first := RegisterTimer(func(uint32) {})
	second := RegisterTimer(func(uint32) {})
	if first == allocated[4] || second == allocated[9] ||
		audioTimers.slots[4].handle != first || audioTimers.slots[9].handle != second {
		t.Fatal("registration must reuse free slots in ascending order with fresh handles")
	}
	if previous := first.SetUserData(0xaa); previous != 0x10203040 {
		t.Fatalf("reused timer word = %#x, want %#x", previous, uint32(0x10203040))
	}
}

func TestMilesTimerCallbackCanStopAndRelease(t *testing.T) {
	initTimerTest(t)
	var stopping, releasing, replacement Timer
	var stoppedCalls, releasedCalls, replacementCalls int
	stopping = RegisterTimer(func(uint32) {
		stoppedCalls++
		stopping.Stop()
		audioTimers.service_210013B0(2000) // A nested service leaves this pass in charge.
	})
	releasing = RegisterTimer(func(uint32) {
		releasedCalls++
		releasing.Release()
		replacement = RegisterTimer(func(uint32) { replacementCalls++ })
		replacement.Start()
	})
	stopping.Start()
	releasing.Start()
	audioTimers.service_210013B0(1000)
	audioTimers.service_210013B0(1035)
	if stoppedCalls != 3 || releasedCalls != 1 || replacementCalls != 0 {
		t.Fatalf("callbacks in first pass = %d/%d/%d, want 3/1/0", stoppedCalls, releasedCalls, replacementCalls)
	}
	audioTimers.service_210013B0(1045)
	if stoppedCalls != 3 || replacementCalls != 1 {
		t.Fatalf("callbacks after reuse = %d/%d, want 3/1", stoppedCalls, replacementCalls)
	}
}

func TestMilesTimerClockWrap(t *testing.T) {
	initTimerTest(t)
	var calls int
	timer := RegisterTimer(func(uint32) { calls++ })
	timer.Start()
	for _, nowMS := range []uint32{0xfffffff0, 0xfffffff5, 0xffffffff, 4, 9, 14} {
		audioTimers.service_210013B0(nowMS)
	}
	if calls != 3 || audioTimers.timer(timer).elapsedUS != 0 {
		t.Fatalf("wrapped clock fired %d times with remainder %d", calls, audioTimers.timer(timer).elapsedUS)
	}
}
