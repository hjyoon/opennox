//go:build !server

package opennox

import (
	"fmt"
	"image"
	"os"
	"testing"

	"github.com/opennox/opennox/v1/client/seat/headless"
	"github.com/opennox/opennox/v1/legacy"
)

// API fixture with an actual renderer and headless seat.
// The actual in-game constructor/Close path has its own integration fixture.
func TestOptionsVideoApply(t *testing.T) {
	for _, phase := range []string{"video-apply", "video-apply-e2e"} {
		t.Run(phase, func(t *testing.T) {
			runOptionsConfigChild(t, t.TempDir(), phase, 0)
		})
	}
}

func testOptionsVideoApply(t *testing.T, c *Client, sc *headless.Seat, phase string) {
	t.Helper()
	const sentinel = "private options apply sentinel\n"
	for _, path := range []string{"nox.cfg", "opennox.yml"} {
		if err := os.WriteFile(path, []byte(sentinel), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	initial := image.Pt(640, 480)
	menuWindow := image.Pt(900, 700)
	for index, res := range getResolutionOptions() {
		if res == (image.Point{}) {
			continue
		}
		for _, mode := range []int{-3, -1, -2} {
			c.setConfiguredGameResolution(initial)
			c.UpdateFullScreen(-3)
			c.Win.SetWindowedSize(image.Point{}, true)
			sc.ResizeScreen(menuWindow)
			c.UpdateFullScreen(mode)
			legacyConfigWindowMode = 99 // A deliberately different save checkpoint.
			guiOptionsRes = res
			legacy.Nox_video_applyOptions()
			wantSize, wantCheckpoint := res, mode
			if phase == "video-apply-e2e" {
				wantSize, wantCheckpoint = initial, 99
			}
			if sc.ScreenSize() != menuWindow || c.configuredGameResolution() != wantSize || legacyConfigWindowMode != wantCheckpoint || c.GetWindowMode() != mode {
				t.Fatalf("%s resolution %d mode %d: seat=%v game=%v checkpoint=%d live=%d; want %v/%v/%d", phase, index, mode, sc.ScreenSize(), c.configuredGameResolution(), legacyConfigWindowMode, c.GetWindowMode(), menuWindow, wantSize, wantCheckpoint)
			}
		}
	}
	for _, path := range []string{"nox.cfg", "opennox.yml"} {
		if data, err := os.ReadFile(path); err != nil || string(data) != sentinel {
			t.Fatal(fmt.Sprintf("apply-only operation changed %s: %v", path, err))
		}
	}
}
