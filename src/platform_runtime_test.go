package opennox

import (
	"errors"
	"testing"
	"time"

	"github.com/opennox/libs/platform"
)

func TestRecoverGameExit(t *testing.T) {
	run := func(action func() error) (result error) {
		defer recoverGameExit(&result)
		return action()
	}
	ordinary := errors.New("ordinary")
	if got := run(func() error { return ordinary }); got != ordinary {
		t.Fatalf("ordinary return = %v", got)
	}
	for _, code := range []int{0, 1, -7} {
		var want error
		if code != 0 {
			want = ErrExit(code)
		}
		if got := run(func() error { nox_exit(code); return nil }); got != want {
			t.Errorf("exit(%d) = %v, want %v", code, got, want)
		}
	}
	for _, value := range []any{ordinary, "unexpected", 0, new(ErrExit)} {
		func() {
			defer func() {
				if got := recover(); got != value {
					t.Errorf("panic %v propagated as %v", value, got)
				}
			}()
			_ = run(func() error { panic(value) })
		}()
	}
}

func TestPlatformTicksMillisecondsAndWrap416BB0(t *testing.T) {
	t.Setenv("NOX_E2E_CLOCK", "ordinary")
	clock := &frameLimitTestClock{Platform: platform.Get()}
	platform.Set(clock)
	t.Cleanup(func() { platform.Set(clock.Platform) })
	for _, millis := range []uint64{0, 120, 0xfffffff0, 0x100000007, 0x100000015} {
		for _, extra := range []time.Duration{0, time.Millisecond - time.Nanosecond} {
			clock.now = time.Duration(millis)*time.Millisecond + extra
			if got := platformTicks(); got != millis {
				t.Fatalf("%s converted to %d, want %d", clock.now, got, millis)
			}
		}
	}
	// A frequency not divisible by 1,000 distinguishes elapsed time from
	// the original integer counter divisor. One tick before a full second,
	// GAME.EXE returns 1,000 ms for this device and Go returns 999 ms.
	const frequency = 3579545
	clock.now = (frequency - 1) * time.Second / frequency
	if got := platformTicks(); got != 999 {
		t.Fatalf("%s converted to %d, want 999", clock.now, got)
	}
}
