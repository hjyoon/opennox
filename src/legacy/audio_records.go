package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/timer"
)

var (
	OpenAudioContextDriver_43EA20   func(contextPtr unsafe.Pointer) int
	ShutdownAILServices_43E9F0      func()
	InitializeAudioDevice_43E940    func(devicePtr unsafe.Pointer) int
	EndAudioVoiceSample_43EFD0      func(voicePtr unsafe.Pointer) int
	CloseDigitalAudioDriver_43EC10  func() int
	DigitalAudioDriver_43F130       func() ail.Driver
	StartAudioVoiceSample_43ED00    func(voicePtr unsafe.Pointer) int
	ResumeMusicStream_43D6A0        func()
	CloseDialogStream_44D640        func()
	StartDialogStream_44D7E0        func(dialogVolume int) int
	OpenDialogStream_44D660         func(soundPath string) bool
	ApplyAudioVoiceMix_43F060       func(voicePtr unsafe.Pointer) int
	AllocateAudioVoiceSample_43EC30 func(voicePtr unsafe.Pointer) int
	FreeAudioVoiceSample_43ECB0     func(voicePtr unsafe.Pointer) int
)

const audioSampleNativeSize = 32 + 8*(unsafe.Sizeof(uintptr(0))-4)

var _ = [1]struct{}{}[audioSampleNativeSize-unsafe.Sizeof(AudioSample{})]

type AudioSample struct {
	Driver          ail.Driver     // PE32 offset 0x00.
	OwnerVoice      unsafe.Pointer // PE32 offset 0x04. Set by 0043EC55.
	Handle          ail.Sample     // PE32 offset 0x08.
	SourceExhausted uint32         // PE32 offset 0x0C. Set when refill and restart both produce no data.
	Format          unsafe.Pointer // PE32 offset 0x10. Selected from the source or context at 0043ED21.
	Buffer0         *byte          // PE32 offset 0x14. First AIL buffer.
	Buffer1         *byte          // PE32 offset 0x18. Second AIL buffer.
	EndNotified     uint32         // PE32 offset 0x1C. Set after the finish callback at 0043EDD4.
}

// These native records store pointers to allocations, interned data and callbacks.
type audioNativeLink struct{ Next, Prev, Head *audioNativeLink }

func (n *audioNativeLink) init() { n.Next, n.Prev, n.Head = n, n, n }
func (n *audioNativeLink) first() *audioNativeLink {
	if n.Next == n || n.Next == nil {
		return nil
	}
	return n.Next
}
func (n *audioNativeLink) next() *audioNativeLink {
	if n.Next == n.Head || n.Next == nil {
		return nil
	}
	return n.Next
}
func (n *audioNativeLink) remove() {
	if n.Next != nil && n.Prev != nil {
		n.Next.Prev, n.Prev.Next = n.Prev, n.Next
	}
	n.init()
}
func (n *audioNativeLink) append(v *audioNativeLink) {
	v.Next, v.Prev, v.Head = n, n.Prev, n
	n.Prev.Next, n.Prev = v, v
}
func (n *audioNativeLink) prepend(v *audioNativeLink) {
	v.Next, v.Prev, v.Head = n.Next, n, n
	n.Next.Prev, n.Next = v, v
}

type AudioChunkNative struct {
	Link   audioNativeLink    // PE32 +0x00.
	Data   *byte              // PE32 +0x0C.
	Size   uint32             // PE32 +0x10.
	Buffer *AudioBufferNative // PE32 +0x14, assigned by 00487C72.
}
type AudioBufferNative struct {
	Data       *byte           // PE32 +0x00, contiguous source data.
	Size       uint32          // PE32 +0x04, bytes in the buffer.
	Chunks     audioNativeLink // PE32 +0x08, list of source chunks.
	Format     *[7]uint32      // PE32 +0x14.
	Reserved18 uint32          // PE32 +0x18, cleared by 00487C3E.
}
type AudioMethodsNative struct {
	Reserved, Create, Destroy, Play, Stop   unsafe.Pointer
	Pause, Resume, Status, Refresh, Restart unsafe.Pointer
}

// GAME.EXE 0059DF28 is the Miles Sound System class record.
type AudioClassNative struct {
	Name                                 unsafe.Pointer // PE32 +0x00.
	Reserved04, Flags, RegistrationFlags uint32         // PE32 +0x04, +0x08 and +0x0C.
	// The driver tag is AUDm at PE32 +0x10. The four callbacks follow at +0x14.
	DriverTag, Create, Destroy, ContextCreate, ContextDestroy unsafe.Pointer
	Methods                                                   *AudioMethodsNative // PE32 +0x24.
}

