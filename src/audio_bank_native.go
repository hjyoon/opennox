package opennox

import (
	"encoding/binary"
	"io"
	"sort"
	"unsafe"

	"github.com/opennox/libs/ifs"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Keep the bank lookup's bounded 32-byte span for a name without a terminator
// in its 16-byte slot. GAME.EXE 00486A28 passes 00407B00 to bsearch.
func audioBankIndexNameKey_407B00(entry *audioBankIndexEntry) string {
	name := alloc.GoStringS(unsafe.Slice(&entry.SampleName[0], sound.BankIndexEntrySize1))
	return legacycrt.ASCIINameKey_407B00(name)
}

func audioBankIndexEntry_4866D0(bankPtr unsafe.Pointer, index int32) unsafe.Pointer {
	bank := (*audioBank)(bankPtr)
	if bank == nil || index < 0 || uint(index) >= bank.entryCount {
		return nil
	}
	return unsafe.Add(unsafe.Pointer(bank.indexEntries), uintptr(index)*unsafe.Sizeof(audioBankIndexEntry{}))
}

func lookupAudioBankEntry_486A10(bankPtr unsafe.Pointer, name string) uint32 {
	bank := (*audioBank)(bankPtr)
	entries := unsafe.Slice(bank.indexEntries, bank.entryCount)
	key := legacycrt.ASCIINameKey_407B00(name)
	i := sort.Search(len(entries), func(i int) bool {
		return audioBankIndexNameKey_407B00(&entries[i]) >= key
	})
	if i < len(entries) && audioBankIndexNameKey_407B00(&entries[i]) == key {
		return uint32(i)
	}
	return 0xffffffff
}

func closeAudioBankRead_486E00(bankPtr unsafe.Pointer) unsafe.Pointer {
	bank := (*audioBank)(bankPtr)
	bank.selectedFile = nil
	if bank.overrideFile != nil {
		legacy.Nox_fs_close(bank.overrideFile)
		bank.overrideFile = nil
	}
	return nil
}

func audioBankRemainingNative(bankPtr unsafe.Pointer) uint32 {
	return (*audioBank)(bankPtr).remainingBytes
}

func readAudioBankEntry_486DB0(bankPtr unsafe.Pointer, data *byte, size int32) int32 {
	bank := (*audioBank)(bankPtr)
	if bank.selectedFile == nil {
		return 0
	}
	if size > int32(bank.remainingBytes) {
		size = int32(bank.remainingBytes)
	}
	if size <= 0 {
		return 0
	}
	bytesRead, _ := legacy.AudioBankFileNative(bank.selectedFile).Read(unsafe.Slice(data, int(size)))
	bank.remainingBytes -= uint32(bytesRead)
	return int32(bytesRead)
}

func selectAudioBankEntry_486B60(bankPtr unsafe.Pointer, index int32) int32 {
	bank := (*audioBank)(bankPtr)
	record := (*audioBankIndexEntry)(audioBankIndexEntry_4866D0(bankPtr, index))
	if record == nil {
		return 0
	}
	closeAudioBankRead_486E00(bankPtr)
	bank.selectedFile, bank.remainingBytes = bank.bagFile, record.PayloadSize
	result := int32(1)
	if _, err := legacy.AudioBankFileNative(bank.bagFile).Seek(int64(record.BagOffset), io.SeekStart); err != nil || record.PayloadSize == 0 {
		result = 0
	}
	if bank.useWaveOverrides == 0 {
		return result
	}
	name := alloc.GoString(&record.SampleName[0])
	f, err := ifs.Open(alloc.GoStringS(bank.overrideDirectory[:]) + name + ".wav")
	if err != nil {
		return result
	}
	wav := binfile.NewFile(f)
	bank.overrideFile = legacy.NewFileHandle(wav)
	var header [12]byte
	if _, err := io.ReadFull(wav, header[:]); err != nil || string(header[:4]) != "RIFF" || string(header[8:]) != "WAVE" {
		legacy.Nox_fs_close(bank.overrideFile)
		bank.overrideFile = nil
		return result
	}
	var chunk [8]byte
	var format [16]byte
	foundFormat := false
	var length uint32
	for {
		if _, err := io.ReadFull(wav, chunk[:]); err != nil {
			break
		}
		size := binary.LittleEndian.Uint32(chunk[4:])
		switch string(chunk[:4]) {
		case "fmt ":
			if size < uint32(len(format)) {
				break
			}
			if _, err := io.ReadFull(wav, format[:]); err != nil {
				break
			}
			foundFormat = true
			if _, err := wav.Seek(int64(size)-16, io.SeekCurrent); err != nil {
				break
			}
			continue
		case "data":
			length = size
		default:
			if _, err := wav.Seek(int64(size), io.SeekCurrent); err == nil {
				continue
			}
		}
		break
	}
	channels := binary.LittleEndian.Uint16(format[2:])
	if !foundFormat || channels == 0 {
		// The old C path read an uninitialized fmt record here. Preserve the
		// selected bag stream for malformed override files instead.
		legacy.Nox_fs_close(bank.overrideFile)
		bank.overrideFile = nil
		return result
	}
	const waveOverrideFormatBit_486D14 = 0x02
	record.FormatFlags = waveOverrideFormatBit_486D14
	if binary.LittleEndian.Uint16(format[12:])/channels == 2 {
		record.FormatFlags |= sound.BankFormatPCM16
	}
	if channels == 2 {
		record.FormatFlags |= sound.BankFormatStereo
	}
	record.SampleRate = binary.LittleEndian.Uint32(format[4:])
	bank.remainingBytes, bank.selectedFile = length, bank.overrideFile
	return 1
}
