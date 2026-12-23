package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
)

func TestClientConnectionTransitionMatchesGAMEEXE43C720(t *testing.T) {
	var fixture struct {
		GameExeSHA256 string `json:"game_exe_sha256"`
		Cases         []struct {
			Before, Requested, After uint32
			DuringHide               *uint32 `json:"during_hide"`
			Events                   []struct {
				Name                 string
				Argument, Connection uint32
			}
		}
	}
	data, err := os.ReadFile("testdata/client_connection_original_43c720.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.GameExeSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || len(fixture.Cases) != 27 {
		t.Fatal("unexpected GAME.EXE connection reference")
	}

	const acquired = int32(-2147483647)
	for _, tc := range fixture.Cases {
		name := fmt.Sprintf("%#x to %#x", tc.Before, tc.Requested)
		if tc.DuringHide != nil {
			name += fmt.Sprintf(" with focus callback %#x", *tc.DuringHide)
		}
		t.Run(name, func(t *testing.T) {
			oldWord := SwapClientConnectionWord_69B828(tc.Before)
			oldAcquired := clientGameSettingsAcquired_4169C0()
			oldClient, oldWindows, oldChildren := GetClient, *serverWindows, serverOptionChildren
			oldAccess, oldRoster, oldName := *serverAccessWindows, *serverRoster, serverOptionsNameEntry_6D3D84
			oldGeneral, oldPerformance := serverGeneralWindow, serverPerformanceWindow
			needInit := legacyWords.serverOptionRulesNeedInit_5A6A78
			t.Cleanup(func() {
				SwapClientConnectionWord_69B828(oldWord)
				settingsAcquiredNative4169D0(oldAcquired)
				GetClient, *serverWindows, serverOptionChildren = oldClient, oldWindows, oldChildren
				*serverAccessWindows, *serverRoster, serverOptionsNameEntry_6D3D84 = oldAccess, oldRoster, oldName
				serverGeneralWindow, serverPerformanceWindow = oldGeneral, oldPerformance
				legacyWords.serverOptionRulesNeedInit_5A6A78 = needInit
			})
			settingsAcquiredNative4169D0(acquired)
			legacyWords.serverOptionRulesNeedInit_5A6A78 = 0
			*serverWindows, serverOptionChildren, *serverAccessWindows = serverWindowState{}, serverOptionWindowChildren{}, serverAccessWindowState{}
			serverGeneralWindow, serverPerformanceWindow = nil, nil
			accessListNativeClear416720(&serverRoster.players)
			accessListNativeClear416720(&serverRoster.teams)

			g := gui.NewHigh(nil)
			GetClient = func() Client { return clientMeterWindowTestClient{front: &client.Client{GUI: g}} }
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 64, 64, nil)
			entry := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 16, 16, nil)
			serverWindows.options = root
			var seen []uint32
			entry.SetMessageProc(func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
				switch ev {
				case gui.WindowFocusGained:
					return gui.RawEventResp(1)
				case gui.WindowFocusLost:
					seen = append(seen, ClientConnectionWord_43C700())
					if clientGameSettingsAcquired_4169C0() != acquired {
						t.Error("settings were cleared before the window lost focus")
					}
					if tc.DuringHide != nil {
						SwapClientConnectionWord_69B828(*tc.DuringHide)
					}
				}
				return nil
			})
			g.Focus(entry)
			t.Cleanup(func() {
				if serverWindows.options == root {
					entry.SetMessageProc(nil)
				}
				g.DestroyAll()
			})

			if got := ClientConnectionWord_43C700(); got != tc.Before {
				t.Fatalf("installed word %#x, original %#x", got, tc.Before)
			}
			SetClientConnectionWord_43C720(tc.Requested)
			if got := ClientConnectionWord_43C700(); got != tc.After {
				t.Errorf("final word %#x, original %#x", got, tc.After)
			}
			wantAcquired := acquired
			if len(tc.Events) == 0 {
				if len(seen) != 0 || serverWindows.options != root {
					t.Error("the options window closed without an original hide call")
				}
			} else {
				if len(tc.Events) != 2 {
					t.Fatal("expected two original cleanup calls")
				}
				hide, settings := tc.Events[0], tc.Events[1]
				if hide.Name != "hide" || settings.Name != "settings" ||
					hide.Argument != 0 || settings.Argument != 0 || settings.Connection != tc.After {
					t.Fatal("unexpected original cleanup sequence")
				}
				if len(seen) != 1 || seen[0] != hide.Connection || serverWindows.options != nil || g.Focused() != nil ||
					legacyWords.serverOptionRulesNeedInit_5A6A78 != 0 {
					t.Errorf("unexpected options cleanup: focus words %x, options %p", seen, serverWindows.options)
				}
				wantAcquired = 0
			}
			if got := clientGameSettingsAcquired_4169C0(); got != wantAcquired {
				t.Errorf("settings acquired %#x, want %#x", uint32(got), uint32(wantAcquired))
			}
		})
	}
}
