package legacy

import (
	"strings"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type wolServiceEntry struct {
	_     [20]byte
	Next  *wolServiceEntry // PE32 +0x14
	Title [71]byte         // PE32 +0x18
	Kind  [5]byte          // PE32 +0x5F
	Args  [128]byte        // PE32 +0x64
}

var wolServiceList_656EAC *wolServiceEntry

func wolServiceListHead() **wolServiceEntry { return &wolServiceList_656EAC }

func wolGameresEndpoint(address *byte, port *uint16) int32 {
	if address == nil || port == nil {
		return 0
	}
	*address, *port = 0, 0
	for endpoint := *wolServiceListHead(); endpoint != nil; endpoint = endpoint.Next {
		if !wolEqualFoldASCII(alloc.GoStringS(endpoint.Kind[:]), "GAM") {
			continue
		}
		title := "Gameres server"
		if noxflags.HasGame(noxflags.GameModeQuest) {
			title = "Quest gameres server"
		} else if !noxflags.HasGame(noxflags.GameModeCoop) {
			return 0
		}
		if wolEqualFoldASCII(alloc.GoStringS(endpoint.Title[:]), title) && wolReadNativeEndpoint(endpoint, address, port) {
			return 1
		}
	}
	return 0
}

func wolReadNativeEndpoint(endpoint *wolServiceEntry, address *byte, port *uint16) bool {
	*address, *port = 0, 0
	var fields [3]string
	i := 0
	for part := range strings.SplitSeq(alloc.GoStringS(endpoint.Args[:]), ";") {
		if part == "" {
			continue
		}
		fields[i] = part
		i++
		if i == len(fields) {
			break
		}
	}
	if host := fields[1]; host != "" {
		alloc.StrCopy(unsafe.Slice(address, len(host)+1), host)
	}
	*port = wolParsePort(fields[2])
	return *address != 0 && *port != 0
}

func wolEqualFoldASCII(first, second string) bool {
	if len(first) != len(second) {
		return false
	}
	for i := 0; i < len(first); i++ {
		a, b := first[i], second[i]
		if a >= 'A' && a <= 'Z' {
			a += 'a' - 'A'
		}
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		if a != b {
			return false
		}
	}
	return true
}

func wolParsePort(text string) uint16 {
	return uint16(wolParseDecimal(text))
}

// WOLAPI.dll 21017BFF recognizes a decimal prefix and wraps at 32 bits.
func wolParseDecimal(text string) uint32 {
	text = strings.TrimLeft(text, " \t\n\r\v\f")
	negative := strings.HasPrefix(text, "-")
	if negative || strings.HasPrefix(text, "+") {
		text = text[1:]
	}
	var value uint32
	for i := 0; i < len(text); i++ {
		digit := text[i] - '0'
		if digit > 9 {
			break
		}
		value = value*10 + uint32(digit)
	}
	if negative {
		value = -value
	}
	return value
}
