//go:build !server

package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/legacy/timer"
)

type inGameOptionsSetupClient struct {
	Client
	advanced func(*gui.Window)
}

func (c inGameOptionsSetupClient) NewGUIAdvOptsOn(w *gui.Window) { c.advanced(w) }

func TestInGameOptionsAudioSetupReadsLiveResources(t *testing.T) {
	type setupCase struct {
		Created     bool
		RebindRoot  bool `json:"rebind_root"`
		RebindTimer bool `json:"rebind_timer"`
		Enabled     [3]uint32
		Result      int
		Root        uint
		Events      []string
		Flags       [3]uint32
	}
	want := []string{"new:Options.wnd", "advanced:700"}
	for channel := range 3 {
		id := 351 + channel
		want = append(want,
			fmt.Sprintf("image:%d:24x20:OptionsVolumeSliderLit", id),
			fmt.Sprintf("image:%d:24x20:OptionsVolumeSliderLit", id),
			fmt.Sprintf("image:%d:24x20:OptionsVolumeSlider", id),
			fmt.Sprintf("event:%d:400b:0:16384", id),
			fmt.Sprintf("event:%d:400a:%d:0", id, 800+channel),
		)
	}
	cases := []setupCase{
		{Events: []string{"new:Options.wnd"}, Flags: [3]uint32{0xAB, 0xAB, 0xAB}},
		{Created: true, RebindRoot: true, RebindTimer: true, Enabled: [3]uint32{1, 0, 2},
			Result: 1, Root: 701, Events: want, Flags: [3]uint32{0xAF, 0xAB, 0xAB}},
	}
	if path := os.Getenv("NOX_ORIGINAL_OPTIONS_AUDIO_SETUP"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &cases); err != nil {
			t.Fatal(err)
		}
		t.Logf("comparing %d original in-game Options construction traces", len(cases))
	}

	for _, tc := range cases {
		name := fmt.Sprintf("created-%t/root-%t/timer-%t/flags-%d", tc.Created, tc.RebindRoot, tc.RebindTimer, tc.Enabled)
		t.Run(name, func(t *testing.T) {
			g := gui.NewHigh(nil)
			oldState, oldAudio := inGameOptionsWindows, *clientAudioStorage
			oldDialogTimer, oldDialog := audioPointers.dialogVolumeTimers_5A4FE4, briefingStorage.dialogEnabled_5A4FE0
			oldFX, oldDepth := uint32(EffectsAudioEnabled_453070()), legacyWords.optionsRequestedDisplayDepth_5B1350
			oldClient, oldLoadWindow, oldLoadImage := GetClient, Nox_new_window_from_file, Nox_xxx_gLoadImg
			oldSetMode, oldFullscreen := Nox_video_setMenuOptions, Nox_video_getFullScreen
			t.Cleanup(func() {
				g.DestroyAll()
				inGameOptionsWindows, *clientAudioStorage = oldState, oldAudio
				audioPointers.dialogVolumeTimers_5A4FE4, briefingStorage.dialogEnabled_5A4FE0 = oldDialogTimer, oldDialog
				setAudioEffectsEnabled(oldFX)
				legacyWords.optionsRequestedDisplayDepth_5B1350 = oldDepth
				GetClient, Nox_new_window_from_file, Nox_xxx_gLoadImg = oldClient, oldLoadWindow, oldLoadImage
				Nox_video_setMenuOptions, Nox_video_getFullScreen = oldSetMode, oldFullscreen
			})

			var events []string
			var timers, replacement [3]timer.Timer
			slots := [...]*unsafe.Pointer{
				&clientAudioStorage.effectsVolumeTimers_5A601C, &audioPointers.dialogVolumeTimers_5A4FE4,
				&clientAudioStorage.musicVolumeTimers_59DBEC,
			}
			for channel, slot := range slots {
				timers[channel].Current = uint32(100+channel)<<16 | 0x1234
				replacement[channel].Current = uint32(800+channel)<<16 | 0xFEDC
				*slot = unsafe.Pointer(&timers[channel])
			}
			setAudioEffectsEnabled(tc.Enabled[0])
			briefingStorage.dialogEnabled_5A4FE0 = tc.Enabled[1]
			clientAudioStorage.musicEnabled_59DBE4 = tc.Enabled[2]

			var roots [2]*gui.Window
			for i := range roots {
				root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 423, nil)
				root.SetID(700 + uint(i))
				roots[i] = root
				for channel := range slots {
					slider := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 140, 20, func(w *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
						code := event.EventCode()
						if code == gui.EventSliderSetValue || code == gui.EventSliderSetRange {
							a, b := event.EventArgsC()
							events = append(events, fmt.Sprintf("event:%d:%x:%d:%d", w.ID(), code, a, b))
							if code == gui.EventSliderSetRange && tc.RebindTimer {
								*slots[channel] = unsafe.Pointer(&replacement[channel])
							}
						}
						return nil
					})
					slider.SetID(351 + uint(channel))
					g.NewWindowRaw(slider, gui.StatusEnabled, 0, 0, 13, 15, nil)
					check := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 20, nil)
					check.SetID(361 + uint(channel))
					check.DrawData().StateFlags = 0xAB
				}
			}
			inGameOptionsWindows.root = roots[1]
			Nox_new_window_from_file = func(name string, _ gui.WindowFunc) *gui.Window {
				events = append(events, "new:"+name)
				if tc.Created {
					return roots[0]
				}
				return nil
			}
			GetClient = func() Client {
				return inGameOptionsSetupClient{advanced: func(w *gui.Window) {
					events = append(events, fmt.Sprintf("advanced:%d", w.ID()))
					if tc.RebindRoot {
						inGameOptionsWindows.root = roots[1]
					}
				}}
			}
			loads := 0
			Nox_xxx_gLoadImg = func(name string) *noxrender.Image {
				rootID, channel := inGameOptionsWindows.root.ID(), loads/3
				// A lookup before window creation has no configured thumb.
				if rootID >= 700 && rootID < 702 && channel < 3 {
					slider := roots[rootID-700].ChildByID(351 + uint(channel))
					size := slider.LastChild().Size()
					events = append(events, fmt.Sprintf("image:%d:%dx%d:%s", slider.ID(), size.X, size.Y, name))
				}
				loads++
				return nil
			}
			Nox_video_setMenuOptions = func(*gui.Window) {}
			Nox_video_getFullScreen = func() int { return 0 }

			result := Nox_game_initOptionsInGame_4ADAD0()
			rootID := inGameOptionsWindows.root.ID()
			flagsOwner := roots[0]
			if tc.Created && tc.RebindRoot {
				flagsOwner = roots[1]
			}
			var flags [3]uint32
			for channel := range slots {
				flags[channel] = flagsOwner.ChildByID(361 + uint(channel)).DrawData().StateFlags
			}
			// The native child lookup is traced separately in the oracle.
			wantEvents := slices.DeleteFunc(slices.Clone(tc.Events), func(event string) bool {
				return strings.HasPrefix(event, "child:")
			})
			if result != tc.Result || rootID != tc.Root || flags != tc.Flags || !slices.Equal(events, wantEvents) {
				t.Fatalf("result=%d root=%d flags=%#x events=%q; want result=%d root=%d flags=%#x events=%q",
					result, rootID, flags, events, tc.Result, tc.Root, tc.Flags, wantEvents)
			}
		})
	}
}
