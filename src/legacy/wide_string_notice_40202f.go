package legacy

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// FormatWideStringNotice_40202F applies GAME.EXE's CRT wide-string substitutions
// in chat, roster and team notices. Precision and padding count UTF-16 code
// units. Nonempty destinations have a terminator.
func FormatWideStringNotice_40202F(dst []uint16, format string, arguments ...[]uint16) {
	var local [2]wideNoticeField
	fields := local[:0]
	for _, argument := range arguments {
		fields = append(fields, wideNoticeField{text: argument})
	}
	formatWideNotice(dst, format, fields)
}

// FormatWideSpellListRow_441210 applies the original title, cost and state
// arguments to ParseCmd.c:SpellFmt.
func FormatWideSpellListRow_441210(dst []uint16, format, title string, cost int, state []uint16) {
	fields := [...]wideNoticeField{
		{text: utf16.Encode([]rune(title))},
		{decimal: &cost},
		{text: state},
	}
	formatWideNotice(dst, format, fields[:])
}

type wideNoticeField struct {
	text    []uint16
	decimal *int
}

func formatWideNotice(dst []uint16, format string, fields []wideNoticeField) {
	if len(dst) == 0 {
		return
	}
	text := dst[: 0 : len(dst)-1]
	write := func(units []uint16) {
		text = append(text, units[:min(len(units), cap(text)-len(text))]...)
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
		zeroPad := strings.HasPrefix(body, "0") && !leftAlign
		width, body := readNoticeFormatDecimal(body)
		precision := -1
		if next, ok := strings.CutPrefix(body, "."); ok {
			precision, body = readNoticeFormatDecimal(next)
		}
		body = strings.TrimPrefix(body, "l")
		if len(fields) != 0 && body != "" {
			field := fields[0]
			switch verb := body[0]; {
			case verb == 's' && field.decimal == nil:
				size := alloc.StrLenS(field.text)
				if precision >= 0 {
					size = min(size, precision)
				}
				padding := max(0, width-size)
				if !leftAlign {
					text = appendWideNoticePadding(text, ' ', padding)
				}
				write(field.text[:size])
				if leftAlign {
					text = appendWideNoticePadding(text, ' ', padding)
				}
				format, fields = body[1:], fields[1:]
				continue
			case (verb == 'd' || verb == 'i') && field.decimal != nil:
				text = appendWideNoticeDecimal(text, *field.decimal, width, precision, leftAlign, zeroPad)
				format, fields = body[1:], fields[1:]
				continue
			}
		}
		// Keep unsupported directives as literal text.
		text = append(text, '%')
		format = directive
	}
	dst[len(text)] = 0
}

func appendWideNoticePadding(text []uint16, unit uint16, count int) []uint16 {
	for range min(count, cap(text)-len(text)) {
		text = append(text, unit)
	}
	return text
}

func appendWideNoticeDecimal(text []uint16, value, width, precision int, leftAlign, zeroPad bool) []uint16 {
	digits, negative := strings.CutPrefix(strconv.Itoa(value), "-")
	if precision == 0 && value == 0 {
		digits = ""
	}
	sign := 0
	if negative {
		sign = 1
	}
	if precision < 0 && zeroPad {
		precision = width - sign
	}
	zeros := max(0, precision-len(digits))
	padding := max(0, width-sign-zeros-len(digits))
	if !leftAlign {
		text = appendWideNoticePadding(text, ' ', padding)
	}
	if negative {
		text = appendWideNoticePadding(text, '-', 1)
	}
	text = appendWideNoticePadding(text, '0', zeros)
	for i := range min(len(digits), cap(text)-len(text)) {
		text = append(text, uint16(digits[i]))
	}
	if leftAlign {
		text = appendWideNoticePadding(text, ' ', padding)
	}
	return text
}

func readNoticeFormatDecimal(text string) (int, string) {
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
