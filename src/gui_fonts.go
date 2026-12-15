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

func hasOriginalEnglishFont() bool {
	info, err := ifs.Stat(datapath.Data(originalEnglishFontFile))
	return err == nil && info.Mode().IsRegular()
}

func (c *Client) loadGameFonts() error {
	lang := c.Strings().Lang()
	return c.loadPreferredGameFonts(lang, c.language.isEnglish(lang))
}

func (c *Client) loadPreferredGameFonts(lang int, english bool) error {
	if english && c.language.preferOriginalEnglishFont {
		if err := c.applyGameFonts(lang, true); err == nil {
			return nil
		} else {
			c.Log.Warn("cannot load original English fonts", "err", err)
		}
	}
	return c.applyGameFonts(lang, false)
}

func (c *Client) applyGameFonts(lang int, original bool) error {
	var err error
	if original {
		err = c.r.Fonts.LoadEnglishOriginal(datapath.Data(originalEnglishFontFile))
	} else {
		err = c.r.Fonts.Load(lang)
	}
	if err != nil {
		return err
	}
	changed := c.language.originalEnglishFontLoaded != original
	c.language.originalEnglishFontLoaded = original
	c.resetLegacyFontSlots_43F1C0()
	c.r.SetBold(original || (lang != 6 && lang != 8))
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
	if c.language.originalEnglishFontLoaded != original {
		if err := c.applyGameFonts(lang, original); err != nil {
			c.Log.Error("cannot change English font", "err", err)
			return
		}
		c.GUI.RefreshLocalizedText()
		legacy.RefreshRankWindowLayout()
		legacy.RefreshLocalizedJournal()
	} else if original == c.language.preferOriginalEnglishFont {
		return
	}
	c.language.preferOriginalEnglishFont = original
	choice := englishFontOpenNox
	if original {
		choice = englishFontOriginal
	}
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
