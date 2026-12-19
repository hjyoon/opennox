package opennox

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
)

func TestInputConfigButtonsKeepOriginalControlID(t *testing.T) {
	type click struct {
		Shell, Back                    bool
		Event, ID, Replacement, Result int
		Pickup                         int
		Config                         string
		Sounds                         [][2]int
	}
	clickSound := [][2]int{{921, 100}}
	cases := []click{
		{Event: 0x4007, ID: 971, Replacement: 973, Pickup: 0, Sounds: clickSound},
		{Shell: true, Event: 0x4007, ID: 973, Replacement: 931, Pickup: 2, Sounds: clickSound},
		{Event: 0x4007, ID: 931, Replacement: 973, Pickup: 1, Config: "nox.cfg", Sounds: clickSound},
		{Shell: true, Event: 0x4007, ID: 933, Replacement: 973, Pickup: 1, Config: "default.cfg", Sounds: clickSound},
		{Shell: true, Event: 0x4007, ID: 932, Replacement: 973, Pickup: 1, Back: true, Sounds: clickSound},
		{Event: 23, Result: 1, Pickup: 1},
	}
	if path := os.Getenv("NOX_ORIGINAL_INPUT_BUTTONS"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &cases); err != nil {
			t.Fatal(err)
		}
		t.Logf("comparing %d GAME.EXE InputCfg button dispatches", len(cases))
	}
	oldPickup, oldSound := legacy.PickupMouseButton_430AF0(), legacy.ClientPlaySoundSpecial
	t.Cleanup(func() {
		legacy.SetPickupMouseButton_430AA0(oldPickup)
		legacy.ClientPlaySoundSpecial = oldSound
	})
	for i, tc := range cases {
		t.Run(fmt.Sprintf("shell=%t/id=%d/event=%#x/case=%d", tc.Shell, tc.ID, tc.Event, i), func(t *testing.T) {
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 150, 60, nil)
			button := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 50, 20, nil)
			button.SetID(uint(tc.ID))
			legacy.SetPickupMouseButton_430AA0(1)
			var sounds [][2]int
			legacy.ClientPlaySoundSpecial = func(id sound.ID, volume int) {
				sounds = append(sounds, [2]int{int(id), volume})
				button.SetID(uint(tc.Replacement))
			}

			var got int
			if tc.ID == 931 || tc.ID == 932 || tc.ID == 933 {
				var reloaded string
				var backed, synced bool
				radio := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 50, 20, nil)
				radio.SetID(972)
				radio.SetMessageProc(func(_ *gui.Window, e gui.WindowEvent) gui.WindowEventResp {
					if e.EventCode() == gui.EventRadioButtonSelect {
						if reloaded == "" {
							t.Error("pickup radio refreshed before reload")
						}
						synced = true
					}
					return nil
				})
				got = handleInputOptionsEvent(tc.Event, button.C(), func(config string) { reloaded = config }, func() { backed = true })
				if reloaded != tc.Config || backed != tc.Back || synced != (tc.Config != "") {
					t.Errorf("config=%q back=%t radio=%t, want %q back=%t radio=%t", reloaded, backed, synced, tc.Config, tc.Back, tc.Config != "")
				}
			} else {
				dispatch := handleGameInputOptionsEvent_4C3A90
				if tc.Shell {
					dispatch = handleMenuInputOptionsEvent_4CBE70
				}
				got = dispatch(0, tc.Event, button.C(), 0)
			}
			if pickup := legacy.PickupMouseButton_430AF0(); got != tc.Result || pickup != tc.Pickup || !slices.Equal(sounds, tc.Sounds) {
				t.Errorf("return=%d pickup=%d sounds=%v, want %d pickup=%d sounds=%v", got, pickup, sounds, tc.Result, tc.Pickup, tc.Sounds)
			}
		})
	}
}
