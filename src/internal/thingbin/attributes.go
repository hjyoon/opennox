package thingbin

import (
	"fmt"
	"strings"

	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/internal/legacycrt"
)

// SplitAttribute follows the whitespace and equals tokenization of GAME.EXE
// 0044CE35 and 004E3255. The value copy at 0044CEAB and 004E32CB skips the
// first byte of the second token, usually the space after the equals sign.
func SplitAttribute(line string) (name, value string) {
	line, _, _ = strings.Cut(line, "\x00")
	line = strings.TrimLeft(line, " \t\n\r")
	if end := strings.IndexAny(line, " \t\n\r"); end >= 0 {
		name = line[:end]
		remainder := strings.TrimLeft(line[end+1:], "=")
		if remainder != "" {
			token, _, _ := strings.Cut(remainder, "=")
			return name, token[1:]
		}
		return name, name
	}
	return line, line
}

// ParseMask follows GAME.EXE 00423930 and 00423A10. A leading NULL clears
// the mask, and tokens separated by "+" retain their original whitespace.
func ParseMask[T ~uint32](value string, parse func(string) (T, error)) (mask T, lastError error) {
	if strings.HasPrefix(value, "NULL") {
		return 0, nil
	}
	for token := range strings.SplitSeq(value, "+") {
		bit, err := parse(token)
		if err != nil {
			lastError = err
		}
		mask |= bit
	}
	return mask, lastError
}

// ParseExtent follows the shape prefixes and PE32 float scans of GAME.EXE
// 00423AD0, shared by the client and server EXTENT handlers.
func ParseExtent(value string) (things.Extent, error) {
	switch {
	case strings.HasPrefix(value, "NULL"):
		return nil, nil
	case strings.HasPrefix(value, "CENTER"):
		return things.Center{}, nil
	case strings.HasPrefix(value, "CIRCLE"), strings.HasPrefix(value, "BOX"):
		dimensions := ""
		if end := strings.IndexAny(value, " \t\n\r\v\f"); end >= 0 {
			dimensions = value[end:]
		}
		first, rest, ok := legacycrt.ScanFloat32(dimensions)
		if !ok {
			return nil, fmt.Errorf("missing shape dimension in %q", value)
		}
		if strings.HasPrefix(value, "CIRCLE") {
			return things.Circle{R: first}, nil
		}
		second, _, ok := legacycrt.ScanFloat32(rest)
		if !ok {
			return nil, fmt.Errorf("missing box height in %q", value)
		}
		return things.Box{W: first, H: second}, nil
	default:
		return nil, fmt.Errorf("unsupported extent %q", value)
	}
}

func ScanDimensionPair(value string) (first, second int32, ok bool) {
	first, rest, ok := legacycrt.ScanDecimalInt32(value)
	if !ok {
		return 0, 0, false
	}
	second, _, ok = legacycrt.ScanDecimalInt32(rest)
	return first, second, ok
}
