package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/timer"
)

var (
	Sub_43EA20                func(a1 unsafe.Pointer) int
	Sub_43E9F0                func()
	Sub_43E940                func(a1 unsafe.Pointer) int
	Sub_43EFD0                func(a1 unsafe.Pointer) int
	Sub_43EC10                func() int
	DigitalAudioDriver_43F130 func() ail.Driver
	Sub_43ED00                func(a1p unsafe.Pointer) int
	Sub_43D6A0                func()
	CloseDialogStream_44D640  func()
	StartDialogStream_44D7E0  func(a1 int) int
	OpenDialogStream_44D660   func(a1 string) bool
	Sub_43F060                func(a1p unsafe.Pointer) int
	Sub_43EC30                func(a1 unsafe.Pointer) int
	Sub_43ECB0                func(a1 unsafe.Pointer) int
)

const audioSampleNativeSize = 32 + 8*(unsafe.Sizeof(uintptr(0))-4)

var _ = [1]struct{}{}[audioSampleNativeSize-unsafe.Sizeof(AudioSample{})]

type AudioSample struct {
	Dev    ail.Driver     // 0, 0
	Field1 unsafe.Pointer // 1, 4
	Smp    ail.Sample     // 2, 8
	Field3 uint32         // 3, 12
	Field4 unsafe.Pointer // 4, 16
	Data1  *byte          // 5, 20
	Data2  *byte          // 6, 24
	Flag7  uint32         // 7, 28
}

// These private layouts replace the packed PE32 owners as a unit. In
// particular Cursor and Available no longer overlap at old offsets 296/300.
// All stored pointers refer to native allocations, interned data or C callbacks.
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
	Link   audioNativeLink
	Data   *byte
	Size   uint32
	Buffer *AudioBufferNative
}
type AudioBufferNative struct {
	Data    *byte
	Size    uint32
	Chunks  audioNativeLink
	Format  *[7]uint32
	Field24 uint32
}
type AudioMethodsNative struct {
	Reserved, Create, Destroy, Play, Stop   unsafe.Pointer
	Pause, Resume, Status, Refresh, Restart unsafe.Pointer
}
type AudioClassNative struct {
	Name                                                     unsafe.Pointer
	Field4, Flags, State                                     uint32
	Reserved, Create, Destroy, ContextCreate, ContextDestroy unsafe.Pointer
	Methods                                                  *AudioMethodsNative
}
type AudioDeviceNative struct {
	Link         audioNativeLink
	Class        *AudioClassNative
	Count, Limit uint32
	Contexts     [16]*AudioContextNative
}
type AudioContextNative struct {
	Link                        audioNativeLink
	Kind                        int32
	Users                       uint32
	Device                      *AudioDeviceNative
	Index                       int32
	Field28                     uint32
	Format32, PlaybackFormat    [7]uint32 // PE32 offsets 0x20 and 0x3C.
	Group                       timer.TimerGroup
	Master                      *timer.TimerGroup
	Priority, Count, Limit      int32
	Voices                      audioNativeLink
	Busy                        int32
	Update                      unsafe.Pointer
	Field220                    uint32
	Interval, Delta, Peak, Last uint64
	Methods                     *AudioMethodsNative
	Field260                    uint32
}
type AudioVoiceNative struct {
	Link                           audioNativeLink
	Kind                           int32
	Group                          timer.TimerGroup
	OwnerGroup, Master             *timer.TimerGroup
	Priority                       int32
	Flags                          uint32
	Repeat                         int32
	Context                        *AudioContextNative
	OnRefill, OnRestart, OnEnd     unsafe.Pointer
	OnStop, UserData               unsafe.Pointer
	Reserved                       [4]uint32
	Methods                        *AudioMethodsNative
	Mixed                          timer.TimerGroup
	Sample                         *AudioSample
	Refill, Restart, Finish        unsafe.Pointer
	Buffer                         *AudioBufferNative
	Chunk                          *AudioChunkNative
	Cursor                         *byte
	Available, Remaining, Field308 uint32
}
type audioGlobalNative struct {
	Devices, Contexts audioNativeLink
	Busy              int32
	Group             timer.TimerGroup
	GroupInitialized  uint32
}

func Get_dword_587000_127004() unsafe.Pointer {
	return clientAudioStorage.effects_timer
}

func Sub_486640(a1 unsafe.Pointer, a2 int) int {
	return int(timer.ScalePercentageNative486640((*timer.TimerGroup)(a1), int32(a2)))
}

var audioPointers, _ = alloc.New(struct {
	audioGlobal               unsafe.Pointer
	dialogVolumeTimers_5A4FE4 unsafe.Pointer
	masterVolumeTimers_59ACE8 unsafe.Pointer
	playbackContext_6991F4    unsafe.Pointer
}{})

func DialogVolumeTimers_5A4FE4() unsafe.Pointer {
	return audioPointers.dialogVolumeTimers_5A4FE4
}

func Get_dword_587000_155144() unsafe.Pointer {
	return audioPointers.audioGlobal
}

func Sub_43F0E0(v unsafe.Pointer) int {
	return int(audioFormatFlags43F0E0((*uint32)(v)))
}

func Sub_43EE00(v *AudioSample) {
	sub_43EE00Native(unsafe.Pointer(v))
}

func Sub_43EDB0(v ail.Sample) {
	sub_43EDB0Native(v)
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

func audioFormatFlags43F0E0(raw *uint32) int32 {
	if raw == nil {
		return 0
	}
	fields := unsafe.Slice(raw, 5)
	if fields[1] == 2 {
		if fields[3] == 2 {
			return 7
		}
		return 5
	}
	if fields[1] != 0 {
		return 0
	}
	result := int32(0)
	if fields[4] == 2 {
		result++
	}
	if fields[3] == 2 {
		result += 2
	}
	return result
}
