//go:build !cgo

package legacy

import "unsafe"

var regenerationUpdateToken4E01D0 byte

func init() { registerRegenerationEffect4E01D0(unsafe.Pointer(&regenerationUpdateToken4E01D0)) }
