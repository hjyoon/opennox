package server

func (s *serverAudio) soundDescriptor_501EA0(soundID int32) *serverSoundDescriptor {
	return &s.bySound[uint32(soundID)]
}

// AddAudio binds GAME.EXE 00501EA0, 00501EF0, 00501F10, and 00501F30 to
// native Go pointers. PE32 scalar fields are narrowed explicitly to dwords so
// amd64 and arm64 builds retain the original signed overflow behavior.
func (s *serverAudio) AddAudio(event *AudioEvent, percentage int) {
	audioEventInsert501EA0(event, int32(percentage), audioEventInsertHooks501EA0[
		*serverSoundDescriptor,
		*AudioEvent,
	]{
		loadEventSound: func(event *AudioEvent) int32 {
			return int32(event.Sound)
		},
		descriptor: s.soundDescriptor_501EA0,
		testBitmap: func(soundID int32) uint32 {
			return testSoundBitmap501EF0(&s.bitmap, soundID)
		},
		setBitmap: func(soundID int32) {
			setSoundBitmap501F10(&s.bitmap, soundID)
		},
		storeListHead: func(descriptor *serverSoundDescriptor, head *AudioEvent) {
			descriptor.ListenerListHead = head
		},
		storeEventPercent: func(event *AudioEvent, percentage int32) {
			event.AudibilityPercent = int(percentage)
		},
		insert: s.insertAudioEventList501F30,
	})
}

func (s *serverAudio) insertAudioEventList501F30(descriptor *serverSoundDescriptor, event *AudioEvent) {
	insertAudioEventList501F30(descriptor, event, audioEventListHooks501F30[
		*serverSoundDescriptor,
		*AudioEvent,
	]{
		loadHead: func(descriptor *serverSoundDescriptor) *AudioEvent {
			return descriptor.ListenerListHead
		},
		storeHead: func(descriptor *serverSoundDescriptor, head *AudioEvent) {
			descriptor.ListenerListHead = head
		},
		loadPercent: func(event *AudioEvent) int32 {
			return int32(event.AudibilityPercent)
		},
		loadSound: func(event *AudioEvent) int32 {
			return int32(event.Sound)
		},
		descriptor: s.soundDescriptor_501EA0,
		loadSelectionFlagsLow: func(descriptor *serverSoundDescriptor) uint8 {
			return uint8(descriptor.SelectionFlags)
		},
		loadLimit: func(descriptor *serverSoundDescriptor) int32 {
			return int32(descriptor.PerListenerLimit)
		},
		loadNext: func(event *AudioEvent) *AudioEvent {
			return event.nextForSound
		},
		storeNext: func(event, next *AudioEvent) {
			event.nextForSound = next
		},
	})
}
