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
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func TestMainMenuEscapeMatchesOriginal4A18E0(t *testing.T) {
	type action struct {
		Action  string
		Request uint32
	}
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name                   string
			Event                  int
			Key, Transition        uint32
			Solo, Dialog, Briefing bool
			Phase                  gui.AnimState
			Menu                   gui.StateID
			Response               int
			Request                uint32
			Actions                []action
		}
	}
	data, err := os.ReadFile("testdata/main_menu_escape_original_4a18e0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original shared Escape cases")
	}
	logger := slog.Default()
	s := server.New(logger, nil, strman.New())
	t.Cleanup(s.Close)
	request := func() uint32 { return memmap.Uint32(0x5D4594, legacy.SoloQuestMenuRequestOffset_75041C) }
	var actions []action
	previous := gui.RegisterGoAnimationProc(func() int32 {
		actions = append(actions, action{"previous", request()})
		return 1
	})
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			actions = nil
			g := gui.New(nil)
			t.Cleanup(g.DestroyAll)
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
			root.SetInputProc(handleMenuEscape_4A18E0)
			oldPhase := gui.AnimGlobalState()
			oldClient, oldBrowser, oldDialog := noxClient, noxWorldNative, activeModalDialog_69F0A4
			oldRequest, oldSolo := request(), soloQuestSelected_4D6F30()
			oldSound, oldBriefing := legacy.ClientPlaySoundSpecial, legacy.BriefingActive_450560()
			oldHostSelection := legacy.LobbyHostSelectionActive_69B55C()
			t.Cleanup(func() {
				noxClient, noxWorldNative, activeModalDialog_69F0A4 = oldClient, oldBrowser, oldDialog
				setSoloQuestSelection_4D6F40(oldSolo)
				setSoloQuestMenuRequest_4D6F90(oldRequest)
				gui.SetAnimGlobalState(oldPhase)
				legacy.ClientPlaySoundSpecial = oldSound
				legacy.SetBriefingActive_69F4B0(oldBriefing)
				legacy.SetLobbyHostSelectionActive_69B55C(oldHostSelection)
			})

			noxClient = &Client{Client: &client.Client{GUI: g, Server: s, Log: logger}}
			noxClient.GameAddStateCode(tc.Menu)
			setSoloQuestSelection_4D6F40(tc.Solo)
			setSoloQuestMenuRequest_4D6F90(uint32(bool2int(tc.Solo)))
			legacy.SetBriefingActive_69F4B0(bool2int(tc.Briefing))
			activeModalDialog_69F0A4 = nil
			if tc.Dialog {
				activeModalDialog_69F0A4 = g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 40, 20, nil)
			}
			if tc.Menu == client.StateServerList {
				noxWorldNative = &noxWorldNativeState{root: root}
				legacy.SetLobbyHostSelectionActive_69B55C(1)
				legacy.ClientPlaySoundSpecial = func(id sound.ID, _ int) {
					if id == sound.SoundPermanentFizzle {
						actions = append(actions, action{"browser", request()})
					}
				}
			} else {
				anim := gui.NewAnim(root, image.Point{}, image.Pt(0, -460), image.Pt(0, 20), image.Pt(0, -40))
				anim.StateID = tc.Menu
				anim.SlideOutStartCallback = previous
				t.Cleanup(anim.Free)
			}
			gui.SetAnimGlobalState(tc.Phase)

			event := gui.AsWindowEvent(tc.Event, uintptr(tc.Key), uintptr(tc.Transition))
			got := gui.EventRespInt(root.DispatchInputEvent(event))
			if got != tc.Response || request() != tc.Request || !slices.Equal(actions, tc.Actions) {
				t.Errorf("response=%d request=%d actions=%+v, want %d, %d, %+v",
					got, request(), actions, tc.Response, tc.Request, tc.Actions)
			}
		})
	}
}
