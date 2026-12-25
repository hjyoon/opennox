package cryptfile

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"io"
	"math"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/binfile"
)

type section struct {
	lengthBlockOffset  uint32 // GAME.EXE 0068905C, the file offset of the reserved cipher block.
	sectionStartOffset uint32 // GAME.EXE 0068903C, the XOR header offset or the cipher payload offset.
}

type Mode int

const (
	WriteOnly = Mode(0)
	ReadOnly  = Mode(1)
	Append    = Mode(2)
)

func OpenFile(path string, accessMode Mode, key int) (*CryptFile, error) {
	var fileMode binfile.Mode
	switch accessMode {
	case WriteOnly:
		fileMode = binfile.WriteOnly
	case ReadOnly:
		fileMode = binfile.ReadOnly
	case Append:
		fileMode = binfile.ReadWrite
	}
	f, err := binfile.BinfileOpen(path, fileMode)
	if err != nil {
		return nil, err
	}
	if err = f.SetKey(key); err != nil {
		_ = f.Close()
		return nil, err
	}
	if accessMode == Append {
		if err := f.FileSeek(0, io.SeekEnd); err != nil {
			_ = f.Close()
			return nil, err
		}
	}
	return &CryptFile{
		File:     f,
		xor:      false,
		noKey:    key == -1,
		crcSum:   math.MaxUint32,
		readonly: accessMode == ReadOnly,
	}, nil
}

type CryptFile struct {
	File *binfile.Binfile

	MapObjectTypeCodes     ntype.MapObjectTypeCodes // Table for ObjectData and its nested records.
	MapObjectTypeCodeCount uint16

	readonly bool      // Read mode at GAME.EXE 00974E38.
	crcSum   uint32    // GAME.EXE 00689030.
	noKey    bool      // GAME.EXE 00689034, set when the key is -1.
	xor      bool      // GAME.EXE 00689038, set by 00426A50.
	sections []section // GAME.EXE 0068907C records the open section count.
}

func (f *CryptFile) ReadOnly() bool {
	if f == nil {
		return false
	}
	return f.readonly
}

func (f *CryptFile) SetXOR(enable bool) {
	f.xor = enable
}

func (f *CryptFile) Flush() int {
	offset, _ := f.ReserveChecksumBlock_4268E0()
	return int(offset)
}

// ReserveChecksumBlock_4268E0 aligns the stream and reserves one cipher block.
// GAME.EXE PE32 file offset 0x268E0.
func (f *CryptFile) ReserveChecksumBlock_4268E0() (int64, error) {
	if f == nil {
		return 0, nil
	}
	return f.File.FileFlush()
}

func (f *CryptFile) Close() error {
	if f == nil || f.File == nil {
		return nil
	}
	err := f.File.Close()
	f.xor = false
	f.File = nil
	return err
}

func (f *CryptFile) Seek(off int64, whence int) error {
	return f.File.FileSeek(off, whence)
}

// SkipRelative_426AA0 takes a signed PE32 displacement from the stream position.
// GAME.EXE PE32 file offset 0x26AA0.
func (f *CryptFile) SkipRelative_426AA0(relativeOffset int32) error {
	return f.Seek(int64(relativeOffset), io.SeekCurrent)
}

func cryptXor(key byte, p []byte) {
	if len(p) == 0 {
		return
	}
	for i := range p {
		p[i] ^= key
	}
}

// addCryptItemCRC_426BD0 updates the running checksum for one I/O item.
// GAME.EXE PE32 file offset 0x26BD0.
func (f *CryptFile) addCryptItemCRC_426BD0(p []byte) {
	if f == nil || f.File == nil {
		return
	}
	f.crcSum = crcUpdate(f.crcSum, p)
}

func crcUpdate(crc uint32, p []byte) uint32 {
	// GAME.EXE complements the checksum at the end of every item, including empty writes.
	for _, v := range p {
		crc = cryptItemCRCTable_5830C8[byte(crc)^v] ^ (crc >> 8)
	}
	return ^crc
}

func (f *CryptFile) Read(p []byte) (int, error) {
	n, err := f.readPayload(p)
	// The original fread reads one item of len(p) bytes. Only a complete,
	// nonempty item reaches its CRC update.
	if n != 0 && n == len(p) {
		f.addCryptItemCRC_426BD0(p)
	}
	return n, err
}

func (f *CryptFile) readPayload(p []byte) (int, error) {
	if !f.readonly {
		panic("invalid file mode")
	}
	if f.xor {
		n, err := f.File.File.Read(p)
		// The XOR path transforms the entire requested buffer, even on a short read.
		cryptXor(126, p)
		return n, err
	}
	return f.File.Read(p)
}

func (f *CryptFile) Write(p []byte) (int, error) {
	if f.readonly {
		panic("invalid file mode")
	}
	f.addCryptItemCRC_426BD0(p)
	return f.writePayload(p)
}

