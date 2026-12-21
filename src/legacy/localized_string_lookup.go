package legacy

import (
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const originalNoCatalogText_58D65C = "***FATAL*** String Manager failed to initilaized properly"

func loadLocalizedString(key, source string) *uint16 {
	text := GetServer().S().LocalizedString_40F1D0(strman.ID(key), source)
	return alloc.InternCString16(text)
}

func loadLocalizedVariant(id strman.ID, source string) (strman.Variant, bool) {
	return GetServer().S().LocalizedVariant_40F1D0(id, source)
}

func loadOriginalLocalizedString_40F1D0(key, source string) *uint16 {
	return alloc.InternCString16(originalLocalizedText_40F1D0(key, source))
}

func originalLocalizedText_40F1D0(key, source string) string {
	world := GetServer().S()
	if !world.Strings().Loaded() {
		return originalNoCatalogText_58D65C
	}
	if variant, ok := world.LocalizedVariant_40F1D0(strman.ID(key), source); ok {
		return variant.Str
	}
	// GAME.EXE 0040F2C2 returns the original key if the catalog has no label.
	return key
}
