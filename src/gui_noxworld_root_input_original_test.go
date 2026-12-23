package opennox

import (
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
)

func TestNoxWorldRootInputMatchesOriginal439D00(t *testing.T) {
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name          string
			Input         bool
			Event         int
			First, Detail uint32
			Response      int
			Transitions   []string
		}
	}
	raw, err := os.ReadFile("testdata/nox_world_root_input_original_439d00.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Nox World root input cases")
	}
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			st := newNoxWorldScrollbarTestState(t, 4, 60)
			st.root.SetID(10000)
			oldState := gui.AnimGlobalState()
			t.Cleanup(func() { gui.SetAnimGlobalState(oldState) })
			st.anim = gui.NewAnim(st.root, image.Point{}, image.Pt(0, -100), image.Pt(0, 20), image.Pt(0, -40))
			t.Cleanup(st.anim.Free)
			st.anim.SetState(gui.AnimInDone)
			gui.SetAnimGlobalState(gui.AnimInDone)
			oldClient := noxClient
			noxClient = &Client{Client: &client.Client{GUI: st.root.GUI()}}
			t.Cleanup(func() { noxClient = oldClient })
			var transitions []string
			st.root.SetInputProc(func(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
				if event.EventCode() == int(input.NOX_MOUSE_LEFT_DOWN) {
					transitions = append(transitions, "input 5")
				}
				return noxWorldBrowserInput_439D00(win, event)
			})
			event := gui.AsWindowEvent(tc.Event, uintptr(tc.First), uintptr(tc.Detail))
			var response gui.WindowEventResp
			if tc.Input {
				response = st.root.DispatchInputEvent(event)
			} else {
				response = st.root.DispatchWindowMessage(event)
			}
			if st.anim.State() == gui.AnimOut {
				transitions = append(transitions, "back")
			}
			if got := gui.EventRespInt(response); got != tc.Response || !slices.Equal(transitions, tc.Transitions) {
				t.Errorf("response %d and transitions %v, want %d and %v", got, transitions, tc.Response, tc.Transitions)
			}
			if tc.Event == gui.EventWindowFocus && tc.First == 1 {
				st.root.Focus()
				if st.root.GUI().Focused() != st.root {
					t.Error("browser root lost keyboard focus")
				}
			}
			if slices.Equal(tc.Transitions, []string{"back"}) {
				previous := activeModalDialog_69F0A4
				activeModalDialog_69F0A4 = st.root.GUI().NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 40, 20, nil)
				t.Cleanup(func() { activeModalDialog_69F0A4 = previous })
				st.anim.SetState(gui.AnimInDone)
				st.root.DispatchInputEvent(event)
				if st.anim.State() != gui.AnimInDone {
					t.Error("Escape left the browser while a dialog was open")
				}
			}
		})
	}
}
