package ail

import "github.com/opennox/opennox/v1/common/sound"

// GAME.EXE 0043F0E0 translates the playback descriptor into these AIL bits.
const (
	SampleFormatMonoPCM8 = 0x00
	SampleFormat16Bit    = 0x01 // 0043F10E returns this bit for two-byte PCM samples.
	SampleFormatStereo   = 0x02 // 0043F101 adds this bit for two channels.
	SampleFormatADPCM    = 0x04 // 0043F124 includes this bit for IMA ADPCM.

	SampleFormatMonoADPCM   = SampleFormatADPCM | SampleFormat16Bit
	SampleFormatStereoADPCM = SampleFormatMonoADPCM | SampleFormatStereo
)

// BankSampleFormat_486AA0 applies GAME.EXE 00486AA0 and 0043F0E0 to the index flags.
func BankSampleFormat_486AA0(flags uint32) int32 {
	var format int32
	if flags&sound.BankFormatStereo != 0 {
		format = SampleFormatStereo
	}
	switch {
	case flags&sound.BankFormatADPCM != 0:
		format |= SampleFormatMonoADPCM
	case flags&sound.BankFormatPCM16 != 0:
		format |= SampleFormat16Bit
	}
	return format
}
