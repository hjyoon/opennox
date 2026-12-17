package sound

import (
	"encoding/binary"
	"io"
)

// WaveOverride describes the PCM data selected for a sound bank entry.
type WaveOverride struct {
	PayloadSize uint32
	SampleRate  uint32
	FormatFlags uint32
}

// ReadWaveOverride_486C60 leaves the file at the sample data, using the
// original bank reader's chunk lengths and block-alignment fields.
func ReadWaveOverride_486C60(wav io.ReadSeeker) (WaveOverride, bool) {
	var header [12]byte
	if _, err := io.ReadFull(wav, header[:]); err != nil || string(header[:4]) != "RIFF" || string(header[8:]) != "WAVE" {
		return WaveOverride{}, false
	}

	var chunk [8]byte
	var format [16]byte
	var length uint32
	foundFormat := false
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
		// The original can divide by an uninitialized or zero channel count.
		return WaveOverride{}, false
	}

	const waveOverrideFormatBit_486D14 = 0x02
	flags := uint32(waveOverrideFormatBit_486D14)
	if binary.LittleEndian.Uint16(format[12:])/channels == 2 {
		flags |= BankFormatPCM16
	}
	if channels == 2 {
		flags |= BankFormatStereo
	}
	return WaveOverride{
		PayloadSize: length,
		SampleRate:  binary.LittleEndian.Uint32(format[4:]),
		FormatFlags: flags,
	}, true
}
