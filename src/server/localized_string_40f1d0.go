package server

import (
	"strings"

	"github.com/opennox/libs/strman"
)

const originalNoCatalogText_58D65C = "***FATAL*** String Manager failed to initilaized properly"

// LocalizedVariant_40F1D0 uses the game logic random stream at GAME.EXE
// 0040F288 and returns the text and voice from the same catalog variant.
func (s *Server) LocalizedVariant_40F1D0(id strman.ID, source string) (strman.Variant, bool) {
	return s.Strings().SelectVariantInFile(id, source, func(count int) int {
		return int(s.RandomInt415FA0(0, int32(count-1)))
	})
}

// LocalizedString_40F1D0 selects a variant even when 0040F296 skips the voice
// output. Existing OpenNox catalog fallback text is returned for a missing key.
func (s *Server) LocalizedString_40F1D0(id strman.ID, source string) string {
	variant, _ := s.LocalizedVariant_40F1D0(id, source)
	return variant.Str
}

// OriginalLocalizedText_40F1D0 keeps the original missing-label and unloaded
// catalog results for callers that display the returned text directly.
func (s *Server) OriginalLocalizedText_40F1D0(key, source string) string {
	return s.OriginalLocalizedVariant_40F1D0(key, source).Str
}

// OriginalLocalizedVariant_40F1D0 also returns the selected voice filename.
func (s *Server) OriginalLocalizedVariant_40F1D0(key, source string) strman.Variant {
	if !s.Strings().Loaded() {
		return strman.Variant{Str: originalNoCatalogText_58D65C}
	}
	if variant, ok := s.LocalizedVariant_40F1D0(strman.ID(key), source); ok {
		return variant
	}
	key, _, _ = strings.Cut(key, "\x00")
	return strman.Variant{Str: key}
}
