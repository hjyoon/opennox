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

func TestServerSpellScrollOriginal453EB2(t *testing.T) {
	// GAME.EXE executed the held and activation branches and the checkbox
	// refresh. The original widget-message receiver was replaced by an observer.
	var fixture struct {
		GameExeSHA256 string
		Cases         []struct {
			Name, Control       string
			Event, Result       int
			NewClasses          *string
			NewPanel, NoClasses bool
			Messages, Refreshed []string
		}
	}
	raw, err := os.ReadFile("testdata/server_spell_scroll_original_453eb2.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	const original = "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a"
	if fixture.GameExeSHA256 != original || len(fixture.Cases) == 0 {
		t.Fatal("missing original server spell scroll cases")
	}

	savedWindows, savedClient, savedSound := *serverWindows, GetClient, ClientPlaySoundSpecial
	t.Cleanup(func() {
		*serverWindows, GetClient, ClientPlaySoundSpecial = savedWindows, savedClient, savedSound
	})
	for _, tc := range fixture.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			g := gui.NewHigh(nil)
			GetClient = func() Client { return clientMeterWindowTestClient{front: &client.Client{GUI: g}} }
			rows, freeRows := alloc.Make([]gui.ScrollListBoxItem{}, 14)
			rows[0].ContentBottom = 10
			listData, freeList := alloc.New(gui.ScrollListBoxData{})
			*listData = gui.ScrollListBoxData{
				Capacity:  uint16(len(rows)),
				Items:     &rows[0],
				ItemCount: uint16(len(rows)),
			}
			t.Cleanup(freeRows)
			t.Cleanup(freeList)
			t.Cleanup(g.DestroyAll)
			panels := make(map[string]*gui.Window)
			boxes := make(map[string][14]*gui.Window)
			for _, role := range []string{"a", "b"} {
				panel := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 100, 100, serverSpellFilterEvent)
				panels[role] = panel
				var children [14]*gui.Window
				for i := range children {
					child := g.NewWindowRaw(panel, gui.StatusEnabled, 0, i, 20, 15, nil)
					child.SetID(uint(1120 + i))
					child.DrawData().StateFlags = 0xa4
					children[i] = child
				}
				boxes[role] = children
			}
			makeControl := func(parent *gui.Window, id uint) *gui.Window {
				control := g.NewWindowRaw(parent, gui.StatusEnabled, 0, 0, 20, 15, nil)
				control.SetID(id)
				return control
			}
			controls := map[string]*gui.Window{
				"up": makeControl(panels["a"], 1113), "down": makeControl(panels["a"], 1114),
				"copy-up": makeControl(nil, 1113), "other": makeControl(nil, 1199),
			}
			control := controls[tc.Control]
			if control == nil {
				t.Fatalf("unknown fixture control %q", tc.Control)
			}
			var messages []string
			classes := make(map[string]*gui.Window)
			observeScroll := func(role string, update func()) gui.WindowFunc {
				return func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					if event.EventCode() != gui.EventControlHeld {
						return nil
					}
					first, reserved := event.EventArgsC()
					if alloc.PointerFromNativeWord(first) != control.C() || reserved != 0 {
						t.Errorf("%s received unexpected scroll message %#x, %#x, %#x", role, event.EventCode(), first, reserved)
						return nil
					}
					for panel, children := range boxes {
						for _, child := range children {
							if child.Flags.IsHidden() || child.DrawData().StateFlags != 0xa4 {
								t.Errorf("panel %s refreshed before %s finished scrolling", panel, role)
								break
							}
						}
					}
					messages = append(messages, role+":"+tc.Control)
					update()
					return nil
				}
			}
			updatePanel := func() {
				if tc.NewPanel {
					serverWindows.spellFilter = panels["b"]
				}
			}
			for _, role := range []string{"classes-a", "classes-b"} {
				classes[role] = g.NewWindowRaw(panels["a"], gui.StatusEnabled, 0, 0, 20, 15, observeScroll(role, updatePanel))
			}
			names := g.NewWindowRaw(panels["a"], gui.StatusEnabled, 0, 0, 20, 15, observeScroll("names", func() {
				if tc.NewClasses != nil {
					serverWindows.spellClasses = classes[*tc.NewClasses]
				}
			}))
			names.WidgetData = listData.CWidgetData()
			serverWindows.spellFilter, serverWindows.spellNames, serverWindows.spellClasses = panels["a"], names, classes["classes-a"]
			if tc.NoClasses {
				serverWindows.spellClasses = nil
			}
			ClientPlaySoundSpecial = func(id sound.ID, volume int) {
				messages = append(messages, fmt.Sprintf("sound:%d:%d", id, volume))
			}

			event := gui.AsWindowPointerEvent(tc.Event, control.C(), 0)
			result := int(panels["a"].DispatchWindowMessage(event).EventRespC())
			if result != tc.Result || !slices.Equal(messages, tc.Messages) {
				t.Errorf("scroll result and messages = %d, %q, want %d, %q", result, messages, tc.Result, tc.Messages)
			}
			for role, children := range boxes {
				hidden := slices.Contains(tc.Refreshed, role)
				state := uint32(0xa4)
				if hidden {
					state &^= 4
				}
				for _, child := range children {
					if got := child.DrawData().StateFlags; child.Flags.IsHidden() != hidden || got != state {
						t.Errorf("panel %s control %d hidden=%v state=%#x, want hidden=%v state=%#x",
							role, child.ID(), child.Flags.IsHidden(), got, hidden, state)
						break
					}
				}
			}
		})
	}
}
