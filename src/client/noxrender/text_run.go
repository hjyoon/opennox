package noxrender

import (
	"slices"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/image/font"
)

type textRun struct {
	text      string
	codeUnits []uint16
}

func newUTF16TextRun(codeUnits []uint16) textRun {
	if end := slices.Index(codeUnits, 0); end >= 0 {
		codeUnits = codeUnits[:end]
	}
	return textRun{codeUnits: codeUnits}
}

// GAME.EXE 004407F5 reads one WCHAR at a time. Keep code unit boundaries
// available for the bitmap layout when a character uses a surrogate pair.
func (s textRun) forFont(face font.Face) textRun {
	if bitmapTextFont(face) == nil {
		if s.codeUnits != nil {
			return textRun{text: s.String()}
		}
		return s
	}
	if s.codeUnits != nil {
		return s
	}
	for _, char := range s.text {
		if char > 0xffff {
			return textRun{codeUnits: utf16.Encode([]rune(s.text))}
		}
	}
	return s
}

func (s textRun) length() int {
	if s.codeUnits != nil {
		return len(s.codeUnits)
	}
	return len(s.text)
}

func (s textRun) charAt(offset int) (rune, int) {
	if s.codeUnits != nil {
		return rune(s.codeUnits[offset]), 1
	}
	return utf8.DecodeRuneInString(s.text[offset:])
}

func (s textRun) previousCharSize(offset int) int {
	if s.codeUnits != nil {
		return 1
	}
	_, size := utf8.DecodeLastRuneInString(s.text[:offset])
	return size
}

func (s textRun) slice(start, end int) textRun {
	if s.codeUnits != nil {
		return textRun{codeUnits: s.codeUnits[start:end]}
	}
	return textRun{text: s.text[start:end]}
}

func (s textRun) String() string {
	if s.codeUnits != nil {
		return string(utf16.Decode(s.codeUnits))
	}
	return s.text
}

// FittingTextPrefixUTF16_43F9E0 counts the WCHARs that fit before the pen
// exceeds maxWidth. GAME.EXE PE32 file offset 0x03F9E0.
func (r *NoxRender) FittingTextPrefixUTF16_43F9E0(face font.Face, text []uint16, maxWidth int) int {
	face = r.fontOrDefault(face)
	if face == nil {
		return 0
	}
	width := 0
	for i, unit := range text {
		switch unit {
		case 0:
			return i
		case '\t':
			width = nextTextTabOffset(width, r.text.tabWidth)
		case '\r', '\n':
		default:
			if advance, found := r.wrappedGlyphAdvance(face, rune(unit)); found {
				width += advance
			}
		}
		if width > maxWidth {
			return i
		}
	}
	return len(text)
}

// TrimLeadingUTF16 removes leading characters until the remaining text fits.
// Bitmap fonts advance by a WCHAR as in GAME.EXE 004883EA.
func (r *NoxRender) TrimLeadingUTF16(face font.Face, text []uint16, maxWidth int) ([]uint16, int) {
	face = r.fontOrDefault(face)
	text = newUTF16TextRun(text).codeUnits
	width := r.GetStringSizeWrappedUTF16(face, text, 0, TextPlain).X
	bitmap := bitmapTextFont(face) != nil
	for len(text) > 0 && width > maxWidth {
		size := 1
		if !bitmap && len(text) >= 2 && utf16.DecodeRune(rune(text[0]), rune(text[1])) != utf8.RuneError {
			size = 2
		}
		text = text[size:]
		width = r.GetStringSizeWrappedUTF16(face, text, 0, TextPlain).X
	}
	return text, width
}
