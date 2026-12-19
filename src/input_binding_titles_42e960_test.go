package opennox

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy"
)

func TestInputBindingLocalizedTitles42E960(t *testing.T) {
	loadText := func(data string) *strman.StringManager {
		t.Helper()
		path := filepath.Join(t.TempDir(), "strings.json")
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		sm := strman.New()
		if err := sm.ReadJSON(path); err != nil {
			t.Fatal(err)
		}
		return sm
	}
	english := loadText(`{"entries":[
		{"id":"keybind:NA","vals":[{"str":""}]},
		{"id":"keybind:Esc","vals":[{"str":"Escape"}]},
		{"id":"keybind:F1","vals":[{"str":"Shared"}]},
		{"id":"keybind:F2","vals":[{"str":"SHARED"}]},
		{"id":"bindevent:NullEvent","vals":[{"str":""}]},
		{"id":"bindevent:Action","vals":[{"str":"공유 Élan"}]},
		{"id":"bindevent:Jump","vals":[{"str":"공유 élan"}]},
		{"id":"bindevent:MapZoomOut","vals":[{"str":"Zoom"}]},
		{"id":"bindevent:MapZoomIn","vals":[{"str":"ZOOM"}]},
		{"id":"bindevent:InvertSpellTarget","vals":[{"str":"Spell Set 1"}]}
	]}`)
	korean := loadText(`{"entries":[
		{"id":"keybind:Esc","vals":[{"str":"취소 ESC"}]},
		{"id":"bindevent:Action","vals":[{"str":"액션"}]}
	]}`)
	oldBindings := keyBinding
	t.Cleanup(func() { keyBinding = oldBindings })
	keyBinding = keybind.New(english)
	checkKey := func(title string, want keybind.Key) {
		t.Helper()
		if got := legacy.Nox_xxx_keybind_nameByTitle_42E960(title); got != want {
			t.Errorf("key for %q = %v, want %v", title, got, want)
		}
	}
	checkEvent := func(title, want string) {
		t.Helper()
		if got := legacy.Nox_xxx_bindevent_bindNameByTitle_42EA40(title); got == nil || got.Name != want {
			t.Errorf("event for %q = %+v, want %q", title, got, want)
		}
	}
	checkKey("escape", keybind.KeyEsc)
	checkKey("sHaReD", keybind.KeyF1)
	checkKey("SHARED", keybind.KeyF1)
	checkKey("", keybind.KeyByName("JOYSTICK_BUTTON_1"))
	checkKey(" ", 0)
	checkEvent("", "")
	checkEvent("공유 ÉLAN", "Action")
	checkEvent("공유 éLAN", "Jump")
	checkEvent("zOoM", "MapZoomOut")
	checkEvent("spell set 1", "InvertSpellTarget")
	checkEvent("SPELL SET 2", "SpellSet2")
	english.ReplaceWith(korean)
	keyBinding = keybind.New(english)
	checkKey("Escape", 0)
	checkKey("취소 esc", keybind.KeyEsc)
	checkEvent("액션", "Action")
}

