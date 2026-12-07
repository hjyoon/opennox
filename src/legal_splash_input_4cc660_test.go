package opennox

import (
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
)

type legalSplashKeyWord uintptr

func (legalSplashKeyWord) EventCode() int { return gui.EventKeyPress }
func (word legalSplashKeyWord) EventArgsC() (uintptr, uintptr) {
	return 0x1e, uintptr(word)
}

func TestLegalSplashConsumesOnlyThePressWord_4CC660(t *testing.T) {
	previous := legalSplashFramesRemaining_748284
	t.Cleanup(func() { legalSplashFramesRemaining_748284 = previous })
	legalSplashFramesRemaining_748284 = legalSplashInputReadyAt_4CC660
	for _, word := range []legalSplashKeyWord{0, gui.KeyReleaseWord, gui.KeyPressWord + 1, 0xffffffff} {
		if got := gui.EventRespInt(handleLegalSplashKey_4CC660(nil, word)); got != 1 {
			t.Errorf("key word %#x returned %d, want 1", word, got)
		}
	}
}
