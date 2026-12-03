package opennox

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/opennox/libs/strman"
	"github.com/spf13/viper"
)

const (
	configGameLanguage = "game.language"
	languageEnglish    = "en"
	languageKorean     = "ko"
)

type gameLanguage struct {
	active    string
	selected  string
	canSelect bool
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
	english, korean := read(languageEnglish), read(languageKorean)
	active, text := languageEnglish, english
	if preference == languageKorean && korean != nil {
		active, text = languageKorean, korean
	}
	if text == nil {
		return gameLanguage{}, sm.ReadFile(filepath.Join(dataDir, "nox.str"))
	}
	*sm = *text
	log.Info("loaded game translation", "language", active)
	return gameLanguage{active: active, selected: active, canSelect: english != nil && korean != nil}, nil
}

func (l gameLanguage) text(english, korean string) string {
	if l.active == languageKorean && korean != "" {
		return korean
	}
	return english
}

func (l *gameLanguage) selectForRestart(language string) {
	if l.canSelect && l.selected != language {
		l.selected = language
		viper.Set(configGameLanguage, language)
		writeConfigLater()
	}
}
