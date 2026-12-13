//go:build cgo

package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
)

// These are unit-test callbacks, not E2E input. The headless audit must still
// reach this procedure through the stock Options.wnd and actual mouse events.
func TestOptionsInGame4ADF30NativeExtensionDispatch(t *testing.T) {
	g := gui.NewHigh(nil)
	t.Cleanup(g.DestroyAll)
	root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	control := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 70, 12, nil)
	root.SetMessageProcC(OptionsInGameProc4ADF30())
	if unsafe.Sizeof(uintptr(0)) == 8 {
		for _, win := range []*gui.Window{root, control} {
			if uintptr(win.C()) <= math.MaxUint32 {
				t.Fatalf("native window %p did not exceed 4 GiB", win)
			}
		}
	}

	oldExtension, oldSound, oldFullscreen := Nox_gui_menu_proc_ext, ClientPlaySoundSpecial, Nox_video_setFullScreen
	t.Cleanup(func() {
		Nox_gui_menu_proc_ext, ClientPlaySoundSpecial, Nox_video_setFullScreen = oldExtension, oldSound, oldFullscreen
	})
	var ids []int
	var sounds []sound.ID
	var result int32
	windowMode := -1
	Nox_video_setFullScreen = func(mode int) { windowMode = mode }
	Nox_gui_menu_proc_ext = func(id int) int {
		ids = append(ids, id)
		return int(result)
	}
	ClientPlaySoundSpecial = func(id sound.ID, volume int) {
		if volume != 100 {
			t.Fatalf("sound volume=%d, want 100", volume)
		}
		sounds = append(sounds, id)
	}
	click := func() int {
		return gui.EventRespInt(root.DispatchWindowMessage(&gui.RawEvent{
			Event: 0x4007, Arg1: uintptr(control.C()), Arg2: ^uintptr(0),
		}))
	}
	for _, id := range []int{321, 322, 323, 380, 381, 382, 383, 384, 385, 386, 387, 388, 389} {
		control.SetID(uint(id))
		for _, value := range []int32{math.MinInt32, -1, 0, 1, math.MaxInt32} {
			result = value
			ids, sounds = nil, nil
			if got := click(); got != int(value) {
				t.Fatalf("id=%d: C return=%d, want signed DWORD %d", id, got, value)
			}
			if len(ids) != 1 || ids[0] != id || len(sounds) != 0 {
				t.Fatalf("id=%d: extension=%v sounds=%v, want one delegate and no duplicate sound", id, ids, sounds)
			}
		}
	}
	// Other controls use the native sound and window-mode dispatch.
	for _, check := range []struct {
		id   uint
		mode int
	}{
		{0, -1}, {310, -1}, {320, -1}, {330, -1},
		{OptionsColor8BitID, -1}, {OptionsColor16BitID, -1},
		{OptionsFullscreenID, 1}, {OptionsWindowedID, 0}, {379, -1}, {math.MaxUint32, -1},
	} {
		control.SetID(check.id)
		ids, sounds = nil, nil
		windowMode = -1
		if got := click(); got != 1 || len(ids) != 0 || len(sounds) != 1 || sounds[0] != sound.SoundShellClick {
			t.Fatalf("legacy id=%d: return=%d extension=%v sounds=%v", check.id, got, ids, sounds)
		}
		if windowMode != check.mode {
			t.Errorf("legacy id=%d: fullscreen callback = %d, want %d", check.id, windowMode, check.mode)
		}
	}
	for _, event := range []int{1, 2, 21, 23, 0x4000, 0x4006, 0x4008, 0x400a} {
		ids, sounds = nil, nil
		if got := gui.EventRespInt(root.DispatchWindowMessage(&gui.RawEvent{Event: event})); got != 0 || len(ids) != 0 || len(sounds) != 0 {
			t.Fatalf("event=%#x: return=%d extension=%v sounds=%v", event, got, ids, sounds)
		}
	}
	t.Logf("C procedure=%p native root=%p control=%p", OptionsInGameProc4ADF30(), root, control)
}
