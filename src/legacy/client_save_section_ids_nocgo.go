//go:build !cgo

package legacy

import "unsafe"

var clientSaveSectionTokens [3]byte

var clientSaveSectionIDs = clientSaveSectionIdentities{
	quickbar: unsafe.Pointer(&clientSaveSectionTokens[0]),
	fileInfo: unsafe.Pointer(&clientSaveSectionTokens[1]),
	music:    unsafe.Pointer(&clientSaveSectionTokens[2]),
}
