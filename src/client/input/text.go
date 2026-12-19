package input

import (
	"unicode"

	"github.com/opennox/libs/client/keybind"
)

// scanCodeText is one six-byte record from the PE32 layout at 006F7428.
type scanCodeText struct {
	lower uint16
	upper uint16
	altGr uint16
}

type textHandler struct {
	language int
	modKey   keybind.Key
	textMap  [keyboardScanCount]scanCodeText
}

// SetLanguage selects the scan-code layout initialized at 0047DBD0.
func (h *Handler) SetLanguage(code int) {
	h.language = code
	h.textMap = genericScanCodeText
	h.modKey = 0
	var layout map[keybind.Key]scanCodeText
	switch code {
	case 1, 2, 3, 5:
		h.modKey = keybind.KeyRAlt
	}
	switch code {
	case 0, 4, 6, 7, 8, 9:
		layout = usScanCodeText
	case 1:
		layout = ukScanCodeText
	case 2:
		layout = germanScanCodeText
	case 3:
		layout = frenchScanCodeText
	case 5:
		layout = italianScanCodeText
	}
	for scan, text := range layout {
		h.textMap[scan] = text
	}
}

// KeyToWChar translates a scan code or passes through an already translated
// code unit, as the original routine at 0047F950 does.
func (h *Handler) KeyToWChar(scan keybind.Key) uint16 {
	if scan >= keyboardScanCount {
		return uint16(scan)
	}
	switch scan {
	case keybind.KeyLShift, keybind.KeyRShift:
		return 0
	case h.modKey:
		return 0
	case keybind.KeyCaps:
		h.k.updateCapsLock_47FA1E()
		return 0
	}
	text := h.textMap[scan]
	if h.altGrActive() {
		return text.altGr
	}
	upper := h.KeyModShift() || h.k.capsLock && scanCodeCapsLetter(text.lower)
	if h.KeyModAlt() {
		text = openNoxAltScanCodeText[scan]
	}
	if upper {
		return text.upper
	}
	return text.lower
}

// AltAccentActive reports whether the OpenNox accent shortcuts take over
// character translation for the currently held modifiers.
func (h *Handler) AltAccentActive() bool {
	return h.KeyModAlt() && !h.altGrActive()
}

func (h *Handler) altGrActive() bool {
	return h.modKey != 0 && h.IsPressed(h.modKey)
}

// scanCodeCapsLetter matches the original C locale classification for the
// lowercase code units returned by these keyboard layouts.
func scanCodeCapsLetter(b uint16) bool {
	if b >= 192 {
		return false
	}
	switch b {
	case 170, 181, 186:
		return false
	default:
		return unicode.IsLetter(rune(b))
	}
}

