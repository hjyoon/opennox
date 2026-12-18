package opennox

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	replayConsoleInputUnits   = 256 // Committed half of the PE32 edit control's text buffer.
	replayConsoleMaxUTF8Bytes = 3 * (replayConsoleInputUnits - 1)
)

type replayConsoleEncoding uint8

const (
	replayConsoleUnknown replayConsoleEncoding = iota
	replayConsoleUTF16LE
	replayConsoleUTF8
)

// recordReplayConsoleCommand_4D33E0 writes the WCHAR count including the trailing
// NUL (GAME.EXE PE32 file offsets 0x0510AF and 0x0D3436).
func recordReplayConsoleCommand_4D33E0(command string) {
	command, _, _ = strings.Cut(command, "\x00")
	if replay.recordingWriter == nil {
		return
	}
	words := utf16.Encode([]rune(command))
	count := len(words) + 1
	record := make([]byte, 0, 9+2*count)
	record = binary.LittleEndian.AppendUint32(record, noxServer.Frame())
	record = append(record, replayOpConsoleCommand)
	record = binary.LittleEndian.AppendUint32(record, uint32(count))
	for _, word := range words {
		record = binary.LittleEndian.AppendUint16(record, word)
	}
	_, _ = replay.recordingWriter.Write(binary.LittleEndian.AppendUint16(record, 0))
}

// readReplayConsoleCommand_4D36B3 reads a console record body. GAME.EXE doubles
// the count at PE32 file offset 0x0D36CD before reading the WCHAR buffer.
func readReplayConsoleCommand_4D36B3(reader io.Reader, encoding *replayConsoleEncoding) (string, error) {
	var length [4]byte
	if _, err := io.ReadFull(reader, length[:]); err != nil {
		return "", err
	}
	count := binary.LittleEndian.Uint32(length[:])
	if *encoding == replayConsoleUnknown {
		stream, ok := reader.(io.ReadSeeker)
		if !ok {
			return "", fmt.Errorf("replay console detection requires a seekable recording")
		}
		mode, err := detectReplayConsoleEncoding(stream, count)
		if err != nil {
			return "", err
		}
		*encoding = mode
	}
	var buffer [replayConsoleMaxUTF8Bytes]byte
	payload, err := readReplayConsolePayload(reader, buffer[:], count, *encoding)
	if err != nil {
		return "", err
	}
	if *encoding == replayConsoleUTF8 {
		return string(payload), nil
	}
	words := make([]uint16, len(payload)/2-1)
	for i := range words {
		words[i] = binary.LittleEndian.Uint16(payload[2*i:])
	}
	return string(utf16.Decode(words)), nil
}

func (encoding replayConsoleEncoding) payloadSize(count uint32) int {
	switch encoding {
	case replayConsoleUTF16LE:
		if count <= replayConsoleInputUnits {
			return int(count) * 2
		}
	case replayConsoleUTF8:
		if count <= replayConsoleMaxUTF8Bytes {
			return int(count)
		}
	}
	return 0
}

func (encoding replayConsoleEncoding) validPayload(payload []byte) bool {
	if len(payload) == 0 {
		return false
	}
	if encoding == replayConsoleUTF8 {
		return bytes.IndexByte(payload, 0) < 0 && utf8.Valid(payload)
	}
	if len(payload)%2 != 0 {
		return false
	}
	// The only zero WCHAR in the original record is its final terminator.
	last := len(payload) - 2
	if binary.LittleEndian.Uint16(payload[last:]) != 0 {
		return false
	}
	for i := 0; i < last; i += 2 {
		if binary.LittleEndian.Uint16(payload[i:]) == 0 {
			return false
		}
	}
	return true
}

func readReplayConsolePayload(reader io.Reader, buffer []byte, count uint32, encoding replayConsoleEncoding) ([]byte, error) {
	size := encoding.payloadSize(count)
	if size == 0 {
		return nil, fmt.Errorf("invalid console command length %d", count)
	}
	payload := buffer[:size]
	if _, err := io.ReadFull(reader, payload); err != nil {
		return nil, err
	}
	if !encoding.validPayload(payload) {
		return nil, fmt.Errorf("invalid console command text")
	}
	return payload, nil
}

