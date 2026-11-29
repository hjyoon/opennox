//go:build !cgo

package legacy

import "unsafe"

var clientDrawParserTokens [6]byte

var clientDrawParserIDs = clientDrawParserIdentities{
	static:       unsafe.Pointer(&clientDrawParserTokens[0]),
	staticRandom: unsafe.Pointer(&clientDrawParserTokens[1]),
	animate:      unsafe.Pointer(&clientDrawParserTokens[2]),
	conditional:  unsafe.Pointer(&clientDrawParserTokens[3]),
	slave:        unsafe.Pointer(&clientDrawParserTokens[4]),
	door:         unsafe.Pointer(&clientDrawParserTokens[5]),
}
