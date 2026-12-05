package ail

// GAME.EXE 0043F0E0 translates the playback descriptor into these AIL bits.
const (
	SampleFormat16Bit  = 0x01 // 0043F10E returns this bit for two-byte PCM samples.
	SampleFormatStereo = 0x02 // 0043F101 adds this bit for two channels.
	SampleFormatADPCM  = 0x04 // 0043F124 includes this bit for IMA ADPCM.

	SampleFormatMonoADPCM   = SampleFormatADPCM | SampleFormat16Bit
	SampleFormatStereoADPCM = SampleFormatMonoADPCM | SampleFormatStereo
)
