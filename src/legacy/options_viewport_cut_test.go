package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
)

type optionsViewportTestClient struct{ Client }

func (optionsViewportTestClient) GUIAdvVideoOptsLoad() {}

func TestOptionsViewportCutSelectionOriginalRadioDispatch(t *testing.T) {
	const startingSnapshot = 0xABCDEF
	type selection struct {
		InGame, Missing bool
		Cut             int32
		Button          uint
		Events          [][3]uintptr
		Snapshot        uint32
		Result          uintptr
	}
	cases := []selection{
		{Cut: -1, Button: 311, Events: [][3]uintptr{{0x4008, 1, 0}}, Snapshot: 0xffffffff, Result: 97},
		{Cut: 70, Button: 312, Events: [][3]uintptr{{0x4008, 1, 0}}, Snapshot: 70, Result: 97},
		{Cut: 80, Button: 313, Events: [][3]uintptr{{0x4008, 1, 0}}, Snapshot: 80, Result: 97},
		{Cut: 90, Button: 314, Missing: true, Snapshot: 90},
		{InGame: true, Cut: 69, Button: 311, Events: [][3]uintptr{{0x4008, 0, 0}}, Snapshot: startingSnapshot, Result: 97},
		{InGame: true, Cut: 79, Button: 312, Events: [][3]uintptr{{0x4008, 0, 0}}, Snapshot: startingSnapshot, Result: 97},
		{InGame: true, Cut: 89, Button: 313, Events: [][3]uintptr{{0x4008, 0, 0}}, Snapshot: startingSnapshot, Result: 97},
		{InGame: true, Cut: 90, Button: 314, Events: [][3]uintptr{{0x4008, 0, 0}}, Snapshot: startingSnapshot, Result: 97},
	}
	if path := os.Getenv("NOX_ORIGINAL_OPTIONS_VIEWPORT_RADIO"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err = json.Unmarshal(data, &cases); err != nil {
			t.Fatal(err)
		}
		t.Logf("comparing %d GAME.EXE viewport radio selections", len(cases))
	}

	snapshot := memmap.PtrUint32(0x587000, shellOptionsViewportCutOffset_5B1354)
	oldSnapshot, oldDepth, oldRoot := *snapshot, legacyWords.optionsRequestedDisplayDepth_5B1350, shellOptionsRoot_7141AC
	oldClient, oldCut, oldMode, oldOptions := GetClient, Nox_video_getCutSize_4766D0, Nox_video_getFullScreen, Nox_video_setMenuOptions
	t.Cleanup(func() {
		*snapshot, legacyWords.optionsRequestedDisplayDepth_5B1350, shellOptionsRoot_7141AC = oldSnapshot, oldDepth, oldRoot
		GetClient, Nox_video_getCutSize_4766D0, Nox_video_getFullScreen, Nox_video_setMenuOptions = oldClient, oldCut, oldMode, oldOptions
	})
	GetClient = func() Client { return optionsViewportTestClient{} }
	Nox_video_getFullScreen = func() int { return 0 }
	Nox_video_setMenuOptions = func(*gui.Window) {}

	for _, tt := range cases {
		t.Run(fmt.Sprintf("in_game=%t/missing=%t/cut=%d", tt.InGame, tt.Missing, tt.Cut), func(t *testing.T) {
			*snapshot = startingSnapshot
			Nox_video_getCutSize_4766D0 = func() int { return int(tt.Cut) }
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, nil)
			shellOptionsRoot_7141AC = root
			var sent [][3]uintptr
			for id := uint(311); id <= 314; id++ {
				if id == tt.Button && tt.Missing {
					continue
				}
				win := g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 20, nil)
				win.SetID(id)
				win.SetMessageProc(func(w *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					if event.EventCode() != gui.EventRadioButtonSelect {
						return nil
					}
					if w.ID() != tt.Button {
						t.Errorf("selected button %d, want %d", w.ID(), tt.Button)
					}
					first, second := event.EventArgsC()
					sent = append(sent, [3]uintptr{uintptr(event.EventCode()), first, second})
					return gui.RawEventResp(tt.Result)
				})
			}
			if tt.InGame {
				syncInGameVideoOptions(root)
			} else if got := refreshShellOptionsVideo_4AAA70(); got != tt.Result {
				t.Errorf("radio response = %d, want %d", got, tt.Result)
			}
			if !slices.Equal(sent, tt.Events) || *snapshot != tt.Snapshot {
				t.Errorf("events=%v snapshot=%#x, want %v %#x", sent, *snapshot, tt.Events, tt.Snapshot)
			}
		})
	}
}
