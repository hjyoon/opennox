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
)

func TestMainMenuOptionsBackMatchesOriginal4A1AA0(t *testing.T) {
	type observation struct {
		Kind          string
		Value, Detail int
		Menu          gui.StateID
		Request       uint32
	}
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name                    string
			Event, Response         int
			Control                 *uint
			Menu, Parent, FinalMenu gui.StateID
			Phase, FinalPhase       gui.AnimState
			Solo, HasAnim           bool
			Request                 uint32
			NextCallback            string
			Events                  []observation
		}
	}
	data, err := os.ReadFile("testdata/main_menu_options_back_original_4a1aa0.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) != 19 {
		t.Fatal("missing original Options and Back cases")
	}
	request := memmap.PtrUint32(0x5D4594, legacy.SoloQuestMenuRequestOffset_75041C)
	flags := memmap.PtrUint32(0x5D4594, modalDialogFlagsOffset_69F0B4)
	var events []observation
	record := func(kind string, value, detail int) {
		events = append(events, observation{kind, value, detail, noxClient.GameGetStateCode(), *request})
	}
	var anim *gui.Anim
	startSlide := gui.RegisterGoAnimationProc(func() int32 {
		record("slide", 0, 0)
		anim.SetState(gui.AnimOut)
		gui.SetAnimGlobalState(gui.AnimOut)
		return 1
	})
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			oldClient, oldStrings, oldLogin := noxClient, strMan, winWestwoodOnline
			oldRoot, oldDialog, oldOwner := optionsBackWindow_713830, activeModalDialog_69F0A4, modalDialogOwner_69F0A8
			oldFocus, oldConfirm, oldCancel := modalDialogDismissFocus_69F0AC, modalDialogConfirm_69F0A0, modalDialogCancel_69F09C
			oldSolo, oldRequest, oldFlags := soloQuestSelected_4D6F30(), *request, *flags
			oldSound, oldPhase := legacy.ClientPlaySoundSpecial, gui.AnimGlobalState()
			t.Cleanup(func() {
				noxClient, strMan, winWestwoodOnline = oldClient, oldStrings, oldLogin
				optionsBackWindow_713830, activeModalDialog_69F0A4, modalDialogOwner_69F0A8 = oldRoot, oldDialog, oldOwner
				modalDialogDismissFocus_69F0AC, modalDialogConfirm_69F0A0, modalDialogCancel_69F09C = oldFocus, oldConfirm, oldCancel
				setSoloQuestSelection_4D6F40(oldSolo)
				*request, *flags = oldRequest, oldFlags
				legacy.ClientPlaySoundSpecial = oldSound
				gui.SetAnimGlobalState(oldPhase)
			})

			events, anim = nil, nil
			g := gui.New(nil)
			t.Cleanup(g.DestroyAll)
			noxClient = &Client{Client: &client.Client{GUI: g, Log: slog.Default()}}
			noxClient.GameAddStateCode(tc.Parent)
			noxClient.GameAddStateCode(tc.Menu)
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, handleOptionsBackEvent_4A1AA0)
			optionsBackWindow_713830 = root
			var control *gui.Window
			if tc.Control != nil {
				control = g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 40, 20, nil)
				control.SetID(*tc.Control)
			}
			if tc.HasAnim {
				screen := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 640, 480, nil)
				anim = gui.NewAnim(screen, image.Point{}, image.Pt(0, -480), image.Pt(0, 20), image.Pt(0, -40))
				anim.StateID = tc.Menu
				anim.SetState(tc.Phase)
				anim.SlideOutStartCallback = startSlide
				t.Cleanup(anim.Free)
				if tc.Menu == westwoodOnlineState {
					winWestwoodOnline = &westwoodOnlineScreen{root: screen, anim: anim}
				}
			}
			setSoloQuestSelection_4D6F40(tc.Solo)
			*request = uint32(bool2int(tc.Solo))
			gui.SetAnimGlobalState(tc.Phase)
			legacy.ClientPlaySoundSpecial = func(id sound.ID, volume int) { record("sound", int(id), volume) }
			activeModalDialog_69F0A4 = nil
			if tc.Name == "quit from main" {
				strMan = strman.New()
				activeModalDialog_69F0A4 = g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 40, 20, nil)
				*flags = uint32(gui.DialogYesButton | gui.DialogNoButton | gui.DialogCloseOnResponse)
				modalDialogCancel_69F09C = func() { record("quit", int(*flags), 0) }
			}

			event := gui.AsWindowPointerEvent(tc.Event, control.C(), 0)
			response := gui.EventRespInt(root.DispatchWindowMessage(event))
			if response != tc.Response || *request != tc.Request || noxClient.GameGetStateCode() != tc.FinalMenu || gui.AnimGlobalState() != tc.FinalPhase {
				t.Errorf("response=%d request=%d menu=%v phase=%d, want %d, %d, %v, %d",
					response, *request, noxClient.GameGetStateCode(), gui.AnimGlobalState(), tc.Response, tc.Request, tc.FinalMenu, tc.FinalPhase)
			}
			if !slices.Equal(events, tc.Events) {
				t.Errorf("events=%+v, want %+v", events, tc.Events)
			}
			if anim != nil && tc.Menu != westwoodOnlineState {
				next := ""
				switch anim.AfterSlideOutCallback {
				case legacy.ShowCurrentMenuStateCallback_43C0A0():
					next = "previous"
				case legacy.Get_nox_game_showOptions_4AA6B0():
					next = "options"
				case nil:
				default:
					t.Fatalf("unexpected continuation %p", anim.AfterSlideOutCallback)
				}
				if next != tc.NextCallback {
					t.Errorf("continuation=%q, want %q", next, tc.NextCallback)
				}
			}
			if tc.Name == "quit from main" && (modalDialogOwner_69F0A8 != root || modalDialogConfirm_69F0A0 == nil || modalDialogCancel_69F09C != nil || *flags != 56) {
				t.Error("Quit did not install the Yes/No dialog callbacks")
			}
		})
	}
}
