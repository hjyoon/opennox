package server

import "github.com/opennox/libs/strman"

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
