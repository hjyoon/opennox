package server

import "github.com/opennox/opennox/v1/common/sound"

const audioEventAVNTDistanceScale502120 = int32(15)

// audioEventAVNTHooks502120 describes every observable read, lookup, skip,
// descriptor selection, and store made by GAME.EXE 00502120. S is the PE32
// sound index and D may be a native-width descriptor handle.
type audioEventAVNTHooks502120[S comparable, D any] struct {
	loadInitialized func() bool
	readName        func() (string, error)
	resolveSound    func(string) S
	zeroSound       S

	readU8  func() uint8
	readI16 func() int16
	skip    func(int)

	descriptor                    func(S) D
	storeMaxDistance              func(D, int32)
	storeHearingFlags             func(D, uint32)
	storeBaseVolumePercent        func(D, uint32)
	incrementSampleReferenceCount func(D)
	storeSelectionFlags           func(D, uint32)
	storePerListenerLimit         func(D, uint32)
}

// readAudioEventAVNT502120 preserves the original AVNT command parser. The
// initialized flag is cached before the name is read, and a zero sound only
// disables the five gated stores. Opcode 7 deliberately still selects the
// descriptor for the resolved sound (including sound zero) and increments its
// dword count once per nonempty payload. Both word operands are signed.
func readAudioEventAVNT502120[S comparable, D any](
	hooks audioEventAVNTHooks502120[S, D],
) bool {
	initialized := hooks.loadInitialized()
	name, err := hooks.readName()
	if err != nil {
		return false
	}
	soundID := hooks.resolveSound(name)
	update := initialized && soundID != hooks.zeroSound

	for {
		switch opcode := hooks.readU8(); opcode {
		case sound.AVNTEnd:
			return true
		case sound.AVNTVoicePriorityClass, sound.AVNTLoopCycleLimit:
			hooks.skip(1)
		case sound.AVNTPlaybackFlags:
			value := hooks.readU8()
			if update {
				descriptor := hooks.descriptor(soundID)
				hooks.storeSelectionFlags(descriptor, uint32(value))
			}
		case sound.AVNTVolumePercent:
			value := hooks.readU8()
			if update {
				descriptor := hooks.descriptor(soundID)
				hooks.storeBaseVolumePercent(descriptor, uint32(value))
			}
		case sound.AVNTConcurrentEventLimit:
			value := hooks.readU8()
			if update {
				descriptor := hooks.descriptor(soundID)
				hooks.storePerListenerLimit(descriptor, uint32(value))
			}
		case sound.AVNTPitchRange:
			hooks.skip(2)
		case sound.AVNTSampleList:
			for {
				length := hooks.readU8()
				if length == 0 {
					break
				}
				hooks.skip(int(length))
				descriptor := hooks.descriptor(soundID)
				hooks.incrementSampleReferenceCount(descriptor)
			}
		case sound.AVNTSampleDelayRange:
			hooks.skip(8)
		case sound.AVNTAudibleDistance:
			value := hooks.readI16()
			if update {
				descriptor := hooks.descriptor(soundID)
				hooks.storeMaxDistance(descriptor, int32(value)*audioEventAVNTDistanceScale502120)
			}
		case sound.AVNTHearingFlags:
			value := hooks.readI16()
			if update {
				descriptor := hooks.descriptor(soundID)
				hooks.storeHearingFlags(descriptor, uint32(int32(value)))
			}
		default:
			return false
		}
	}
}
