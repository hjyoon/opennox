package opennox

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/strman"
	"github.com/spf13/viper"

	"github.com/opennox/opennox/v1/legacy"
)

const (
	configGameLanguage = "game.language"
	languageEnglish    = "en"
	languageKorean     = "ko"
)

type gameLanguage struct {
	active          string
	english, korean *strman.StringManager

	preferOriginalEnglishFont bool
	originalEnglishFontLoaded bool
}

func (l gameLanguage) canSelect() bool { return l.english != nil && l.korean != nil }

func (l gameLanguage) isEnglish(legacyLanguage int) bool {
	return l.active == languageEnglish || (l.active == "" && legacyLanguage == 0)
}

func loadGameLanguage(sm *strman.StringManager, dataDir, preference string, log *slog.Logger) (gameLanguage, error) {
	preference = strings.ToLower(strings.TrimSpace(preference))
	read := func(language string) *strman.StringManager {
		path := filepath.Join(dataDir, "lang", language, "nox.csf")
		text := strman.New()
		if err := text.ReadFile(path); err != nil {
			if !os.IsNotExist(err) || language == preference {
				log.Warn("cannot load translation", "language", language, "err", err)
			}
			return nil
		}
		return text
	}
	lang := gameLanguage{english: read(languageEnglish), korean: read(languageKorean)}
	active, text := languageEnglish, lang.english
	if preference == languageKorean && lang.korean != nil {
		active, text = languageKorean, lang.korean
	}
	if text == nil {
		return gameLanguage{}, sm.ReadFile(filepath.Join(dataDir, "nox.str"))
	}
	sm.ReplaceWith(text)
	lang.active = active
	log.Info("loaded game translation", "language", active)
	return lang, nil
}

func (l gameLanguage) text(english, korean string) string {
	if l.active == languageKorean && korean != "" {
		return korean
	}
	return english
}

func (c *Client) setGameLanguage(language string) {
	if !c.language.canSelect() || c.language.active == language {
		return
	}
	var text *strman.StringManager
	switch language {
	case languageEnglish:
		text = c.language.english
	case languageKorean:
		text = c.language.korean
	default:
		return
	}
	sm := c.Strings()
	lang, oldLang := text.Lang(), sm.Lang()
	english := language == languageEnglish
	originalFont := english && c.language.preferOriginalEnglishFont
	if lang != oldLang || originalFont != c.language.originalEnglishFontLoaded {
		if err := c.loadPreferredGameFonts(lang, english); err != nil {
			c.Log.Error("cannot change game language", "language", language, "err", err)
			return
		}
	}
	if lang != oldLang && c.Inp != nil {
		c.Inp.SetLanguage(lang)
	}
	sm.ReplaceWith(text)
	c.language.active = language
	c.syncOptionsEnglishFontVisibility()
	c.Things.RefreshLocalizedText()
	c.srv.RefreshLocalizedText()
	legacy.RefreshLocalizedEquipmentTitles()
	legacy.RefreshLocalizedFieldGuides(sm.GetStringInFile)
	keyBinding = keybind.New(sm)
	keybindTitles.Lock()
	keybindTitles.byTitle = nil
	keybindTitles.Unlock()
	c.GUI.RefreshLocalizedText()
	legacy.RefreshRankWindowLayout()
	legacy.RefreshLocalizedJournal()
	legacy.RefreshLocalizedServerOptionLists()
	legacy.RefreshLocalizedCenterMessages(sm)
	legacy.RefreshLocalizedBriefing()
	legacy.UpdateInventoryPlayerTitle_4671E0()
	viper.Set(configGameLanguage, language)
	writeConfigLater()
	c.Log.Info("changed game language", "language", language)
}
