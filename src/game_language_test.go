//go:build !server

package opennox

import (
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opennox/libs/player"
	"github.com/opennox/libs/strman"
	"github.com/spf13/viper"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func writeLanguageFixture(t *testing.T, path, label string, entries ...strman.Entry) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	// Both portable string tables use legacy language code 8. Their identity
	// comes from the selected translation file.
	file := struct {
		Lang    int            `json:"lang"`
		Entries []strman.Entry `json:"entries"`
	}{8, append([]strman.Entry{{ID: "Menu:Options", Vals: []strman.Variant{{Str: label}}}}, entries...)}
	data, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestGameLanguageFallsBackWithMissingOrInvalidTranslation(t *testing.T) {
	dir := t.TempDir()
	writeLanguageFixture(t, filepath.Join(dir, "nox.csf.json"), "Existing translation")
	sm := strman.New()
	lang, err := loadGameLanguage(sm, dir, languageKorean, slog.Default())
	if err != nil || lang.canSelect() || sm.GetString("Menu:Options") != "Existing translation" {
		t.Fatalf("legacy data fallback = %+v, %q, %v", lang, sm.GetString("Menu:Options"), err)
	}
	writeLanguageFixture(t, filepath.Join(dir, "lang", "en", "nox.csf.json"), "Options")
	path := filepath.Join(dir, "lang", "ko", "nox.csf.json")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("invalid JSON"), 0600); err != nil {
		t.Fatal(err)
	}
	lang, err = loadGameLanguage(sm, dir, languageKorean, slog.Default())
	if err != nil || lang.active != languageEnglish || lang.canSelect() || sm.GetString("Menu:Options") != "Options" {
		t.Fatalf("English data fallback = %+v, %q, %v", lang, sm.GetString("Menu:Options"), err)
	}
}

func TestOptionsLanguageRoundTrip(t *testing.T) {
	dir := t.TempDir()
	writeLanguageFixture(t, filepath.Join(dir, "lang", "en", "nox.csf.json"), "Options",
		strman.Entry{ID: "GuiInv.c:ElaborateNameFormat", Vals: []strman.Variant{{Str: "%s the %s"}}},
		strman.Entry{ID: "experience:Conjurer1", Vals: []strman.Variant{{Str: "Initiate Conjurer"}}},
	)
	writeLanguageFixture(t, filepath.Join(dir, "lang", "ko", "nox.csf.json"), "옵션",
		strman.Entry{ID: "GuiInv.c:ElaborateNameFormat", Vals: []strman.Variant{{Str: "%s %s."}}},
		strman.Entry{ID: "experience:Conjurer1", Vals: []strman.Variant{{Str: "초보 소환술사"}}},
	)
	for _, phase := range []string{"language-save", "language-revert", "language-load"} {
		runOptionsConfigChild(t, dir, phase, 0)
	}
}

func testOptionsLanguageConfig(t *testing.T, c *Client, phase string) {
	t.Helper()
	if err := readConfig("opennox.yml"); err != nil {
		t.Fatal(err)
	}
	lang, err := loadGameLanguage(c.Strings(), ".", viper.GetString(configGameLanguage), c.Log)
	if err != nil || !lang.canSelect() {
		t.Fatalf("cannot load language choices: %+v, %v", lang, err)
	}
	c.language = lang
	wantCode, wantText := languageEnglish, "Options"
	if phase == "language-revert" {
		wantCode, wantText = languageKorean, "옵션"
	}
	if lang.active != wantCode || c.Strings().GetString("Menu:Options") != wantText {
		t.Fatalf("initial language = %+v, %q; want %s, %q", lang, c.Strings().GetString("Menu:Options"), wantCode, wantText)
	}
	previousPlayer := legacy.LocalClientPlayer_853BB0()
	pl := c.srv.Players.ResetInd(server.HostPlayerIndex)
	pl.Info().SetPlayerClass(player.Conjurer)
	pl.Level = 1
	alloc.StrCopy16(pl.NameFinal[:], "Jordan")
	legacy.SetLocalClientPlayer_853BB0(pl)
	t.Cleanup(func() { legacy.SetLocalClientPlayer_853BB0(previousPlayer) })
	checkInventoryTitle := func(language string) {
		t.Helper()
		want := "Jordan the Initiate Conjurer"
		if language == languageKorean {
			want = "Jordan 초보 소환술사."
		}
		got := alloc.GoString16(memmap.PtrUint16(0x5D4594, 1062588))
		if got != want {
			t.Fatalf("inventory title = %q, want %q", got, want)
		}
	}
	legacy.Nox_xxx_j_inventoryNameSignInit_467460()
	checkInventoryTitle(wantCode)
	root := newGUIParser(c.GUI, c.Strings(), strings.NewReader(`WINDOW
300 0 0 640 423 USER;
STATUS = ENABLED;
CHILD
WINDOW
400 10 10 100 20 PUSHBUTTON;
STATUS = ENABLED;
TEXT = Menu:Options;
TOOLTIP = Menu:Options;
END
WINDOW
401 10 40 100 20 PUSHBUTTON;
STATUS = ENABLED;
TEXT = Menu:Options;
END
END
END
`)).ParseRoot(nil)
	if root == nil {
		t.Fatal("could not parse the Options fixture")
	}
	label, dynamic := root.ChildByID(400), root.ChildByID(401)
	dynamic.DrawData().SetText("A player name")
	obj := new(client.ObjectType)
	c.Things.SetLocalizedName(obj, "Menu:Options")
	switch phase {
	case "language-save":
		nox_gui_menu_proc_ext(guiIDLanguageKorean)
		wantCode, wantText = languageKorean, "옵션"
	case "language-revert":
		nox_gui_menu_proc_ext(guiIDLanguageEnglish)
		wantCode, wantText = languageEnglish, "Options"
	case "language-load":
		return
	}
	if !configDirty || viper.GetString(configGameLanguage) != wantCode {
		t.Fatalf("new selection %q was not queued for saving", wantCode)
	}
	if c.language.active != wantCode || c.Strings().GetString("Menu:Options") != wantText {
		t.Fatalf("game strings did not change to %s during the current session", wantCode)
	}
	checkInventoryTitle(wantCode)
	if label.DrawData().Text() != wantText || label.DrawData().Tooltip() != wantText ||
		dynamic.DrawData().Text() != "A player name" || alloc.GoString16(obj.PrettyName) != wantText {
		t.Fatal("localized resource text was not refreshed correctly in place")
	}
	maybeWriteConfig()
}
