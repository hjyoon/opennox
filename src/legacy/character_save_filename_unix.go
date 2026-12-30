//go:build !windows

package legacy

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/korean"
)

func decodeCharacterSavePrefix(raw string, namePrefix []uint16) (string, error) {
	// Use the Korean Windows code page for Hangul on hosts without a Windows ACP.
	for _, unit := range namePrefix {
		if unicode.Is(unicode.Hangul, rune(unit)) {
			return decodeCharacterSaveKoreanPrefix(raw)
		}
	}
	var decoded strings.Builder
	for i := range len(raw) {
		value := charmap.Windows1252.DecodeByte(raw[i])
		if value == utf8.RuneError {
			// The Windows table maps the five unassigned bytes to C1 controls.
			value = rune(raw[i])
		}
		decoded.WriteRune(value)
	}
	return decoded.String(), nil
}

func decodeCharacterSaveKoreanPrefix(raw string) (string, error) {
	decoder := korean.EUCKR.NewDecoder()
	var decoded strings.Builder
	for len(raw) != 0 {
		switch lead := raw[0]; {
		case lead <= 0x80:
			decoded.WriteRune(rune(lead))
			raw = raw[1:]
		case lead == 0xff:
			decoded.WriteRune('\uf8f7')
			raw = raw[1:]
		case (lead == 0xc9 || lead == 0xfe) && len(raw) > 1 && raw[1] >= 0xa1 && raw[1] <= 0xfe:
			// Windows CP949 reserves two rows of private-use characters.
			base := '\ue000'
			if lead == 0xfe {
				base = '\ue05e'
			}
			decoded.WriteRune(base + rune(raw[1]-0xa1))
			raw = raw[2:]
		default:
			width := min(2, len(raw))
			text, err := decoder.String(raw[:width])
			if err != nil {
				return "", err
			}
			decoded.WriteString(text)
			raw = raw[width:]
		}
	}
	return decoded.String(), nil
}
