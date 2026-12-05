package server

import "github.com/opennox/opennox/v1/common/sound"

// ReadAUD binds the verified GAME.EXE 00502320 list reader to the native Go
// file abstraction and audio descriptor table.
func (s *serverAudio) ReadAUD(f File) bool {
	return readAudioEventAUDList502320(audioEventAUDListHooks502320{
		readCount: f.ReadI32,
		readRecord: func() bool {
			return s.readAUDRec(f)
		},
	})
}

// readAUDRec binds the verified GAME.EXE 00502370 record reader. File
// position changes and descriptor writes retain the original ordering; only
// the caller-owned input abstraction is Go-native.
func (s *serverAudio) readAUDRec(f File) bool {
	return readAudioEventAUDRecord502370(audioEventAUDRecordHooks502370[sound.ID, *serverSoundDescriptor]{
		readName: f.ReadString8,
		resolveSound: func(name string) sound.ID {
			return sound.ByName(name)
		},
		zeroSound: sound.SoundNone,
		loadInitialized: func() bool {
			return s.inited
		},
		readI16: f.ReadI16,
		readU8:  f.ReadU8,
		readI8:  f.ReadI8,
		skip:    f.Skip,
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
