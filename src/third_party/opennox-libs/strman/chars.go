package strman

import "encoding/binary"

func normalizeCSFSpaces_40FB60(text []uint16) []uint16 {
	written := 0
	atLineStart := true
	var previous uint16
	for _, word := range text {
		if word == 0 {
			break
		}
		switch word {
		case ' ':
			if atLineStart || previous == ' ' {
				continue
			}
		case '\n', '\t':
			if previous == ' ' {
				written--
			}
			atLineStart = true
		default:
			atLineStart = false
		}
		text[written] = word
		written++
		previous = word
	}
	if previous == ' ' {
		written--
	}
	return text[:written]
}

func bytes2utf16(b []byte) []uint16 {
	if len(b)%2 != 0 {
		panic("invalid size")
	}
	buf := make([]uint16, 0, len(b)/2)
	for i := 0; i < len(b); i += 2 {
		buf = append(buf, binary.LittleEndian.Uint16(b[i:]))
	}
	return buf
}

func decodeScrambledCSFText_40FA0A(text []uint16) {
	for i, word := range text {
		if word == 0 {
			break
		}
		text[i] = ^word
	}
}

func reverse4s(b []byte) string {
	return string([]byte{b[3], b[2], b[1], b[0]})
}