var (
	genericScanCodeText = [keyboardScanCount]scanCodeText{
		0xe:  {lower: '\b', upper: '\b'},
		0xf:  {lower: '\t', upper: '\t'},
		0x1c: {lower: '\n', upper: '\n'},
		0x39: {lower: ' ', upper: ' '},
		0x52: {lower: '0', upper: '0'},
		0x4f: {lower: '1', upper: '1'},
		0x50: {lower: '2', upper: '2'},
		0x51: {lower: '3', upper: '3'},
		0x4b: {lower: '4', upper: '4'},
		0x4c: {lower: '5', upper: '5'},
		0x4d: {lower: '6', upper: '6'},
		0x47: {lower: '7', upper: '7'},
		0x48: {lower: '8', upper: '8'},
		0x49: {lower: '9', upper: '9'},
		0xd3: {lower: '\b', upper: '\b'},
	}
	usScanCodeText = map[keybind.Key]scanCodeText{
		0x2:  {lower: '1', upper: '!'},
		0x3:  {lower: '2', upper: '@'},
		0x4:  {lower: '3', upper: '#'},
		0x5:  {lower: '4', upper: '$'},
		0x6:  {lower: '5', upper: '%'},
		0x7:  {lower: '6', upper: '^'},
		0x8:  {lower: '7', upper: '&'},
		0x9:  {lower: '8', upper: '*'},
		0xa:  {lower: '9', upper: '('},
		0xb:  {lower: '0', upper: ')'},
		0xc:  {lower: '-', upper: '_'},
		0xd:  {lower: '=', upper: '+'},
		0x10: {lower: 'q', upper: 'Q'},
		0x11: {lower: 'w', upper: 'W'},
		0x12: {lower: 'e', upper: 'E'},
		0x13: {lower: 'r', upper: 'R'},
		0x14: {lower: 't', upper: 'T'},
		0x15: {lower: 'y', upper: 'Y'},
		0x16: {lower: 'u', upper: 'U'},
		0x17: {lower: 'i', upper: 'I'},
		0x18: {lower: 'o', upper: 'O'},
		0x19: {lower: 'p', upper: 'P'},
		0x1a: {lower: '[', upper: '{'},
		0x1b: {lower: ']', upper: '}'},
		0x1e: {lower: 'a', upper: 'A'},
		0x1f: {lower: 's', upper: 'S'},
		0x20: {lower: 'd', upper: 'D'},
		0x21: {lower: 'f', upper: 'F'},
		0x22: {lower: 'g', upper: 'G'},
		0x23: {lower: 'h', upper: 'H'},
		0x24: {lower: 'j', upper: 'J'},
		0x25: {lower: 'k', upper: 'K'},
		0x26: {lower: 'l', upper: 'L'},
		0x27: {lower: ';', upper: ':'},
		0x28: {lower: '\'', upper: '"'},
		0x29: {lower: '`', upper: '~'},
		0x2b: {lower: '\\', upper: '|'},
		0x2c: {lower: 'z', upper: 'Z'},
		0x2d: {lower: 'x', upper: 'X'},
		0x2e: {lower: 'c', upper: 'C'},
		0x2f: {lower: 'v', upper: 'V'},
		0x30: {lower: 'b', upper: 'B'},
		0x31: {lower: 'n', upper: 'N'},
		0x32: {lower: 'm', upper: 'M'},
		0x33: {lower: ',', upper: '<'},
		0x34: {lower: '.', upper: '>'},
		0x35: {lower: '/', upper: '?'},
		0x37: {lower: '*', upper: '*'},
		0x4a: {lower: '-', upper: '-'},
		0x4e: {lower: '+', upper: '+'},
		0x53: {lower: '.', upper: '.'},
		0x9c: {lower: '\n', upper: '\n'},
		0xb5: {lower: '/', upper: '/'},
	}
	ukScanCodeText = map[keybind.Key]scanCodeText{
		0x2:  {lower: '1', upper: '!'},
		0x3:  {lower: '2', upper: '"'},
		0x4:  {lower: '3', upper: '£'},
		0x5:  {lower: '4', upper: '$', altGr: '€'},
		0x6:  {lower: '5', upper: '%'},
		0x7:  {lower: '6', upper: '^'},
		0x8:  {lower: '7', upper: '&'},
		0x9:  {lower: '8', upper: '*'},
		0xa:  {lower: '9', upper: '('},
		0xb:  {lower: '0', upper: ')'},
		0xc:  {lower: '-', upper: '_'},
		0xd:  {lower: '=', upper: '+'},
		0x10: {lower: 'q', upper: 'Q'},
		0x11: {lower: 'w', upper: 'W'},
		0x12: {lower: 'e', upper: 'E'},
		0x13: {lower: 'r', upper: 'R'},
		0x14: {lower: 't', upper: 'T'},
		0x15: {lower: 'y', upper: 'Y'},
		0x16: {lower: 'u', upper: 'U'},
		0x17: {lower: 'i', upper: 'I'},
		0x18: {lower: 'o', upper: 'O'},
		0x19: {lower: 'p', upper: 'P'},
		0x1a: {lower: '[', upper: '{'},
		0x1b: {lower: ']', upper: '}'},
		0x1e: {lower: 'a', upper: 'A'},
		0x1f: {lower: 's', upper: 'S'},
		0x20: {lower: 'd', upper: 'D'},
		0x21: {lower: 'f', upper: 'F'},
		0x22: {lower: 'g', upper: 'G'},
		0x23: {lower: 'h', upper: 'H'},
		0x24: {lower: 'j', upper: 'J'},
		0x25: {lower: 'k', upper: 'K'},
		0x26: {lower: 'l', upper: 'L'},
		0x27: {lower: ';', upper: ':'},
		0x28: {lower: '\'', upper: '@'},
		0x29: {lower: '`', upper: '¬', altGr: '¦'},
		0x2b: {lower: '#', upper: '~'},
		0x2c: {lower: 'z', upper: 'Z'},
		0x2d: {lower: 'x', upper: 'X'},
		0x2e: {lower: 'c', upper: 'C'},
		0x2f: {lower: 'v', upper: 'V'},
		0x30: {lower: 'b', upper: 'B'},
		0x31: {lower: 'n', upper: 'N'},
		0x32: {lower: 'm', upper: 'M'},
		0x33: {lower: ',', upper: '<'},
		0x34: {lower: '.', upper: '>'},
		0x35: {lower: '/', upper: '?'},
		0x37: {lower: '*', upper: '*'},
		0x4a: {lower: '-', upper: '-'},
		0x4e: {lower: '+', upper: '+'},
		0x53: {lower: '.', upper: '.'},
		0x56: {lower: '\\', upper: '|'},
		0x9c: {lower: '\n', upper: '\n'},
		0xb5: {lower: '/', upper: '/'},
	}
	germanScanCodeText = map[keybind.Key]scanCodeText{
		0x2:  {lower: '1', upper: '!'},
		0x3:  {lower: '2', upper: '"', altGr: '²'},
		0x4:  {lower: '3', upper: '§', altGr: '³'},
		0x5:  {lower: '4', upper: '$'},
		0x6:  {lower: '5', upper: '%'},
		0x7:  {lower: '6', upper: '&'},
		0x8:  {lower: '7', upper: '/', altGr: '{'},
		0x9:  {lower: '8', upper: '(', altGr: '['},
		0xa:  {lower: '9', upper: ')', altGr: ']'},
		0xb:  {lower: '0', upper: '=', altGr: '}'},
		0xc:  {lower: 'ß', upper: '?', altGr: '\\'},
		0xd:  {lower: '´', upper: '`'},
		0x10: {lower: 'q', upper: 'Q', altGr: '@'},
		0x11: {lower: 'w', upper: 'W'},
		0x12: {lower: 'e', upper: 'E'},
		0x13: {lower: 'r', upper: 'R'},
		0x14: {lower: 't', upper: 'T'},
		0x15: {lower: 'z', upper: 'Z'},
		0x16: {lower: 'u', upper: 'U'},
		0x17: {lower: 'i', upper: 'I'},
		0x18: {lower: 'o', upper: 'O'},
		0x19: {lower: 'p', upper: 'P'},
		0x1a: {lower: 'ü', upper: 'Ü'},
		0x1b: {lower: '+', upper: '*', altGr: '~'},
		0x1e: {lower: 'a', upper: 'A'},
		0x1f: {lower: 's', upper: 'S'},
		0x20: {lower: 'd', upper: 'D'},
		0x21: {lower: 'f', upper: 'F'},
		0x22: {lower: 'g', upper: 'G'},
		0x23: {lower: 'h', upper: 'H'},
		0x24: {lower: 'j', upper: 'J'},
		0x25: {lower: 'k', upper: 'K'},
		0x26: {lower: 'l', upper: 'L'},
		0x27: {lower: 'ö', upper: 'Ö'},
		0x28: {lower: 'ä', upper: 'Ä'},
		0x29: {lower: '^', upper: '°'},
		0x2b: {lower: '#', upper: '\''},
		0x2c: {lower: 'y', upper: 'Y'},
		0x2d: {lower: 'x', upper: 'X'},
		0x2e: {lower: 'c', upper: 'C'},
		0x2f: {lower: 'v', upper: 'V'},
		0x30: {lower: 'b', upper: 'B'},
		0x31: {lower: 'n', upper: 'N'},
		0x32: {lower: 'm', upper: 'M', altGr: 'µ'},
		0x33: {lower: ',', upper: ';'},
		0x34: {lower: '.', upper: ':'},
		0x35: {lower: '-', upper: '_'},
		0x37: {lower: '*', upper: '*'},
		0x4a: {lower: '-', upper: '-'},
		0x4e: {lower: '+', upper: '+'},
		0x53: {lower: ',', upper: ','},
		0x56: {lower: '<', upper: '>', altGr: '|'},
		0x9c: {lower: '\n', upper: '\n'},
		0xb5: {lower: '/', upper: '/'},
	}
	frenchScanCodeText = map[keybind.Key]scanCodeText{
		0x2:  {lower: '&', upper: '1'},
		0x3:  {lower: 'é', upper: '2', altGr: '~'},
		0x4:  {lower: '"', upper: '3', altGr: '#'},
		0x5:  {lower: '\'', upper: '4', altGr: '{'},
		0x6:  {lower: '(', upper: '5', altGr: '['},
		0x7:  {lower: '-', upper: '6', altGr: '|'},
		0x8:  {lower: 'è', upper: '7', altGr: '`'},
		0x9:  {lower: '_', upper: '8', altGr: '\\'},
		0xa:  {lower: 'ç', upper: '9'},
		0xb:  {lower: 'à', upper: '0', altGr: '@'},
		0xc:  {lower: ')', upper: '°', altGr: ']'},
		0xd:  {lower: '=', upper: '+', altGr: '}'},
		0x10: {lower: 'a', upper: 'A'},
		0x11: {lower: 'z', upper: 'Z'},
		0x12: {lower: 'e', upper: 'E'},
		0x13: {lower: 'r', upper: 'R'},
		0x14: {lower: 't', upper: 'T'},
		0x15: {lower: 'y', upper: 'Y'},
		0x16: {lower: 'u', upper: 'U'},
		0x17: {lower: 'i', upper: 'I'},
		0x18: {lower: 'o', upper: 'O'},
		0x19: {lower: 'p', upper: 'P'},
		0x1a: {lower: '^', upper: '¨'},
		0x1b: {lower: '$', upper: '£', altGr: '¤'},
		0x1e: {lower: 'q', upper: 'Q'},
		0x1f: {lower: 's', upper: 'S'},
		0x20: {lower: 'd', upper: 'D'},
		0x21: {lower: 'f', upper: 'F'},
		0x22: {lower: 'g', upper: 'G'},
		0x23: {lower: 'h', upper: 'H'},
		0x24: {lower: 'j', upper: 'J'},
		0x25: {lower: 'k', upper: 'K'},
		0x26: {lower: 'l', upper: 'L'},
		0x27: {lower: 'm', upper: 'M'},
		0x28: {lower: 'ù', upper: '%'},
		0x29: {lower: '²', upper: 0x0000},
		0x2b: {lower: '*', upper: 'µ'},
		0x2c: {lower: 'w', upper: 'W'},
		0x2d: {lower: 'x', upper: 'X'},
		0x2e: {lower: 'c', upper: 'C'},
		0x2f: {lower: 'v', upper: 'V'},
		0x30: {lower: 'b', upper: 'B'},
		0x31: {lower: 'n', upper: 'N'},
		0x32: {lower: ',', upper: '?'},
		0x33: {lower: ';', upper: '.'},
		0x34: {lower: ':', upper: '/'},
		0x35: {lower: '!', upper: '§'},
		0x37: {lower: '*', upper: '*'},
		0x4a: {lower: '-', upper: '-'},
		0x4e: {lower: '+', upper: '+'},
		0x53: {lower: '.', upper: '.'},
		0x56: {lower: '<', upper: '>'},
		0x9c: {lower: '\n', upper: '\n'},
		0xb5: {lower: '/', upper: '/'},
	}
	italianScanCodeText = map[keybind.Key]scanCodeText{
		0x2:  {lower: '1', upper: '!'},
		0x3:  {lower: '2', upper: '"'},
		0x4:  {lower: '3', upper: '£'},
		0x5:  {lower: '4', upper: '$'},
		0x6:  {lower: '5', upper: '%'},
		0x7:  {lower: '6', upper: '&'},
		0x8:  {lower: '7', upper: '/'},
		0x9:  {lower: '8', upper: '('},
		0xa:  {lower: '9', upper: ')'},
		0xb:  {lower: '0', upper: '='},
		0xc:  {lower: '\'', upper: '?'},
		0xd:  {lower: 'ì', upper: '^'},
		0x10: {lower: 'q', upper: 'Q'},
		0x11: {lower: 'w', upper: 'W'},
		0x12: {lower: 'e', upper: 'E'},
		0x13: {lower: 'r', upper: 'R'},
		0x14: {lower: 't', upper: 'T'},
		0x15: {lower: 'y', upper: 'Y'},
		0x16: {lower: 'u', upper: 'U'},
		0x17: {lower: 'i', upper: 'I'},
		0x18: {lower: 'o', upper: 'O'},
		0x19: {lower: 'p', upper: 'P'},
		0x1a: {lower: 'è', upper: 'é', altGr: '['},
		0x1b: {lower: '+', upper: '*', altGr: ']'},
		0x1e: {lower: 'a', upper: 'A'},
		0x1f: {lower: 's', upper: 'S'},
		0x20: {lower: 'd', upper: 'D'},
		0x21: {lower: 'f', upper: 'F'},
		0x22: {lower: 'g', upper: 'G'},
		0x23: {lower: 'h', upper: 'H'},
		0x24: {lower: 'j', upper: 'J'},
		0x25: {lower: 'k', upper: 'K'},
		0x26: {lower: 'l', upper: 'L'},
		0x27: {lower: 'ò', upper: 'ç', altGr: '@'},
		0x28: {lower: 'à', upper: '°', altGr: '#'},
		0x29: {lower: '\\', upper: '|'},
		0x2b: {lower: 'ù', upper: '§'},
		0x2c: {lower: 'z', upper: 'Z'},
		0x2d: {lower: 'x', upper: 'X'},
		0x2e: {lower: 'c', upper: 'C'},
		0x2f: {lower: 'v', upper: 'V'},
		0x30: {lower: 'b', upper: 'B'},
		0x31: {lower: 'n', upper: 'N'},
		0x32: {lower: 'm', upper: 'M'},
		0x33: {lower: ',', upper: ';'},
		0x34: {lower: '.', upper: ':'},
		0x35: {lower: '-', upper: '_'},
		0x37: {lower: '*', upper: '*'},
		0x4a: {lower: '-', upper: '-'},
		0x4e: {lower: '+', upper: '+'},
		0x53: {lower: '.', upper: '.'},
		0x56: {lower: '<', upper: '>'},
		0x9c: {lower: '\n', upper: '\n'},
		0xb5: {lower: '/', upper: '/'},
	}
	// OpenNox's accent shortcuts for Alt when the layout has no active AltGr.
	openNoxAltScanCodeText = [keyboardScanCount]scanCodeText{
		0x2:  {lower: '1', upper: '!'},
		0x3:  {lower: '2', upper: '@'},
		0x4:  {lower: '3', upper: '#'},
		0x5:  {lower: '4', upper: '$'},
		0x6:  {lower: '5', upper: '%'},
		0x7:  {lower: '6', upper: '^'},
		0x8:  {lower: '7', upper: '&'},
		0x9:  {lower: '8', upper: '*'},
		0xa:  {lower: '9', upper: '('},
		0xb:  {lower: '0', upper: ')'},
		0xc:  {lower: '-', upper: '_'},
		0xd:  {lower: '=', upper: '+'},
		0xe:  {lower: '\b', upper: '\b'},
		0xf:  {lower: '\t', upper: '\t'},
		0x10: {lower: 'é', upper: 'É'},
		0x11: {lower: 'ö', upper: 'Ö'},
		0x12: {lower: 'ó', upper: 'Ó'},
		0x13: {lower: 'ê', upper: 'Ê'},
		0x14: {lower: 'å', upper: 'Å'},
		0x15: {lower: 'í', upper: 'Í'},
		0x16: {lower: 'ã', upper: 'Ã'},
		0x17: {lower: 'ø', upper: 'Ø'},
		0x18: {lower: 'ù', upper: 'Ù'},
		0x19: {lower: 'ç', upper: 'Ç'},
		0x1a: {lower: 'õ', upper: 'Õ'},
		0x1b: {lower: 'ú', upper: 'Ú'},
		0x1c: {lower: '\n', upper: '\n'},
		0x1e: {lower: 'ô', upper: 'Ô'},
		0x1f: {lower: 'û', upper: 'Û'},
		0x20: {lower: 'â', upper: 'Â'},
		0x21: {lower: 'à', upper: 'À'},
		0x22: {lower: 'ï', upper: 'Ï'},
		0x23: {lower: 'ð', upper: 'Ð'},
		0x24: {lower: 'î', upper: 'Î'},
		0x25: {lower: 'ë', upper: 'Ë'},
		0x26: {lower: 'ä', upper: 'Ä'},
		0x27: {lower: 'æ', upper: 'Æ'},
		0x28: {lower: 'ý', upper: 'Ý'},
		0x29: {lower: '`', upper: '~'},
		0x2b: {lower: '\\', upper: '|'},
		0x2c: {lower: 'ÿ', upper: 'ß'},
		0x2d: {lower: '÷', upper: '×'},
		0x2e: {lower: 'ñ', upper: 'Ñ'},
		0x2f: {lower: 'ì', upper: 'Ì'},
		0x30: {lower: 'è', upper: 'È'},
		0x31: {lower: 'ò', upper: 'Ò'},
		0x32: {lower: 'ü', upper: 'Ü'},
		0x33: {lower: 'á', upper: 'Á'},
		0x34: {lower: 'þ', upper: 'Þ'},
		0x35: {lower: '/', upper: '?'},
		0x37: {lower: '*', upper: '*'},
		0x39: {lower: ' ', upper: ' '},
		0x47: {lower: '7', upper: '7'},
		0x48: {lower: '8', upper: '8'},
		0x49: {lower: '9', upper: '9'},
		0x4a: {lower: '-', upper: '-'},
		0x4b: {lower: '4', upper: '4'},
		0x4c: {lower: '5', upper: '5'},
		0x4d: {lower: '6', upper: '6'},
		0x4e: {lower: '+', upper: '+'},
		0x4f: {lower: '1', upper: '1'},
		0x50: {lower: '2', upper: '2'},
		0x51: {lower: '3', upper: '3'},
		0x52: {lower: '0', upper: '0'},
		0x53: {lower: '.', upper: '.'},
	}
)
