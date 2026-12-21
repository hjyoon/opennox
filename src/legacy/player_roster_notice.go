package legacy

import (
	"math"
	"strings"
	"unicode/utf16"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// FormatPlayerRosterNotice_40202F applies the wide-string substitutions used
// by GAME.EXE player, team, and name-change announcements. The precision and
// padding count UTF-16 code units. Nonempty destinations have a terminator.
func FormatPlayerRosterNotice_40202F(dst []uint16, format string, names ...[]uint16) {
	if len(dst) == 0 {
		return
	}
	text := dst[: 0 : len(dst)-1]
	write := func(units []uint16) {
		text = append(text, units[:min(len(units), cap(text)-len(text))]...)
	}
	pad := func(count int) {
		for range min(count, cap(text)-len(text)) {
			text = append(text, ' ')
		}
	}
	format, _, _ = strings.Cut(format, "\x00")
	for format != "" && len(text) < cap(text) {
		literal, directive, found := strings.Cut(format, "%")
		write(utf16.Encode([]rune(literal)))
		if !found || len(text) == cap(text) {
			break
		}
		if tail, ok := strings.CutPrefix(directive, "%"); ok {
			text = append(text, '%')
			format = tail
			continue
		}
		leftAlign := strings.HasPrefix(directive, "-")
		body := strings.TrimPrefix(directive, "-")
		width, body := readRosterNoticeDecimal(body)
		precision := math.MaxInt32
		if next, ok := strings.CutPrefix(body, "."); ok {
			precision, body = readRosterNoticeDecimal(next)
		}
		body = strings.TrimPrefix(body, "l")
		tail, wideString := strings.CutPrefix(body, "s")
		if !wideString || len(names) == 0 {
			// Keep directives outside the announcement's wide-string substitutions.
			text = append(text, '%')
			format = directive
			continue
		}
		name := names[0]
		names = names[1:]
		name = name[:min(alloc.StrLenS(name), precision)]
		padding := max(0, width-len(name))
		if !leftAlign {
			pad(padding)
		}
		write(name)
		if leftAlign {
			pad(padding)
		}
		format = tail
	}
	dst[len(text)] = 0
}

func readRosterNoticeDecimal(text string) (int, string) {
	value, i := 0, 0
	for ; i < len(text) && text[i] >= '0' && text[i] <= '9'; i++ {
		digit := int(text[i] - '0')
		if value > (math.MaxInt32-digit)/10 {
			value = math.MaxInt32
		} else {
			value = value*10 + digit
		}
	}
	return value, text[i:]
}
