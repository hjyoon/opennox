//go:build !server

package opennox

import (
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/spf13/viper"
)

func writeLanguageFixture(t *testing.T, path, label string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	// Both portable string tables use legacy language code 8. Their identity
	// comes from the selected translation file.
	file := struct {
		Lang    int            `json:"lang"`
		Entries []strman.Entry `json:"entries"`
	}{8, []strman.Entry{{ID: "Menu:Options", Vals: []strman.Variant{{Str: label}}}}}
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
	if err != nil || lang.canSelect || sm.GetString("Menu:Options") != "Existing translation" {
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
	if err != nil || lang.active != languageEnglish || lang.canSelect || sm.GetString("Menu:Options") != "Options" {
		t.Fatalf("English data fallback = %+v, %q, %v", lang, sm.GetString("Menu:Options"), err)
	}
}

func TestOptionsLanguageRoundTrip(t *testing.T) {
	dir := t.TempDir()
	writeLanguageFixture(t, filepath.Join(dir, "lang", "en", "nox.csf.json"), "Options")
	writeLanguageFixture(t, filepath.Join(dir, "lang", "ko", "nox.csf.json"), "옵션")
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
	if err != nil || !lang.canSelect {
		t.Fatalf("cannot load language choices: %+v, %v", lang, err)
	}
	c.language = lang
	wantCode, wantText := languageEnglish, "Options"
	if phase == "language-revert" {
		wantCode, wantText = languageKorean, "옵션"
	}
	if lang.active != wantCode || lang.selected != wantCode || c.Strings().GetString("Menu:Options") != wantText {
		t.Fatalf("initial language = %+v, %q; want %s, %q", lang, c.Strings().GetString("Menu:Options"), wantCode, wantText)
	}
	switch phase {
	case "language-save":
		nox_gui_menu_proc_ext(guiIDLanguageKorean)
	case "language-revert":
		nox_gui_menu_proc_ext(guiIDLanguageEnglish)
	case "language-load":
		return
	}
	if c.language.selected == wantCode || !configDirty || viper.GetString(configGameLanguage) != c.language.selected {
		t.Fatalf("new selection %q was not queued for saving", c.language.selected)
	}
	if c.language.active != wantCode || c.Strings().GetString("Menu:Options") != wantText {
		t.Fatal("the current session should use the language loaded at startup")
	}
	maybeWriteConfig()
}
