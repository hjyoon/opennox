package sound

import (
	"bytes"
	"encoding/binary"
	"unsafe"
)

const (
	BankIndexSignature     = "GABA" // On-disk Audio.idx signature.
	BankIndexHeaderSize    = 12     // GAME.EXE 004867DE reads the header in one operation.
	BankIndexVersionOffset = 4      // GAME.EXE 0048682E checks the second header DWORD.
	BankIndexCountOffset   = 8      // GAME.EXE 004867F2 loads the third header DWORD.
	BankIndexVersion1      = 1      // GAME.EXE 0048682E selects the shorter record.
	BankIndexVersion2      = 2      // Stock Audio.idx uses the full record.
	BankIndexEntrySize1    = 32     // GAME.EXE 0048684C reads 32 bytes per version 1 entry.
	BankIndexEntrySize2    = 36     // GAME.EXE 004866DA scales the index to this stride.
)

// These bits are stored in the index entry at PE32 +0x1C.
const (
	BankFormatStereo = 0x01 // GAME.EXE 00486AC5 adds a channel for this bit.
	BankFormatPCM16  = 0x04 // GAME.EXE 00486AF6 selects two bytes per PCM sample.
	BankFormatADPCM  = 0x08 // GAME.EXE 00486ADB selects IMA ADPCM.
)

// BankIndexEntry is the 36-byte record produced by GAME.EXE 004866F0.
type BankIndexEntry struct {
	SampleName     [16]byte // PE32 +0x00, compared at 00486A28.
	BagOffset      uint32   // PE32 +0x10, the seek position at 00486BA6.
	PayloadSize    uint32   // PE32 +0x14, the length read at 00486B9D.
	SampleRate     uint32   // PE32 +0x18, read at 00486ABC.
	FormatFlags    uint32   // PE32 +0x1C, read at 00486AC2.
	ADPCMBlockSize uint32   // PE32 +0x20, read at 00486AD2.
}

var _ = [1]struct{}{}[BankIndexEntrySize2-unsafe.Sizeof(BankIndexEntry{})]

// DecodeBankIndexEntry reads a complete version 1 or version 2 disk record.
func DecodeBankIndexEntry(record []byte) BankIndexEntry {
	var entry BankIndexEntry
	copy(entry.SampleName[:], record[:16])
	entry.BagOffset = binary.LittleEndian.Uint32(record[16:20])
	entry.PayloadSize = binary.LittleEndian.Uint32(record[20:24])
	entry.SampleRate = binary.LittleEndian.Uint32(record[24:28])
	entry.FormatFlags = binary.LittleEndian.Uint32(record[28:32])
	if len(record) >= BankIndexEntrySize2 {
		entry.ADPCMBlockSize = binary.LittleEndian.Uint32(record[32:36])
	}
	return entry
}

func (entry *BankIndexEntry) Name() string {
	name := entry.SampleName[:]
	if end := bytes.IndexByte(name, 0); end >= 0 {
		name = name[:end]
	}
	return string(name)
}
