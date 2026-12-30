//go:build !server

package opennox

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/cfg"
	"github.com/opennox/libs/env"
	"github.com/spf13/viper"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/client/seat/headless"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

// Configuration/API fixture, not queued GUI input. A generated window layout
// is parsed by the actual constructor, which publishes its own native globals.
// No replacement constructor, option handler or video-mode hook is installed.
// Every case runs in a fresh subprocess and writes only its temporary cwd.
func TestOptionsInGameClose(t *testing.T) {
	for _, phase := range []string{"ingame-save", "ingame-cancel", "ingame-hidden", "ingame-e2e", "ingame-live-resolution", "ingame-video-rollback", "ingame-custom-resolution"} {
		t.Run(phase, func(t *testing.T) {
			runOptionsConfigChild(t, t.TempDir(), phase, 0)
		})
	}
}

func testOptionsInGameClose(t *testing.T, c *Client, sc *headless.Seat, phase string, _ int) {
	t.Helper()
	strMan = c.Strings()
	openedSize := image.Pt(800, 600)
	if phase == "ingame-custom-resolution" {
		openedSize = image.Pt(928, 522)
	}
	c.setConfiguredGameResolution(openedSize)
	c.Win.SetWindowedSize(openedSize, true)
	guiOptionsRes = image.Pt(640, 480) // A stale pending value before construction.
	if err := os.Mkdir("window", 0o700); err != nil {
		t.Fatal(err)
	}
	// The resolution controls use the stock IDs and geometry in this generated WND.
	var layout strings.Builder
	layout.WriteString("WINDOW\n300 0 0 640 423 USER;\nSTATUS = ENABLED+NOFOCUS;\nCHILD\n")
	for _, id := range []int{310, 311, 312, 313, 314, 320, 330, 331, 332, 333, 334, 341, 361, 362, 363, 371} {
		fmt.Fprintf(&layout, "WINDOW\n%d 0 0 20 20 USER;\nSTATUS = ENABLED+NOFOCUS;\nEND\n", id)
	}
	for i := range originalResolutionOptions {
		fmt.Fprintf(&layout, "WINDOW\n%d 112 %d 140 16 RADIOBUTTON;\nSTATUS = ENABLED+NOFOCUS;\nGROUP = 1;\nEND\n", legacy.OptionsResolutionFirstID+i, 133+16*i)
	}
	for id := 351; id <= 353; id++ {
		fmt.Fprintf(&layout, "WINDOW\n%d 0 0 140 20 HORZSLIDER;\nSTATUS = ENABLED+NOFOCUS;\nDATA = 0 100;\nEND\n", id)
	}
	layout.WriteString("END\nEND\n")
	if err := os.WriteFile(filepath.Join("window", "Options.wnd"), []byte(layout.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	// The real pause-menu owner is required by sub_445C40 after options close.
	// A visible C-owned root exercises its hide branch without unrelated game
	// startup. It is not a replacement for the queued pause-menu E2E.
	quit := c.GUI.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 20, 20, nil)
	quit.SetID(9000)
	legacy.SetEscapeMenuWindow_69DF34(quit)
	t.Cleanup(func() { legacy.SetEscapeMenuWindow_69DF34(nil) })
	if got := legacy.Nox_game_initOptionsInGame_4ADAD0(); got != 1 {
		t.Fatalf("actual in-game Options constructor returned %d", got)
	}
	root := c.GUI.ChildByID(300)
	if root == nil || !root.GetFlags().IsHidden() {
		t.Fatalf("constructor did not publish the hidden native Options root: %p", root)
	}
	if guiOptionsRes != openedSize || viper.GetInt(configVideoWidth) != openedSize.X || viper.GetInt(configVideoHeight) != openedSize.Y {
		t.Fatal("actual constructor did not synchronize the displayed and pending resolution")
	}
	for i, res := range originalResolutionOptions {
		button := root.ChildByID(uint(legacy.OptionsResolutionFirstID + i))
		if button == nil || !button.GetFlags().IsEnabled() || button.GetFlags().IsHidden() {
			t.Fatalf("original resolution button %v is unavailable in-game", res)
		}
		if got := button.DrawData().StateFlags&4 != 0; got != (res == openedSize) {
			t.Errorf("resolution %v selected = %t with game resolution %v", res, got, openedSize)
		}
	}
	for _, ptr := range []unsafe.Pointer{root.C(), root.ChildByID(351).C(), root.ChildByID(351).LastChild().C(), quit.C()} {
		if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(ptr) <= math.MaxUint32 {
			t.Fatalf("native fixture pointer %p did not exceed 4 GiB", ptr)
		}
	}
	initial := image.Pt(640, 480)
	const sentinel = "private in-game legacy sentinel\n"
	writeSentinel := func() {
		t.Helper()
		if err := os.WriteFile("nox.cfg", []byte(sentinel), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if rollback := phase == "ingame-video-rollback"; phase == "ingame-live-resolution" || rollback {
		handles.InitHigh()
		t.Cleanup(handles.Release)
		for _, name := range []string{"default", "large", "number", "small"} {
			if err := os.WriteFile(name+".ttf", goregular.TTF, 0600); err != nil {
				t.Fatal(err)
			}
		}
		if err := c.gameResetVideoMode(false, true); err != nil {
			t.Fatal(err)
		}
		noxflags.SetGame(noxflags.GameFlag29 | noxflags.GameClient)
		gameSetPlayState(3)
		light := noxrender.RGB{R: 83, G: 107, B: 139}
		c.r.Data().SetLightColor_434990(light)
		root.Show()
		writeSentinel()
		var resetSizes []image.Point
		const cut = 80
		if rollback {
			c.resizeGameplayViewport_476700(cut, 0)
			// The real font loader fails after the new pixel buffer is published.
			// Make the font valid again when the old size is restored.
			OnPixBufferResize(func(size image.Point) {
				resetSizes = append(resetSizes, size)
				data := goregular.TTF
				if size == initial {
					data = []byte("invalid font")
				}
				if err := os.WriteFile("default.ttf", data, 0600); err != nil {
					t.Fatal(err)
				}
			})
		}
		control := root.ChildByID(legacy.OptionsResolutionFirstID)
		root.DispatchWindowMessage(&gui.RawEvent{Event: 0x4007, Arg1: uintptr(control.C())})
		if c.pendingGameResolution != initial || noxPixBuffer.img.Size() != openedSize {
			t.Fatal("selection did not queue the resize for the frame boundary")
		}
		if err := c.applyPendingGameResolution(); err != nil {
			t.Fatal(err)
		}
		if rollback {
			if !slices.Equal(resetSizes, []image.Point{initial, openedSize}) || c.pendingGameResolution != (image.Point{}) {
				t.Fatalf("resize attempts = %v, queued mode = %v", resetSizes, c.pendingGameResolution)
			}
			if noxPixBuffer.img.Size() != openedSize || sc.ScreenSize() != openedSize || c.configuredGameResolution() != openedSize ||
				root.GetFlags().IsHidden() || viewportCutPercent_4766D0() != cut || c.r.Data().GetLightColor() != light {
				t.Fatal("failed resolution change did not restore the original view")
			}
			if control.DrawData().StateFlags&4 != 0 || viper.GetInt(configVideoWidth) != openedSize.X || viper.GetInt(configVideoHeight) != openedSize.Y {
				t.Fatal("failed resolution change was still selected")
			}
			data, err := os.ReadFile("nox.cfg")
			if err != nil || string(data) != sentinel {
				t.Fatalf("failed resolution change wrote configuration: %q, %v", data, err)
			}
			return
		}
		if noxPixBuffer.img.Size() != initial || sc.ScreenSize() != initial || c.configuredGameResolution() != initial || root.GetFlags().IsHidden() {
			t.Fatal("the new canvas and window must be active while Options is open")
		}
		if got := c.r.Data().GetLightColor(); got != light {
			t.Fatalf("current scene lighting after resize = %+v, want %+v", got, light)
		}
		data, err := os.ReadFile("nox.cfg")
		if err != nil {
			t.Fatal(err)
		}
		file, err := cfg.Parse(bytes.NewReader(data))
		if err != nil || len(file.Sections) != 2 {
			t.Fatalf("invalid live resolution configuration: %v", err)
		}
		if got, ok := file.Sections[0].Get("VideoMode"); !ok || got != "640 480 16" {
			t.Fatalf("saved VideoMode = %q, want 640 480 16", got)
		}
		return
	}
	if phase == "ingame-save" || phase == "ingame-custom-resolution" {
		// Do not change the selected radio: Close must keep the opened size,
		// not apply the deliberately stale pre-constructor pending value.
		root.Show()
		quit.Show()
		c.UpdateFullScreen(-2)
		legacyConfigWindowMode = -3
		writeSentinel()
		close := root.ChildByID(371)
		if got := gui.EventRespInt(root.DispatchWindowMessage(&gui.RawEvent{Event: 0x4007, Arg1: uintptr(close.C())})); got != 1 {
			t.Fatalf("unchanged-resolution C Close returned %d", got)
		}
		if sc.ScreenSize() != openedSize || c.configuredGameResolution() != openedSize || legacyConfigWindowMode != -2 || !root.GetFlags().IsHidden() {
			t.Fatalf("unchanged-resolution Close changed the size or missed its checkpoint: seat=%v game=%v checkpoint=%d", sc.ScreenSize(), c.configuredGameResolution(), legacyConfigWindowMode)
		}
		data, err := os.ReadFile("nox.cfg")
		if err != nil {
			t.Fatal(err)
		}
		file, err := cfg.Parse(bytes.NewReader(data))
		if err != nil || len(file.Sections) != 2 {
			t.Fatalf("unchanged-resolution Close wrote invalid config: %v", err)
		}
		wantMode := fmt.Sprintf("%d %d 16", openedSize.X, openedSize.Y)
		if mode, ok := file.Sections[0].Get("VideoMode"); !ok || mode != wantMode {
			t.Fatalf("unchanged-resolution Close wrote %q, want %q", mode, wantMode)
		}
		if phase == "ingame-custom-resolution" {
			return
		}
	}
	for index, res := range originalResolutionOptions {
		// API staging: reopening the real constructor-owned root is intentional;
		// mouse routing, draw-buffer rebuild and game-loop resize are separate.
		root.Show()
		quit.Show()
		c.setConfiguredGameResolution(initial)
		c.UpdateFullScreen(-3)
		c.Win.SetWindowedSize(initial, true)
		c.UpdateFullScreen(-2) // Live borderless, different from the save checkpoint.
		legacyConfigWindowMode = -3
		writeSentinel()
		control := root.ChildByID(uint(legacy.OptionsResolutionFirstID + index))
		if control == nil {
			t.Fatalf("constructor did not create resolution %d", index)
		}
		if got := gui.EventRespInt(root.DispatchWindowMessage(&gui.RawEvent{Event: 0x4007, Arg1: uintptr(control.C())})); got != 1 {
			t.Fatalf("C resolution %d returned %d", index, got)
		}
		if guiOptionsRes != res || viper.GetInt(configVideoWidth) != res.X || viper.GetInt(configVideoHeight) != res.Y {
			t.Fatalf("C selection %d did not reach the real configuration handler", index)
		}
		if sc.ScreenSize() != initial || c.configuredGameResolution() != initial || legacyConfigWindowMode != -3 {
			t.Fatal("resolution selection applied before options close")
		}
		switch phase {
		case "ingame-cancel":
			legacy.CloseInGameOptions_4AD9B0(1) // Existing non-saving hide, e.g. observer transition.
		case "ingame-hidden":
			root.Hide()
			legacy.CloseInGameOptions_4AD9B0(0) // Already hidden is an original no-op.
		default:
			close := root.ChildByID(371)
			if got := gui.EventRespInt(root.DispatchWindowMessage(&gui.RawEvent{Event: 0x4007, Arg1: uintptr(close.C())})); got != 1 {
				t.Fatalf("C Close returned %d", got)
			}
		}
		if !root.GetFlags().IsHidden() {
			t.Fatal("options close/hide left its native root visible")
		}
		wantMode, wantCheckpoint := initial, -3
		if phase == "ingame-save" {
			wantMode, wantCheckpoint = res, -2
		}
		if got := sc.ScreenSize(); got != initial || c.configuredGameResolution() != wantMode || legacyConfigWindowMode != wantCheckpoint {
			t.Errorf("%s resolution %d: seat=%v game=%v checkpoint=%d; want %v/%v/%d", phase, index, got, c.configuredGameResolution(), legacyConfigWindowMode, initial, wantMode, wantCheckpoint)
		}
		data, err := os.ReadFile("nox.cfg")
		if err != nil {
			t.Fatal(err)
		}
		if phase != "ingame-save" {
			if string(data) != sentinel {
				t.Fatal("non-saving/hidden/E2E close changed legacy disk config")
			}
			continue
		}
		file, err := cfg.Parse(bytes.NewReader(data))
		if err != nil || len(file.Sections) != 2 {
			t.Fatalf("actual in-game writer produced invalid config: %v", err)
		}
		if got, ok := file.Sections[0].Get("Fullscreen"); !ok || got != "-2" {
			t.Errorf("Close did not save the synchronized live window mode: %q present=%t", got, ok)
		}
		if got, ok := file.Sections[0].Get("VideoMode"); !ok || got != fmt.Sprintf("%d %d 16", res.X, res.Y) {
			t.Errorf("Close did not save the actual game dimensions: %q present=%t", got, ok)
		}
	}
	if env.IsE2E() != (phase == "ingame-e2e") {
		t.Fatal("wrong E2E isolation")
	}
}
