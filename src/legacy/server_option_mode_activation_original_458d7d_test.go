package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestServerOptionModeActivationOriginal458D7D(t *testing.T) {
	// GAME.EXE executes the button dispatcher and window show/capture
	// routines, with observers at the sound and list message boundaries.
	var fixture struct {
		GameExeSHA256 string
		Strings       map[string][]string
		Cases         []struct {
			Name, Captured, CaptureAfter, ActiveAfter string
			SwapAtSound                               *string
			ChangeButton                              uint
			OpenA, OpenB, SwitchAtClear, Cold         bool
			Result                                    uintptr
			Events                                    []string
		}
	}
	raw, err := os.ReadFile("testdata/server_option_mode_activation_original_458d7d.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original mode dropdown activation fixtures")
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			useLocalizedVariantTestCatalog(t, serverOptionModeTestCatalog(t, fixture.Strings))
			if !tc.Cold {
				loadServerOptionModeTitles_457410()
			}
			oldClient, oldSound, oldRoot := GetClient, ClientPlaySoundSpecial, serverWindows.options
			t.Cleanup(func() { GetClient, ClientPlaySoundSpecial, serverWindows.options = oldClient, oldSound, oldRoot })
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			GetClient = func() Client { return clientMeterWindowTestClient{front: &client.Client{GUI: g}} }
			roots, lists, buttons := make(map[string]*gui.Window), make(map[string]*gui.Window), make(map[string]*gui.Window)
			var events []string
			for _, role := range []string{"a", "b"} {
				root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, serverOptionEventCallback)
				roots[role] = root
				button := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 10, nil)
				button.SetID(serverOptionModeButtonID)
				buttons[role] = button
				list := g.NewWindowRaw(root, gui.StatusEnabled|gui.StatusHidden, 0, 0, 40, 40, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					switch event.EventCode() {
					case gui.EventListClear:
						events = append(events, role+":clear")
						if tc.SwitchAtClear {
							serverWindows.options = roots["b"]
						}
					case gui.EventListAddText:
						word, detail := event.EventArgsC()
						if uint32(detail) != 0xffffffff {
							t.Errorf("mode row color = %#x, want default", detail)
						}
						title := alloc.GoString16((*uint16)(alloc.PointerFromNativeWord(word)))
						events = append(events, role+":row:"+title)
					}
					return nil
				})
				list.SetID(serverOptionModeListID)
				lists[role] = list
			}
			serverWindows.options = roots["a"]
			if tc.Captured != "" {
				lists[tc.Captured].Capture(true)
			}
			ClientPlaySoundSpecial = func(id sound.ID, volume int) {
				events = append(events, fmt.Sprintf("sound:%d:%d", id, volume))
				if tc.SwapAtSound != nil {
					serverWindows.options = roots[*tc.SwapAtSound]
				}
				if tc.ChangeButton != 0 {
					buttons["a"].SetID(tc.ChangeButton)
				}
			}
			reply := roots["a"].DispatchWindowMessage(gui.AsWindowPointerEvent(gui.EventControlActivated, buttons["a"].C(), 0))
			if reply == nil || reply.EventRespC() != tc.Result {
				t.Errorf("activation = %v, want %d", reply, tc.Result)
			}
			if !slices.Equal(events, tc.Events) {
				t.Errorf("mode list events = %q, want %q", events, tc.Events)
			}
			if openA, openB := !lists["a"].GetFlags().IsHidden(), !lists["b"].GetFlags().IsHidden(); openA != tc.OpenA || openB != tc.OpenB {
				t.Errorf("visible lists = %t, %t, want %t, %t", openA, openB, tc.OpenA, tc.OpenB)
			}
			if g.Captured() != lists[tc.CaptureAfter] || serverWindows.options != roots[tc.ActiveAfter] {
				t.Errorf("expected capture %q and active root %q", tc.CaptureAfter, tc.ActiveAfter)
			}
		})
	}
}