// The map version is shared by GAME.EXE and older OpenNox recordings. Only
// inspect subsequent record boundaries when both console bodies are plausible.
func detectReplayConsoleEncoding(stream io.ReadSeeker, count uint32) (replayConsoleEncoding, error) {
	pos, err := stream.Seek(0, io.SeekCurrent)
	if err != nil {
		return replayConsoleUnknown, err
	}
	wideSize, utf8Size := replayConsoleUTF16LE.payloadSize(count), replayConsoleUTF8.payloadSize(count)
	var sample [replayConsoleMaxUTF8Bytes]byte
	n, err := io.ReadFull(stream, sample[:max(wideSize, utf8Size)])
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return replayConsoleUnknown, err
	}
	wide := wideSize <= n && replayConsoleUTF16LE.validPayload(sample[:wideSize])
	narrow := utf8Size <= n && replayConsoleUTF8.validPayload(sample[:utf8Size])
	if wide && narrow {
		wide = inspectReplayTail(stream, pos+int64(wideSize), replayConsoleUTF16LE).valid()
		if !wide {
			narrow = inspectReplayTail(stream, pos+int64(utf8Size), replayConsoleUTF8).valid()
		}
	}
	if _, err := stream.Seek(pos, io.SeekStart); err != nil {
		return replayConsoleUnknown, err
	}
	switch {
	case wide:
		return replayConsoleUTF16LE, nil
	case narrow:
		return replayConsoleUTF8, nil
	default:
		return replayConsoleUnknown, fmt.Errorf("unrecognized console command encoding at byte %d", pos)
	}
}

type replayTailStatus uint8

const (
	replayTailInvalid replayTailStatus = iota
	replayTailValid
	replayTailOpenNox
	replayTailNeedsConsoleEncoding
)

func (status replayTailStatus) valid() bool {
	return status == replayTailValid || status == replayTailOpenNox
}

// probeReplayOpenNoxInput looks for file-format evidence before type 1 is
// dispatched. Spell payloads alone can be valid in both formats.
func probeReplayOpenNoxInput(stream io.ReadSeeker) (bool, error) {
	start, err := stream.Seek(0, io.SeekCurrent)
	if err != nil {
		return false, nil // A non-seekable stream can still be played in order.
	}
	status := inspectReplayTail(stream, start, replayConsoleUnknown)
	if status == replayTailNeedsConsoleEncoding {
		status = inspectReplayTail(stream, start, replayConsoleUTF16LE)
		if !status.valid() && inspectReplayTail(stream, start, replayConsoleUTF8).valid() {
			// Only old OpenNox recordings store console commands as UTF-8.
			status = replayTailOpenNox
		}
	}
	if _, err := stream.Seek(start, io.SeekStart); err != nil {
		return false, err
	}
	return status == replayTailOpenNox, nil
}

// inspectReplayTail walks record boundaries without dispatching anything. When
// no console encoding is supplied it stops at proof of OpenNox or a console
// record, which requires both its text and the following boundaries to be read.
func inspectReplayTail(stream io.ReadSeeker, start int64, encoding replayConsoleEncoding) replayTailStatus {
	if _, err := stream.Seek(start, io.SeekStart); err != nil {
		return replayTailInvalid
	}
	reader := bufio.NewReader(stream)
	var header [5]byte
	var command [replayConsoleMaxUTF8Bytes]byte
	status := replayTailValid
	for {
		if _, err := io.ReadFull(reader, header[:]); err != nil {
			if err == io.EOF {
				return status
			}
			return replayTailInvalid
		}
		op := header[4]
		var size int64
		switch op {
		case replayOpClientPacket, replayOpWestwoodClientPacket:
			if _, err := io.ReadFull(reader, header[:]); err != nil {
				return replayTailInvalid
			}
			size = int64(binary.LittleEndian.Uint32(header[1:]))
		case replayOpMapStart:
			length, err := reader.ReadByte()
			if err != nil {
				return replayTailInvalid
			}
			size = int64(length) + 4 // Map name and version.
		case replayOpConsoleCommand:
			if encoding == replayConsoleUnknown {
				return replayTailNeedsConsoleEncoding
			}
			if _, err := io.ReadFull(reader, header[:4]); err != nil {
				return replayTailInvalid
			}
			if _, err := readReplayConsolePayload(reader, command[:], binary.LittleEndian.Uint32(header[:4]), encoding); err != nil {
				return replayTailInvalid
			}
		case replayOpSessionEnd:
			return status
		case replayOpStreamKeyRandom, replayOpOpenNoxInputLayout: // No payload.
		default:
			return replayTailInvalid
		}
		if size != 0 {
			if _, err := io.CopyN(io.Discard, reader, size); err != nil {
				return replayTailInvalid
			}
		}
		switch op {
		case replayOpWestwoodClientPacket, replayOpStreamKeyRandom, replayOpOpenNoxInputLayout:
			status = replayTailOpenNox
			if encoding == replayConsoleUnknown {
				return status
			}
		}
	}
}