// GAME.EXE 00486FE0 creates a 0x58-byte device on PE32.
type AudioDeviceNative struct {
	Link                       audioNativeLink         // PE32 +0x00.
	Class                      *AudioClassNative       // PE32 +0x0C.
	ContextCount, ContextLimit uint32                  // PE32 +0x10 and +0x14.
	Contexts                   [16]*AudioContextNative // PE32 +0x18.
}

// GAME.EXE 004871C0 creates a 0x108-byte context on PE32.
type AudioContextNative struct {
	Link                                audioNativeLink    // PE32 +0x00.
	ServiceFlags                        int32              // PE32 +0x0C, mask 0x02 skips refresh.
	AcquireCount                        uint32             // PE32 +0x10, incremented by 00487150.
	Device                              *AudioDeviceNative // PE32 +0x14.
	DeviceSlot                          int32              // PE32 +0x18, index within the owning device.
	Reserved1C                          uint32             // PE32 +0x1C.
	ReservedFormat20, PlaybackFormat    [7]uint32          // PE32 +0x20 and +0x3C.
	MixTimers                           timer.TimerGroup   // PE32 +0x58, gain, playback rate and pan. 004876F0 and 00487710 set the gain target.
	Master                              *timer.TimerGroup  // PE32 +0xB8.
	GlobalIndex, VoiceCount, VoiceLimit int32              // PE32 +0xBC, +0xC0 and +0xC4.
	Voices                              audioNativeLink    // PE32 +0xC8.
	VoiceListEditDepth                  int32              // PE32 +0xD4, checked before refreshing voices.
	RefreshCallback                     unsafe.Pointer     // PE32 +0xD8, set to 004873C0 by 00487246.
	ReservedDC                          uint32             // PE32 +0xDC.

	// 004873C0 reads or writes the four millisecond values at +0xE0, +0xE8, +0xF0 and +0xF8.
	RefreshIntervalMillis, LastRefreshDeltaMillis, PeakRefreshDeltaMillis, LastRefreshMillis uint64

	Methods     *AudioMethodsNative // PE32 +0x100.
	Reserved104 uint32              // PE32 +0x104.
}

// GAME.EXE 004BD720 allocates a 0x138-byte voice on PE32.
type AudioVoiceNative struct {
	Link                                        audioNativeLink     // PE32 +0x00.
	Kind                                        int32               // PE32 +0x0C.
	Group                                       timer.TimerGroup    // PE32 +0x10, this voice's mix timers.
	OwnerMixTimers, Master                      *timer.TimerGroup   // PE32 +0x70 and +0x74.
	Priority                                    int32               // PE32 +0x78.
	Flags                                       uint32              // PE32 +0x7C, playback and reservation bits.
	RepeatsRemaining                            int32               // PE32 +0x80, with -1 for indefinite repeat.
	Context                                     *AudioContextNative // PE32 +0x84.
	OnRefill, OnRestart, OnEnd                  unsafe.Pointer      // PE32 +0x88, +0x8C and +0x90.
	OnStop, UserData                            unsafe.Pointer      // PE32 +0x94 and +0x98.
	Reserved                                    [4]uint32           // PE32 +0x9C.
	Methods                                     *AudioMethodsNative // PE32 +0xAC.
	Mixed                                       timer.TimerGroup    // PE32 +0xB0, effective volume, rate and pan.
	Sample                                      *AudioSample        // PE32 +0x110, set by 0043EC4F.
	Refill, Restart, Finish                     unsafe.Pointer      // PE32 +0x114, +0x118 and +0x11C.
	Buffer                                      *AudioBufferNative  // PE32 +0x120.
	Chunk                                       *AudioChunkNative   // PE32 +0x124, current source chunk.
	ReadCursor                                  *byte               // PE32 +0x128, advanced while filling AIL buffers.
	AvailableBytes, RemainingBytes, Reserved134 uint32              // PE32 +0x12C, +0x130 and +0x134.
}
type audioGlobalNative struct {
	Devices, Contexts    audioNativeLink  // PE32 +0x00 and +0x0C at 005ACE08.
	ContextListEditDepth int32            // PE32 +0x18, checked by 00486F00.
	Group                timer.TimerGroup // PE32 +0x1C. GAME.EXE stores this address at 006F7B10.
	GroupInitialized     uint32           // Native initialization flag.
}

