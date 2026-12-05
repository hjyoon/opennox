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
}

func (l gameLanguage) canSelect() bool { return l.english != nil && l.korean != nil }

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
	if lang != oldLang {
		if err := c.r.Fonts.Load(lang); err != nil {
			c.Log.Error("cannot change game language", "language", language, "err", err)
			return
		}
		c.resetLegacyFontSlots_43F1C0()
		c.r.SetBold(lang != 6 && lang != 8)
		if c.Inp != nil {
			c.Inp.SetLanguage(lang)
		}
	}
	sm.ReplaceWith(text)
	c.language.active = language
	c.Things.RefreshLocalizedText()
	c.srv.RefreshLocalizedText()
	legacy.RefreshLocalizedEquipmentTitles()
	legacy.RefreshLocalizedFieldGuides(sm.GetStringInFile)
	keyBinding = keybind.New(sm)
	keybindTitles.Lock()
	keybindTitles.byTitle = nil
	keybindTitles.Unlock()
	c.GUI.RefreshLocalizedText()
	legacy.RefreshLocalizedServerOptionLists()
	legacy.RefreshLocalizedCenterMessages(sm)
	legacy.RefreshLocalizedBriefing()
	legacy.Nox_xxx_j_inventoryNameSignInit_467460()
	viper.Set(configGameLanguage, language)
	writeConfigLater()
	c.Log.Info("changed game language", "language", language)
}
