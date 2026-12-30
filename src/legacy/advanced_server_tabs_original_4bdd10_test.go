package legacy

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/server"
)

func TestAdvancedServerTabsOriginal4BDD10(t *testing.T) {
	// The original executable ran the Advanced window callbacks and delivered
	// the focus messages, with observers on the child window constructors.
	var fixture struct {
		GameExeSHA256 string
		InputMasks    [7]uint32
		Cases         []struct {
			Name, Action, Focus, Panel     string
			Control                        *uint
			StartTab, TabIndex             uint32
			GameHost, OldPanel, SpellPanel bool
			RulesEnabled                   bool
			Selected                       [2]bool
			Masks                          [7]uint32
			Result                         int
			Events                         []string
		}
	}
	raw, err := os.ReadFile("testdata/advanced_server_tabs_original_4bdd10.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original Advanced server tab cases")
	}

	savedClient, savedLoader, savedSound := GetClient, Nox_new_window_from_file, ClientPlaySoundSpecial
	savedRoot, savedTab, savedTabIndex := advancedServerWindow, advancedServerTab, advancedServerTabIndex
	savedWindows, savedRuleList := *serverWindows, ruleListWindows
	savedSpellProc, savedSpellDraw := serverSpellFilterProcC, serverSpellFilterDrawC
	savedFlags, savedRecord := noxflags.GetGame(), ActiveGameSettingsIndex_416580()
	spellMask, weaponMask, armorMask := serverSpellAllowanceMask_453F90(), serverWeaponAllowanceMask_453600(), serverArmorFilterMask_6D3964()
	savedSpell, savedWeapon, savedArmor := *spellMask, *weaponMask, *armorMask
	t.Cleanup(func() {
		GetClient, Nox_new_window_from_file, ClientPlaySoundSpecial = savedClient, savedLoader, savedSound
		advancedServerWindow, advancedServerTab, advancedServerTabIndex = savedRoot, savedTab, savedTabIndex
		*serverWindows, ruleListWindows = savedWindows, savedRuleList
		serverSpellFilterProcC, serverSpellFilterDrawC = savedSpellProc, savedSpellDraw
		noxflags.ResetGame()
		noxflags.SetGame(savedFlags)
		selectGameSettingsRecord_4165D0(savedRecord)
		*spellMask, *weaponMask, *armorMask = savedSpell, savedWeapon, savedArmor
	})
	serverSpellFilterProcC, serverSpellFilterDrawC = nil, nil
	useLocalizedVariantTestCatalog(t, strman.New())
	selectGameSettingsRecord_4165D0(server.GameSettingsOptionsRecordIndex)

	var settings server.GameSettingsRecord
	copy(settings.AllowedSpellMask.Words[:], fixture.InputMasks[:5])
	binary.LittleEndian.PutUint32(settings.AllowedWeaponMask[:], fixture.InputMasks[5])
	settings.AllowedArmorMask = fixture.InputMasks[6]

	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			noxflags.ResetGame()
			if tc.GameHost {
				noxflags.SetGame(noxflags.GameHost)
			}
			*spellMask, *weaponMask, *armorMask = server.SpellAllowanceMask{}, server.WeaponAllowanceMask{}, 0
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			GetClient = func() Client {
				return clientMeterWindowTestClient{front: &client.Client{GUI: g}, render: serverOptionModeTestRender{}}
			}
			var events []string
			windowNames := map[*gui.Window]string{nil: ""}
			focusObserver := func(name string, next gui.WindowFunc) gui.WindowFunc {
				return func(win *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					if event.EventCode() == gui.EventWindowFocus {
						gain, _ := event.EventArgsC()
						events = append(events, fmt.Sprintf("focus:%s:%d", name, gain))
					}
					return next(win, event)
				}
			}
			root := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, focusObserver("advanced", advancedServerOptionsEvent))
			windowNames[root] = "advanced"
			newControl := func(parent *gui.Window, id uint) *gui.Window {
				control := g.NewWindowRaw(parent, gui.StatusEnabled, 0, 0, 20, 15, nil)
				control.SetID(id)
				return control
			}
			rules, spells := newControl(root, 10167), newControl(root, 10164)
			advancedServerWindow, advancedServerTab, advancedServerTabIndex = root, nil, tc.StartTab
			var old *gui.Window
			if tc.OldPanel {
				old = g.NewWindowRaw(root, gui.StatusEnabled, 0, 0, 20, 15, focusObserver("old", advancedServerOptionsEvent))
				windowNames[old] = "old"
				advancedServerTab = old
			}
			g.Focus(root)
			events = nil
			Nox_new_window_from_file = func(file string, fn gui.WindowFunc) *gui.Window {
				if old != nil && (!g.OwnsWindow(old) || old.Flags.Has(gui.StatusDestroyed)) {
					events = append(events, "destroy:old")
				}
				events = append(events, "load:"+file)
				if file != "spelllst.wnd" || !tc.SpellPanel {
					return nil
				}
				panel := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, focusObserver("spells", fn))
				windowNames[panel] = "spells"
				newControl(panel, 1110)
				newControl(panel, 1112)
				return panel
			}
			ClientPlaySoundSpecial = func(id sound.ID, volume int) {
				events = append(events, fmt.Sprintf("sound:%d:%d", id, volume))
			}
			var result int
			switch tc.Action {
			case "initialize":
				result = initializeAdvancedServerOptions_4BDC70(&settings)
			case "activate":
				var control *gui.Window
				if tc.Control != nil {
					control = newControl(root, *tc.Control)
				}
				event := gui.AsWindowPointerEvent(gui.EventControlActivated, control.C(), 0)
				result = int(root.DispatchWindowMessage(event).EventRespC())
			case "focusEvent":
				result = int(advancedServerOptionsEvent(root, gui.WindowFocusGained).EventRespC())
			case "openTab":
				result = openAdvancedServerTab_4BDD10()
			default:
				t.Fatalf("unknown fixture action %q", tc.Action)
			}
			if focus, panel := windowNames[g.Focused()], windowNames[advancedServerTab]; focus != tc.Focus || panel != tc.Panel {
				t.Errorf("focus and current panel = %q, %q, want %q, %q", focus, panel, tc.Focus, tc.Panel)
			}
			if result != tc.Result || advancedServerTabIndex != tc.TabIndex {
				t.Errorf("result and tab index = %d, %d, want %d, %d", result, advancedServerTabIndex, tc.Result, tc.TabIndex)
			}
			if selected := [2]bool{rules.DrawData().StateFlags&4 != 0, spells.DrawData().StateFlags&4 != 0}; selected != tc.Selected || rules.Flags.IsEnabled() != tc.RulesEnabled {
				t.Errorf("selected tabs and Rules availability = %v, %v, want %v, %v", selected,
					rules.Flags.IsEnabled(), tc.Selected, tc.RulesEnabled)
			}
			var masks [7]uint32
			copy(masks[:], spellMask.Words[:])
			masks[5], masks[6] = binary.LittleEndian.Uint32(weaponMask[:]), *armorMask
			if masks != tc.Masks {
				t.Errorf("initial filter masks = %#x, want %#x", masks, tc.Masks)
			}
			if !slices.Equal(events, tc.Events) {
				t.Errorf("Advanced server events = %q, want %q", events, tc.Events)
			}
		})
	}
}
