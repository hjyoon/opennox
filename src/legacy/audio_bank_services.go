package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/internal/binfile"
)

// AudioBankFileNative resolves the existing native file handle without
// reconstructing it from the packed bank's old DWORD offsets.
func AudioBankFileNative(f *FILE) *binfile.File { return fileByHandle(f) }

// The file/index owner lives in the client package. These native services
// replace the old casts of audioStructXxx's pointer fields into DWORD slots.
var (
	AudioBankRecordNative    func(unsafe.Pointer, int32) unsafe.Pointer
	AudioBankLookupNative    func(unsafe.Pointer, string) uint32
	AudioBankSelectNative    func(unsafe.Pointer, int32) int32
	AudioBankReadNative      func(unsafe.Pointer, *byte, int32) int32
	AudioBankCloseReadNative func(unsafe.Pointer) unsafe.Pointer
	AudioBankRemainingNative func(unsafe.Pointer) uint32
)