func EffectsVolumeTimers_5A601C() unsafe.Pointer {
	return clientAudioStorage.effectsVolumeTimers_5A601C
}

func ScaleAudioSampleRate_486640(mixTimers unsafe.Pointer, samplesPerSecond int) int {
	return int(timer.ScalePercentageNative486640((*timer.TimerGroup)(mixTimers), int32(samplesPerSecond)))
}

var audioPointers, _ = alloc.New(struct {
	audioRuntimeState_5ACE08  unsafe.Pointer
	dialogVolumeTimers_5A4FE4 unsafe.Pointer
	masterVolumeTimers_59ACE8 unsafe.Pointer
	playbackContext_6991F4    unsafe.Pointer
}{})

func DialogVolumeTimers_5A4FE4() unsafe.Pointer {
	return audioPointers.dialogVolumeTimers_5A4FE4
}

func AudioRuntimeState_5ACE08() unsafe.Pointer {
	return audioPointers.audioRuntimeState_5ACE08
}

func AILSampleFormatFlags_43F0E0(format unsafe.Pointer) int {
	return int(audioFormatFlags43F0E0((*uint32)(format)))
}

func FillAudioSampleBuffers_43EE00(sample *AudioSample) {
	fillAudioSampleBuffers_43EE00(unsafe.Pointer(sample))
}

func NotifyAudioSampleEnd_43EDB0(handle ail.Sample) {
	notifyAudioSampleEnd_43EDB0(handle)
}

func PlaybackAudioContext_6991F4() unsafe.Pointer {
	return audioPointers.playbackContext_6991F4
}

func SetPlaybackAudioContext_6991F4(context unsafe.Pointer) {
	audioPointers.playbackContext_6991F4 = context
}

func SetMasterVolumeTimers_59ACE8(v unsafe.Pointer) {
	audioPointers.masterVolumeTimers_59ACE8 = v
}

func RegisterAudioDevice_486FA0(class unsafe.Pointer) {
	registerAudioDevice_486FA0(class)
}

func ComputeAudioFormatRate_487D00(format unsafe.Pointer) {
	computeAudioFormatRate_487D00((*uint32)(format))
}

func AcquireAudioContext_487150(index int, format unsafe.Pointer) unsafe.Pointer {
	return acquireAudioContext_487150(int32(index), format)
}

func AllocateAudioContextVoices_487790(context unsafe.Pointer, count int) int {
	return int(allocateAudioContextVoices_487790(context, int32(count)))
}

// The context and cached sample share this seven-DWORD PE32 playback format.
const (
	audioFormatBankMarkerWord     = 0 // PE32 +0x00, written by GAME.EXE 00486AB6.
	AudioFormatEncodingWord       = 1 // PE32 +0x04, selects the decoder at 0043F0EA.
	AudioFormatSampleRateWord     = 2 // PE32 +0x08, copied to WAVEFORMAT at 0043EAA5.
	AudioFormatChannelsWord       = 3 // PE32 +0x0C, copied to WAVEFORMAT at 0043EA9D.
	AudioFormatBytesPerSampleWord = 4 // PE32 +0x10, converted to bits at 0043EABE.
	AudioFormatBytesPerSecondWord = 5 // PE32 +0x14, calculated at 00487D15.
	AudioFormatADPCMBlockSizeWord = 6 // PE32 +0x18, set from the bank entry at 00486AD5.
)

const (
	audioFormatBankMarker_486AB6    = 4
	AudioEncodingPCM                = 0 // GAME.EXE 0043F0ED uses PCM width and channels.
	audioEncodingQuarterRate_487D12 = 1 // GAME.EXE 00487D1A shifts the computed byte rate.
	AudioEncodingADPCM              = 2 // GAME.EXE 0043F114 selects the ADPCM AIL formats.
)

func audioFormatFlags43F0E0(raw *uint32) int32 {
	if raw == nil {
		return 0
	}
	fields := unsafe.Slice(raw, 5)
	if fields[AudioFormatEncodingWord] == AudioEncodingADPCM {
		if fields[AudioFormatChannelsWord] == 2 {
			return ail.SampleFormatStereoADPCM
		}
		return ail.SampleFormatMonoADPCM
	}
	if fields[AudioFormatEncodingWord] != AudioEncodingPCM {
		return 0
	}
	result := int32(0)
	if fields[AudioFormatBytesPerSampleWord] == 2 {
		result |= ail.SampleFormat16Bit
	}
	if fields[AudioFormatChannelsWord] == 2 {
		result |= ail.SampleFormatStereo
	}
	return result
}
