//go:build !server

package opennox

import (
	"image"
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

func TestClientDrawingTarget444AC0(t *testing.T) {
	lock := memmap.PtrUint32(0x5D4594, legacyRenderLockInitializedOffset_69D778)
	pitch := memmap.PtrUint32(0x973F18, backBufferBytePitchOffset_973FA0)
	words := memmap.PtrUint32(0x973F18, backBufferDwordsPerRowOffset_974844)
	flip := memmap.PtrUint32(0x973F18, backBufferCanFlipOffset_974858)
	oldLock, oldPitch, oldWords, oldFlip := *lock, *pitch, *words, *flip
	oldFlags, oldClient := nox_video_renderTargetFlags, noxClient
	t.Cleanup(func() {
		*lock, *pitch, *words, *flip = oldLock, oldPitch, oldWords, oldFlip
		nox_video_renderTargetFlags, noxClient = oldFlags, oldClient
	})
	noxClient = &Client{}
	for _, flags := range []int{0x04, 0x14, 0x15, 0x16} {
		*lock = 0
		if err := initClientDrawing_444AC0(671, 480, flags); err == nil {
			t.Errorf("accepted direct pixel flags %#x", flags)
		}
		if *lock != 0 || nox_video_renderTargetFlags != oldFlags || *pitch != oldPitch || *words != oldWords || *flip != oldFlip {
			t.Fatalf("rejected flags %#x changed the active drawing state", flags)
		}
	}
	for _, flags := range []int{0, 0x10, 0x18, 0x100, 0x318} {
		for _, width := range []int{640, 641, 671, 672, 800, 1024} {
			if err := initClientDrawing_444AC0(width, 480, flags); err != nil {
				t.Fatal(err)
			}
			aligned := uint32(width / 32 * 32)
			if *lock != 1 || *pitch != 2*aligned || *words != aligned/2 || *flip != 1 || nox_video_renderTargetFlags != flags|0x120 {
				t.Errorf("width %d flags %#x: lock %d pitch %d words %d flip %d flags %#x", width, flags, *lock, *pitch, *words, *flip, nox_video_renderTargetFlags)
			}
		}
	}
}

func TestOptionsSlideOutAtFixedDepth4AAA10(t *testing.T) {
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	oldState, oldBack := gui.AnimGlobalState(), optionsBackWindow_713830
	oldRoot, oldAnim := legacy.ShellOptionsRoot_7141AC(), legacy.ShellOptionsAnimation_7141C0()
	t.Cleanup(func() {
		gui.SetAnimGlobalState(oldState)
		optionsBackWindow_713830 = oldBack
		legacy.OptionsStoreRoot4AA6B0(oldRoot)
		legacy.OptionsStoreAnimation4AA6B0(oldAnim)
	})
	optionsBackWindow_713830 = g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	button := g.NewWindowRaw(optionsBackWindow_713830, 0, 0, 0, 30, 20, nil)
	button.SetID(151)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	anim := gui.NewAnim(root, image.Point{}, image.Pt(0, -480), image.Pt(0, 20), image.Pt(0, -20))
	legacy.OptionsStoreRoot4AA6B0(root)
	legacy.OptionsStoreAnimation4AA6B0(anim)
	calls := 0
	callback := gui.RegisterGoAnimationProc(func() int32 {
		calls++
		if !button.GetFlags().IsEnabled() || !root.Flags.Has(gui.StatusDestroyed) {
			t.Error("transition ran before the options window was closed and its button enabled")
		}
		return 0
	})
	t.Cleanup(func() { gui.RegisterAnimationProcC(callback, nil) })
	anim.AfterSlideOutCallback = callback
	if result := finishOptionsMenuSlideOut_4AAA10(); result != 1 || calls != 1 {
		t.Fatalf("exit result %d, callback count %d", result, calls)
	}
}
