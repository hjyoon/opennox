package opennox

import (
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/ifs"
	"github.com/spf13/viper"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

const (
	configEnglishFont       = "game.english_font"
	englishFontOpenNox      = "opennox"
	englishFontOriginal     = "original"
	originalEnglishFontFile = "default-nox.fnt"
)

type gameFontSelection uint8

const (
	gameFontLanguageDefault gameFontSelection = iota
	gameFontGulim
	gameFontOriginal
)

func hasOriginalEnglishFont() bool {
	info, err := ifs.Stat(datapath.Data(originalEnglishFontFile))
	return err == nil && info.Mode().IsRegular()
}

func (c *Client) loadGameFonts() error {
	lang := c.Strings().Lang()
	return c.loadPreferredGameFonts(lang, c.preferredGameFont(c.language.isEnglish(lang)))
}

func (c *Client) preferredGameFont(english bool) gameFontSelection {
	if !english || !hasOriginalEnglishFont() {
		return gameFontLanguageDefault
	}
	if c.language.preferOriginalEnglishFont {
		return gameFontOriginal
	}
	return gameFontGulim
}

func (c *Client) loadPreferredGameFonts(lang int, selection gameFontSelection) error {
	if selection == gameFontOriginal {
		if err := c.applyGameFonts(lang, gameFontOriginal); err == nil {
			return nil
		} else {
			c.Log.Warn("cannot load original English fonts", "err", err)
		}
		selection = gameFontGulim
	}
	if selection == gameFontGulim {
		if err := c.applyGameFonts(lang, gameFontGulim); err == nil {
			return nil
		} else {
			c.Log.Warn("cannot load Gulim fonts", "err", err)
		}
	}
	return c.applyGameFonts(lang, gameFontLanguageDefault)
}

func (c *Client) applyGameFonts(lang int, selection gameFontSelection) error {
	var err error
	switch selection {
	case gameFontOriginal:
		err = c.r.Fonts.LoadEnglishOriginal(datapath.Data(originalEnglishFontFile))
	case gameFontGulim:
		err = c.r.Fonts.LoadEnglishGulim(lang)
	default:
		err = c.r.Fonts.Load(lang)
	}
	if err != nil {
		return err
	}
	changed := c.language.loadedFont != selection
	c.language.loadedFont = selection
	c.resetLegacyFontSlots_43F1C0()
	c.r.SetBold(selection == gameFontOriginal || (lang != 6 && lang != 8))
	if changed {
		c.GUI.RefreshFontLayout()
	}
	return nil
}

func (c *Client) setOriginalEnglishFont(original bool) {
	lang := c.Strings().Lang()
	if !c.language.isEnglish(lang) {
		return
	}
	selection, choice := gameFontGulim, englishFontOpenNox
	if original {
		selection, choice = gameFontOriginal, englishFontOriginal
	}
	if c.language.loadedFont != selection {
		if err := c.applyGameFonts(lang, selection); err != nil {
			c.Log.Error("cannot change English font", "err", err)
			return
		}
		c.GUI.RefreshLocalizedText()
	} else if original == c.language.preferOriginalEnglishFont {
		return
	}
	c.language.preferOriginalEnglishFont = original
	viper.Set(configEnglishFont, choice)
	writeConfigLater()
	c.Log.Info("changed English font", "font", choice)
}

func (c *Client) resetLegacyFontSlots_43F1C0() {
	legacy.SetLegacyFontCount_69BAD0(0)
	// GAME.EXE 0043F218 clears the five PE32 font pointer slots in a 4-byte stride.
	const firstFontSlot_69BAE4 = 0x69BAE4 - 0x5D4594
	for slot := range 5 {
		*memmap.PtrUint32(0x5D4594, firstFontSlot_69BAE4+uintptr(4*slot)) = 0
	}
}