func (f *CryptFile) writePayload(p []byte) (int, error) {
	if f.xor {
		xorBuffer := make([]byte, len(p))
		copy(xorBuffer, p)
		cryptXor(126, xorBuffer)
		return f.File.File.Write(xorBuffer)
	}
	return f.File.Write(p)
}

// ByteItems_426AC0 transfers a byte-at-a-time CRC stream with buffered I/O.
// Sections such as MapIntro use one 00426AC0 item per payload byte.
func (f *CryptFile) ByteItems_426AC0() io.ReadWriter {
	return byteItems{file: f}
}

type byteItems struct {
	file *CryptFile
}

func (items byteItems) Read(p []byte) (int, error) {
	n, err := items.file.readPayload(p)
	for i := 0; i < n; i++ {
		items.file.addCryptItemCRC_426BD0(p[i : i+1])
	}
	return n, err
}

func (items byteItems) Write(p []byte) (int, error) {
	if items.file.readonly {
		panic("invalid file mode")
	}
	for i := range p {
		items.file.addCryptItemCRC_426BD0(p[i : i+1])
	}
	return items.file.writePayload(p)
}

// ReadWrite transfers one item with the running checksum. GAME.EXE 00426AC0,
// PE32 file offset 0x26AC0.
func (f *CryptFile) ReadWrite(p []byte) (int, error) {
	if f.readonly {
		return f.Read(p)
	}
	return f.Write(p)
}

func (f *CryptFile) WriteU8(v byte) error {
	_, err := f.Write([]byte{v})
	return err
}

func (f *CryptFile) WriteU16(v uint16) error {
	var buf [2]byte
	binary.LittleEndian.PutUint16(buf[:], v)
	_, err := f.Write(buf[:])
	return err
}

func (f *CryptFile) WriteU32(v uint32) error {
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], v)
	_, err := f.Write(buf[:])
	return err
}

func (f *CryptFile) WriteString8(s string) error {
	if len(s) > 0xff {
		s = s[:0xff]
	}
	if err := f.WriteU8(uint8(len(s))); err != nil {
		return err
	}
	_, err := f.Write([]byte(s))
	return err
}

func (f *CryptFile) WriteString32(s string) error {
	if err := f.WriteU32(uint32(len(s))); err != nil {
		return err
	}
	_, err := f.Write([]byte(s))
	return err
}

func (f *CryptFile) ReadU8() (byte, error) {
	var buf [1]byte
	_, err := f.Read(buf[:])
	if err != nil {
		return 0, err
	}
	return buf[0], nil
}

func (f *CryptFile) ReadU16() (uint16, error) {
	var buf [2]byte
	_, err := f.Read(buf[:])
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint16(buf[:]), nil
}

func (f *CryptFile) ReadU32() (uint32, error) {
	var buf [4]byte
	_, err := f.Read(buf[:])
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint32(buf[:]), nil
}

func (f *CryptFile) ReadString8() (string, error) {
	sz, err := f.ReadU8()
	if err != nil {
		return "", err
	} else if sz == 0 {
		return "", nil
	}
	buf := make([]byte, sz)
	_, err = f.Read(buf[:])
	if err != nil {
		return "", err
	}
	buf = bytes.TrimRight(buf, "\x00")
	return string(buf), nil
}

func (f *CryptFile) ReadString32() (string, error) {
	sz, err := f.ReadU32()
	if err != nil {
		return "", err
	} else if sz == 0 {
		return "", nil
	}
	buf := make([]byte, sz)
	_, err = f.Read(buf[:])
	if err != nil {
		return "", err
	}
	buf = bytes.TrimRight(buf, "\x00")
	return string(buf), nil
}

func (f *CryptFile) ReadWriteU8(writeValue byte) (byte, error) {
	if f.readonly {
		readValue, err := f.ReadU8()
		if err != nil {
			return writeValue, err
		}
		return readValue, nil
	}
	err := f.WriteU8(writeValue)
	return writeValue, err
}

func (f *CryptFile) ReadWriteU16(writeValue uint16) (uint16, error) {
	if f.readonly {
		readValue, err := f.ReadU16()
		if err != nil {
			return writeValue, err
		}
		return readValue, nil
	}
	err := f.WriteU16(writeValue)
	return writeValue, err
}

func (f *CryptFile) ReadWriteU32(writeValue uint32) (uint32, error) {
	if f.readonly {
		readValue, err := f.ReadU32()
		if err != nil {
			return writeValue, err
		}
		return readValue, nil
	}
	err := f.WriteU32(writeValue)
	return writeValue, err
}

func (f *CryptFile) ReadMaybeAlign(p []byte) error {
	return f.ReadAlignedItem_426C20(p)
}

