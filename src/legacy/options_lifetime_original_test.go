//go:build !cgo

package legacy

import (
	"image"
	"slices"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
)

func TestOptionsKeyboardSlideOut4AB0C0(t *testing.T) {
	oldRoot, oldAnim, oldChecks := shellOptionsRoot_7141AC, shellOptionsAnimation_7141C0, optionsAudioChecks
	oldClient, oldSound, oldSlide := GetClient, ClientPlaySoundSpecial, StartOptionsMenuSlideOut_4AA9C0
	oldState := gui.AnimGlobalState()
	t.Cleanup(func() {
		gui.SetAnimGlobalState(oldState)
		shellOptionsRoot_7141AC, shellOptionsAnimation_7141C0, optionsAudioChecks = oldRoot, oldAnim, oldChecks
		GetClient, ClientPlaySoundSpecial, StartOptionsMenuSlideOut_4AA9C0 = oldClient, oldSound, oldSlide
		gui.RegisterAnimationProcC(inputBindingABI.shellEntry_4CB880, openShellInputBindings_4CB880)
	})
	for _, foreign := range []bool{false, true} {
		g := gui.New(nil)
		t.Cleanup(g.DestroyAll)
		owner := g
		if foreign {
			owner = gui.New(nil)
			t.Cleanup(owner.DestroyAll)
		}
		GetClient = func() Client { return clientMeterWindowTestClient{front: &client.Client{GUI: g}} }
		root := owner.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
		button := owner.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 50, 20, nil)
		button.SetID(341)
		anim := gui.NewAnim(root, image.Point{}, image.Pt(0, -480), image.Pt(0, 20), image.Pt(0, -20))
		shellOptionsRoot_7141AC, shellOptionsAnimation_7141C0 = root, anim
		for i := range optionsAudioChecks {
			optionsAudioChecks[i] = button
		}
		var order []string
		StartOptionsMenuSlideOut_4AA9C0 = func() int { order = append(order, "slide"); return 1 }
		ClientPlaySoundSpecial = func(id sound.ID, volume int) {
			if id != 921 || volume != 100 {
				t.Errorf("click sound %d at %d", id, volume)
			}
			order = append(order, "sound")
		}
		gui.RegisterAnimationProcC(inputBindingABI.shellEntry_4CB880, func() int32 {
			if root.Flags.Has(gui.StatusDestroyed) == foreign || shellOptionsRoot_7141AC != nil || shellOptionsAnimation_7141C0 != nil || optionsAudioChecks != [optionsAudioChannelCount]*gui.Window{} {
				t.Errorf("incorrect options ownership or retained controls before callback, foreign=%v", foreign)
			}
			order = append(order, "keyboard")
			return 1
		})
		if dispatchMainMenuOptionsEvent_4AABE0(gui.EventControlActivated, button, 0) != 1 ||
			anim.SlideOutDoneCallback != shellOptionsIDs.keyboardOut || anim.AfterSlideOutCallback != inputBindingABI.shellEntry_4CB880 {
			t.Fatal("keyboard transition was not installed")
		}
		if gui.CallAnimationProc(anim.SlideOutDoneCallback) != 1 || !slices.Equal(order, []string{"slide", "sound", "keyboard"}) {
			t.Errorf("transition order %v", order)
		}
	}
}

func TestServerAccessLoadFailure4541D0(t *testing.T) {
	useLocalizedVariantTestCatalog(t, strman.New())
	oldClient, oldLoad, oldAccess := GetClient, Nox_new_window_from_file, *serverAccessWindows
	t.Cleanup(func() { GetClient, Nox_new_window_from_file, *serverAccessWindows = oldClient, oldLoad, oldAccess })
	g := gui.New(nil)
	t.Cleanup(g.DestroyAll)
	parent := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
	unrelated := g.NewWindowRaw(parent, gui.StatusEnabled, 0, 0, 30, 20, nil)
	unrelated.SetID(10102)
	for _, tc := range []struct {
		height int
		file   string
	}{{10, "access.wnd"}, {11, "laccess.wnd"}} {
		*serverAccessWindows = serverAccessWindowState{}
		tabWidth, calls := 17, 0
		GetClient = func() Client {
			return clientMeterWindowTestClient{front: &client.Client{GUI: g}, render: serverOptionCallbackTestRender{fontHeight: tc.height, tabWidth: &tabWidth}}
		}
		Nox_new_window_from_file = func(name string, proc gui.WindowFunc) *gui.Window {
			calls++
			if name != tc.file || proc == nil {
				t.Errorf("load %q, want %q with callback", name, tc.file)
			}
			return nil
		}
		if got := openServerAccess_4541D0(parent); got != nil || calls != 1 || tabWidth != 17 || serverAccessWindows.root != nil || serverAccessWindows.closedCheckbox_6D39A4 != nil {
			t.Fatalf("%q: got %p calls %d tab width %d, root %p checkbox %p", tc.file, got, calls, tabWidth, serverAccessWindows.root, serverAccessWindows.closedCheckbox_6D39A4)
		}
	}
}
