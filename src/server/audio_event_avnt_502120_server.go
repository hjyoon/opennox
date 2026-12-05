package server

import "github.com/opennox/opennox/v1/common/sound"

// ReadAVNT binds the verified GAME.EXE 00502120 parser to the native Go sound
// descriptors. File position changes and descriptor writes retain the
// original ordering; only the caller-owned input abstraction is Go-native.
func (s *serverAudio) ReadAVNT(f File) bool {
	return readAudioEventAVNT502120(audioEventAVNTHooks502120[sound.ID, *serverSoundDescriptor]{
		loadInitialized: func() bool {
			return s.inited
		},
		readName: f.ReadString8,
		resolveSound: func(name string) sound.ID {
			return sound.ByName(name)
		},
		zeroSound: sound.SoundNone,
		readU8:    f.ReadU8,
		readI16:   f.ReadI16,
		skip:      f.Skip,
		descriptor: func(id sound.ID) *serverSoundDescriptor {
			return &s.bySound[id]
		},
		storeMaxDistance: func(descriptor *serverSoundDescriptor, value int32) {
			descriptor.MaxDist = int(value)
		},
		storeHearingFlags: func(descriptor *serverSoundDescriptor, value uint32) {
			descriptor.HearingFlags = value
		},
		storeBaseVolumePercent: func(descriptor *serverSoundDescriptor, value uint32) {
			descriptor.BaseVolumePercent = value
		},
		incrementSampleReferenceCount: func(descriptor *serverSoundDescriptor) {
			descriptor.SampleReferenceCount++
		},
		storeSelectionFlags: func(descriptor *serverSoundDescriptor, value uint32) {
			descriptor.SelectionFlags = value
		},
		storePerListenerLimit: func(descriptor *serverSoundDescriptor, value uint32) {
			descriptor.PerListenerLimit = int(value)
		},
	})
}
