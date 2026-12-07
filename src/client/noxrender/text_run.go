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
