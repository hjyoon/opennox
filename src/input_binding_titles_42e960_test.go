package opennox

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/strman"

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
