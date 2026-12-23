package opennox

import (
	"encoding/json"
	"image"
	"log/slog"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/discover"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestNoxWorldControlSoundsMatchOriginal439E70(t *testing.T) {
	type step struct {
		Action string
		Sound  sound.ID
		Volume int
	}
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name     string
			Event    int
			Control  uint
			Response int
			Steps    []step
		}
	}
	raw, err := os.ReadFile("testdata/nox_world_control_sounds_original_439e70.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Nox World control sound cases")
	}
	log := slog.Default()
	s := server.New(log, nil, strman.New())
	t.Cleanup(s.Close)
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			st := newNoxWorldScrollbarTestState(t, 4, 60)
			g := st.root.GUI()
			st.root.SetInputProc(noxWorldBrowserInput_439D00)
			st.info = g.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusHidden, 0, 0, 40, 20, nil)
			st.anim = gui.NewAnim(st.root, image.Point{}, image.Pt(0, -100), image.Pt(0, 20), image.Pt(0, -40))
			t.Cleanup(st.anim.Free)
			st.anim.SetState(gui.AnimInDone)
			oldState := gui.AnimGlobalState()
			gui.SetAnimGlobalState(gui.AnimInDone)
			oldClient, oldModal := noxClient, activeModalDialog_69F0A4
			oldSound, oldHost := legacy.ClientPlaySoundSpecial, legacy.LobbyHostSelectionActive_69B55C()
			noxClient = &Client{Client: &client.Client{Log: log, Server: s, GUI: g}}
			t.Cleanup(func() {
				gui.SetAnimGlobalState(oldState)
				noxClient, activeModalDialog_69F0A4 = oldClient, oldModal
				legacy.ClientPlaySoundSpecial = oldSound
				legacy.SetLobbyHostSelectionActive_69B55C(oldHost)
			})

			var got []step
			st.rows = []noxWorldServerRow{{}}
			st.selected = 0
			st.onJoin = func(discover.Server) error {
				got = append(got, step{Action: "join"})
				return nil
			}
			st.onHost = func(quest bool) error {
				action := "host game"
				if quest {
					action = "host quest"
				}
				got = append(got, step{Action: action})
				return nil
			}
			var action string
			var actionStarted func() bool
			switch tc.Control {
			case 1, 10010:
				action, actionStarted = "slide out", func() bool { return st.anim.State() == gui.AnimOut }
			case 10004:
				st.list.Hide()
				action, actionStarted = "list", func() bool { return !st.list.Flags.IsHidden() }
			case 10005:
				st.filter = g.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusHidden, 0, 0, 40, 20, nil)
				action, actionStarted = "filters", func() bool { return !st.filter.Flags.IsHidden() }
			case 10006:
				action, actionStarted = "refresh", func() bool { return st.refreshDeferred }
			case 10047:
				sortMode := legacy.WOLServerSortMode_5AFB30()
				saved := *sortMode
				*sortMode = 0
				t.Cleanup(func() { *sortMode = saved })
				action, actionStarted = "sort", func() bool { return *sortMode == 1 }
			}
			if tc.Control == 10004 || tc.Control == 10006 {
				// Keep discovery deferred while observing the controller's dispatch.
				activeModalDialog_69F0A4 = g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 40, 20, nil)
			}
			observeAction := func() {
				if actionStarted != nil && actionStarted() {
					got = append(got, step{Action: action})
					actionStarted = nil
				}
			}
			legacy.ClientPlaySoundSpecial = func(id sound.ID, volume int) {
				observeAction()
				got = append(got, step{Sound: id, Volume: volume})
			}

			var response gui.WindowEventResp
			if tc.Event == gui.EventKeyPress {
				response = st.root.DispatchInputEvent(gui.AsWindowEvent(tc.Event, uintptr(tc.Control), gui.KeyPressWord))
			} else {
				button := g.NewWindowRaw(st.root, gui.StatusEnabled, 0, 0, 20, 10, nil)
				button.SetID(tc.Control)
				response = st.root.DispatchWindowMessage(gui.AsWindowPointerEvent(tc.Event, button.C(), 0))
			}
			observeAction()
			if gotResponse := gui.EventRespInt(response); gotResponse != tc.Response || !slices.Equal(got, tc.Steps) {
				t.Errorf("response %d and steps %+v, want %d and %+v", gotResponse, got, tc.Response, tc.Steps)
			}
		})
	}
}