// ReadAlignedItem_426C20 reads one item without updating the CRC. Keyed
// files consume an aligned eight-byte block. GAME.EXE PE32 offset 0x26C20.
func (f *CryptFile) ReadAlignedItem_426C20(item []byte) error {
	if !f.readonly {
		return nil
	}
	if f.xor {
		_, err := io.ReadFull(f.File.File, item)
		cryptXor(126, item)
		return err
	}
	if f.noKey {
		_, err := io.ReadFull(f.File, item)
		return err
	}
	read, err := f.File.ReadAligned(item)
	if err == nil && read != len(item) {
		return io.ErrUnexpectedEOF
	}
	return err
}

func (f *CryptFile) ReadAlignedU32() (uint32, error) {
	var buf [4]byte
	err := f.ReadAlignedItem_426C20(buf[:])
	return binary.LittleEndian.Uint32(buf[:]), err
}

// ReadWriteAlign transfers the signed version word and the padding used by
// GAME.EXE 0041C200. The original transfers eight bytes at a block boundary.
func (f *CryptFile) ReadWriteAlign() int {
	var versionBytes [2]byte
	binary.LittleEndian.PutUint16(versionBytes[:], 1)
	f.ReadWrite(versionBytes[:2])
	if int16(binary.LittleEndian.Uint16(versionBytes[:])) > 1 {
		return 0
	}
	if paddingBytes := 8 - f.File.Written()%8; paddingBytes > 0 {
		var padding [8]byte
		f.ReadWrite(padding[:paddingBytes])
	}
	return 1
}

// WriteChecksum_4268F0 stores the item CRC in a reserved cipher block.
// GAME.EXE PE32 file offset 0x268F0.
func (f *CryptFile) WriteChecksum_4268F0(checksumOffset int64) error {
	return f.File.WriteUint32At(f.crcSum, checksumOffset)
}

func (f *CryptFile) WriteChecksumAt(off int64) error {
	return f.WriteChecksum_4268F0(off)
}

func (f *CryptFile) SectionStart() {
	_ = f.BeginSection_426C90()
}

// BeginSection_426C90 reserves a length field and remembers the payload offset.
// GAME.EXE PE32 file offset 0x26C90.
func (f *CryptFile) BeginSection_426C90() error {
	if f.readonly {
		return nil
	}
	if f.xor {
		headerOffset, err := f.File.File.Seek(0, io.SeekCurrent)
		f.sections = append(f.sections, section{
			sectionStartOffset: uint32(headerOffset),
		})
		if err != nil {
			return err
		}
		var lengthPlaceholder [4]byte
		binary.LittleEndian.PutUint32(lengthPlaceholder[:], uint32(headerOffset))
		cryptXor(126, lengthPlaceholder[:])
		_, err = f.File.File.Write(lengthPlaceholder[:])
		return err
	}
	lengthBlockOffset, err := f.File.FileFlush()
	f.sections = append(f.sections, section{
		lengthBlockOffset:  uint32(lengthBlockOffset),
		sectionStartOffset: uint32(f.File.Written()),
	})
	return err
}

func (f *CryptFile) SectionEnd() {
	_ = f.EndSection_426D40()
}

// EndSection_426D40 fills the saved length for either file format.
// GAME.EXE PE32 file offset 0x26D40.
func (f *CryptFile) EndSection_426D40() error {
	if f.readonly {
		return nil
	}
	sectionCount := len(f.sections)
	currentSection := f.sections[sectionCount-1]
	f.sections = f.sections[:sectionCount-1]

	if f.xor {
		endOffset, err := f.File.File.Seek(0, io.SeekCurrent)
		if err != nil {
			return err
		}
		payloadLength := uint32(endOffset - int64(currentSection.sectionStartOffset) - 4)
		// XOR sections use raw file positions, bypassing the cipher writer's
		// seek wrapper (which ignores nonzero offsets in write modes).
		if _, err := f.File.File.Seek(int64(currentSection.sectionStartOffset), io.SeekStart); err != nil {
			return err
		}
		var lengthBytes [4]byte
		binary.LittleEndian.PutUint32(lengthBytes[:], payloadLength)
		cryptXor(126, lengthBytes[:])
		_, writeErr := f.File.File.Write(lengthBytes[:])
		_, seekErr := f.File.File.Seek(endOffset, io.SeekStart)
		if writeErr != nil {
			return writeErr
		}
		return seekErr
	}
	payloadLength := uint32(f.File.Written() - int64(currentSection.sectionStartOffset))
	return f.File.WriteUint32At(payloadLength, int64(currentSection.lengthBlockOffset))
}

// Original IEEE lookup table at GAME.EXE PE32 file offset 0x1830C8.
var cryptItemCRCTable_5830C8 = crc32.MakeTable(crc32.IEEE)