func TestInputBindingListDisplaysOriginalKeyTitles(t *testing.T) {
	type bindingNode struct {
		Key    keybind.Key
		Events []keybind.Event
	}
	type message struct {
		Column, Event int
		Text          string
	}
	type refresh struct {
		Shell bool
		Nodes []bindingNode
		Trace []message
	}
	type lookup struct {
		Nodes []bindingNode
		Index int
		Title string
	}
	action := []keybind.Event{keybind.EventAction}
	keys := []bindingNode{{keybind.KeyF1, action}, {keybind.KeyF2, action}}
	listTrace := []message{
		{0, 0x400f, ""}, {1, 0x400f, ""}, {2, 0x400f, ""}, {3, 0x400f, ""},
		{1, 0x400d, "Action"}, {0, 0x400d, " "}, {2, 0x400d, "Shared"}, {3, 0x400d, "Shared"},
	}
	reference := struct {
		Lists   []refresh
		Lookups []lookup
	}{
		Lists: []refresh{{Nodes: keys, Trace: listTrace}},
		Lookups: []lookup{
			{Nodes: keys, Index: -(1 << 31), Title: ""},
			{Nodes: keys, Index: 0, Title: "Shared"},
			{Nodes: keys, Index: 2, Title: "Shared"},
		},
	}
	if path := os.Getenv("NOX_ORIGINAL_INPUT_KEY_TITLES"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &reference); err != nil {
			t.Fatal(err)
		}
		t.Logf("comparing %d GAME.EXE input lists and %d key-title lookups", len(reference.Lists), len(reference.Lookups))
	}

	path := filepath.Join(t.TempDir(), "input.json")
	data := `{"entries":[
		{"id":"bindevent:Action","vals":[{"str":"Action"}]},
		{"id":"keybind:F1","vals":[{"str":"Shared"}]},
		{"id":"keybind:F2","vals":[{"str":"Shared"}]},
		{"id":"keybind:F3","vals":[{"str":"SHARED"}]},
		{"id":"keybind:F4","vals":[{"str":""}]},
		{"id":"keybind:F5","vals":[{"str":"Other"}]},
		{"id":"keybind:NA","vals":[{"str":"Gamepad"}]}
	]}`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	sm := strman.New()
	if err := sm.ReadJSON(path); err != nil {
		t.Fatal(err)
	}
	oldClient, previousStrings, previousBinding := noxClient, strMan, keyBinding
	t.Cleanup(func() { noxClient, strMan, keyBinding = oldClient, previousStrings, previousBinding })
	strMan, keyBinding = sm, keybind.New(sm)
	noxClient = &Client{ctrl: &CtrlEventHandler{}}
	bind := func(nodes []bindingNode) {
		noxClient.ctrl.bindings = nil
		for j := len(nodes) - 1; j >= 0; j-- {
			node := nodes[j]
			noxClient.ctrl.addBinding(&CtrlEventBinding{keys: []keybind.Key{node.Key}, events: node.Events})
		}
	}
	for i, tc := range reference.Lookups {
		bind(tc.Nodes)
		if got := noxClient.ctrl.BindingTitle_42E8E0(keybind.EventAction, tc.Index); got != tc.Title {
			t.Errorf("lookup %d at index %d = %q, want %q", i, tc.Index, got, tc.Title)
		}
	}
	for i, tc := range reference.Lists {
		t.Run(fmt.Sprintf("shell=%t/case=%d", tc.Shell, i), func(t *testing.T) {
			bind(tc.Nodes)
			g := gui.NewHigh(nil)
			t.Cleanup(g.DestroyAll)
			var trace []message
			var windows [4]*gui.Window
			for col := range windows {
				win := g.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 80, 40, nil)
				windows[col] = win
				win.SetMessageProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					switch event := event.(type) {
					case *WindowListAddText:
						trace = append(trace, message{col, event.EventCode(), event.Text})
					default:
						if event.EventCode() == gui.EventListClear {
							trace = append(trace, message{Column: col, Event: event.EventCode()})
						}
					}
					return nil
				})
			}
			refreshInputBindingLists(windows[0], windows[1], windows[2], windows[3])
			if len(trace) < 4 {
				t.Fatalf("expected four list clears, got %+v", trace)
			}
			got := slices.Clone(trace[:4])
			for j, entry := range trace[4:] {
				if entry.Column == 1 && entry.Text == "Action" {
					if 8+j > len(trace) {
						t.Fatalf("incomplete Action row in %+v", trace)
					}
					got = append(got, trace[4+j:8+j]...)
					break
				}
			}
			if !slices.Equal(got, tc.Trace) {
				t.Errorf("InputCfg messages = %+v, want %+v", got, tc.Trace)
			}
		})
	}
}
