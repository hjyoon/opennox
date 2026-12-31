package opennox

import (
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/internal/version"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestLegalSplashVersionLabels(t *testing.T) {
	for _, update := range []string{"", "v2.0.0"} {
		g := gui.NewHigh(nil)
		t.Cleanup(g.DestroyAll)
		root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
		label := g.NewStaticText(root, 9999, 0, 20, 640, 24, true, false, "old")
		aux := g.NewStaticText(root, 9998, 0, 60, 640, 24, true, false, "old")
		setLegalSplashVersionLabels(root, update)
		text := func(win *gui.Window) string {
			return alloc.GoString16((*gui.StaticTextData)(win.WidgetData).Text)
		}
		want, y := version.ClientVersion(), 20
		if update != "" {
			want += "\n\nRelease v2.0.0 is now available!"
			y += 10
		}
		if text(label) != want || label.Offs().Y != y || text(aux) != " " {
			t.Errorf("version label = %q at %v, auxiliary = %q", text(label), label.Offs(), text(aux))
		}
	}
}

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
