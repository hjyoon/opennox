package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
)

func readAudioBankPlaybackFormat_486AA0(bank unsafe.Pointer, index int32, out *uint32) int32 {
	record := (*sound.BankIndexEntry)(AudioBankRecordNative(bank, index))
	format := (*[7]uint32)(unsafe.Pointer(out))
	sampleRate := record.SampleRate
	channels := (record.FormatFlags & sound.BankFormatStereo) + 1
	blockSize := record.ADPCMBlockSize
	format[audioFormatBankMarkerWord] = audioFormatBankMarker_486AB6
	format[AudioFormatSampleRateWord] = sampleRate
	format[AudioFormatChannelsWord] = channels
	format[AudioFormatADPCMBlockSizeWord] = blockSize
	if record.FormatFlags&sound.BankFormatADPCM != 0 {
		format[AudioFormatEncodingWord] = AudioEncodingADPCM
		format[AudioFormatBytesPerSampleWord] = 2
	} else {
		bytesPerSample := uint32(1)
		if record.FormatFlags&sound.BankFormatPCM16 != 0 {
			bytesPerSample = 2
		}
		format[AudioFormatEncodingWord] = AudioEncodingPCM
		format[AudioFormatBytesPerSampleWord] = bytesPerSample
	}
	return int32(format[AudioFormatBytesPerSampleWord])
}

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
