package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/binfile"
)

// AudioBankFileNative resolves a file handle owned by the client's audio bank.
func AudioBankFileNative(handle *FILE) *binfile.File { return fileByHandle(handle) }

// The client owns the bank files and the sorted sample index.
var (
	AudioBankRecordNative    func(unsafe.Pointer, int32) unsafe.Pointer // GAME.EXE 004866D0.
	AudioBankLookupNative    func(unsafe.Pointer, string) uint32        // GAME.EXE 00486A10.
	AudioBankSelectNative    func(unsafe.Pointer, int32) int32          // GAME.EXE 00486B60.
	AudioBankReadNative      func(unsafe.Pointer, *byte, int32) int32   // GAME.EXE 00486DB0.
	AudioBankCloseReadNative func(unsafe.Pointer) unsafe.Pointer        // GAME.EXE 00486E00.
	AudioBankRemainingNative func(unsafe.Pointer) uint32                // PE32 bank +0x11C.
)
