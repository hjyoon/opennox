package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// Synchronous fixtures can supply their own allocation and release services.
var audioNativeAllocationService func(uintptr) unsafe.Pointer
var audioNativeReleaseService func(unsafe.Pointer)

func audioNativeAlloc(n uintptr) unsafe.Pointer {
	if audioNativeAllocationService != nil {
		return audioNativeAllocationService(n)
	}
	ptr, _ := alloc.Calloc(1, max(n, 1))
	return ptr
}
func audioNativeFree(p unsafe.Pointer) {
	if p == nil {
		return
	}
	if audioNativeReleaseService != nil {
		audioNativeReleaseService(p)
	} else {
		alloc.FreeWithCRT(p)
	}
}

// The synchronous seams substitute only the Miles services at the original
// boundary; production uses the real AIL handle and complete native pointers.
type audioSourceServices struct {
	UserData   func(ail.Sample) *AudioSample
	Ready      func(ail.Sample) int
	Load       func(ail.Sample, uint32, unsafe.Pointer, uint32)
	Dependency func(string, *AudioVoiceNative)
}

var audioSourceTestServices *audioSourceServices

func audioSourceDependency(name string, v *AudioVoiceNative) {
	if svc := audioSourceTestServices; svc != nil && svc.Dependency != nil {
		svc.Dependency(name, v)
	}
}

func audioSourceEnd(sample *AudioSample) {
	if sample.EndNotified == 0 {
		voice := (*AudioVoiceNative)(sample.OwnerVoice)
		audioNativeCall(voice.Finish, unsafe.Pointer(voice))
		// The callback can write Flag7; the original overwrites it afterwards.
		sample.EndNotified = 1
	}
}

func AudioSampleFinishNative(sample *AudioSample) { audioSourceEnd(sample) }

func notifyAudioSampleEnd_43EDB0(handle ail.Sample) {
	playbackHandle := handle
	var sample *AudioSample
	if svc := audioSourceTestServices; svc != nil && svc.UserData != nil {
		sample = svc.UserData(playbackHandle)
	} else {
		sample = playbackHandle.UserData().(*AudioSample)
	}
	audioSourceEnd(sample)
}

func fillAudioSampleBuffers_43EE00(samplePtr unsafe.Pointer) int32 {
	sample := (*AudioSample)(samplePtr)
	ready := func() int {
		if svc := audioSourceTestServices; svc != nil && svc.Ready != nil {
			return svc.Ready(sample.Handle)
		}
		return sample.Handle.BufferReady()
	}
	for index := ready(); index != -1; index = ready() {
		voice := (*AudioVoiceNative)(sample.OwnerVoice)
		destination := sample.Buffer0
		if index != 0 {
			destination = sample.Buffer1
		}
		var bufferData, pendingData, pendingDestination *byte
		var bufferSize, pendingSize uint32
		if sample.SourceExhausted == 0 {
			for int32(bufferSize) < 0x4000 {
				available := voice.Available
				if available == 0 {
					audioNativeCall(voice.Refill, unsafe.Pointer(voice))
					available = voice.Available
					if available == 0 {
						audioNativeCall(voice.Restart, unsafe.Pointer(voice))
						available = voice.Available
						if available == 0 {
							sample.SourceExhausted = 1
							break
						}
					}
				}
				if bufferSize == 0 {
					bufferData = voice.Cursor
				}
				if bufferSize != 0 || int32(available) < 0x4000 || pendingData != nil {
					if int32(available+bufferSize) > 0x4000 {
						available = 0x4000 - bufferSize
					}
					if available != 0 {
						if pendingData != nil {
							if pendingSize != 0 {
								copy(unsafe.Slice(pendingDestination, int(pendingSize)), unsafe.Slice(pendingData, int(pendingSize)))
								bufferData, pendingData = pendingDestination, nil
							}
							copy(unsafe.Slice(destination, int(available)), unsafe.Slice(voice.Cursor, int(available)))
						} else if pendingSize == 0 {
							pendingData, pendingDestination, pendingSize = voice.Cursor, destination, available
						} else {
							copy(unsafe.Slice(destination, int(available)), unsafe.Slice(voice.Cursor, int(available)))
						}
						destination = (*byte)(unsafe.Add(unsafe.Pointer(destination), uintptr(available)))
					}
				}
				// A full first source uses all available bytes, even above 0x4000.
				// Only concatenated/deferred copies are bounded to the scratch size.
				voice.Available -= available
				voice.Remaining -= available
				voice.Cursor = (*byte)(unsafe.Add(unsafe.Pointer(voice.Cursor), uintptr(available)))
				bufferSize += available
				if sample.SourceExhausted != 0 {
					break
				}
			}
		}
		if svc := audioSourceTestServices; svc != nil && svc.Load != nil {
			svc.Load(sample.Handle, uint32(index), unsafe.Pointer(bufferData), bufferSize)
		} else {
			sample.Handle.LoadBuffer(uint32(index), unsafe.Slice(bufferData, int(bufferSize)))
		}
	}
	return -1
}

func sub_4BD720Native(p unsafe.Pointer) unsafe.Pointer {
	ctx := (*AudioContextNative)(p)
	v := (*AudioVoiceNative)(audioNativeAlloc(unsafe.Sizeof(AudioVoiceNative{})))
	if v == nil {
		return nil
	}
	v.Link.init()
	v.Mixed.Init()
	sub_4BD7C0Native(unsafe.Pointer(v))
	v.Context, v.Methods = ctx, ctx.Methods
	if audioNativeCall(v.Methods.Create, unsafe.Pointer(v)) == 0 {
		return unsafe.Pointer(v)
	}
	sub_4BD7A0Native(unsafe.Pointer(v))
	return nil
}

func sub_4BD7A0Native(p unsafe.Pointer) {
	v := (*AudioVoiceNative)(p)
	audioNativeVoid(v.Methods.Destroy, p)
	audioNativeFree(p)
}

func sub_4BD7C0Native(p unsafe.Pointer) unsafe.Pointer {
	v := (*AudioVoiceNative)(p)
	// Native callback slots can be initialized before their previous bytes
	// hold valid pointers. Store the code addresses without a GC barrier.
	*(*uintptr)(unsafe.Pointer(&v.Refill)) = uintptr(audioCallbackIdentities[0])
	*(*uintptr)(unsafe.Pointer(&v.Restart)) = uintptr(audioCallbackIdentities[1])
	*(*uintptr)(unsafe.Pointer(&v.Finish)) = uintptr(audioCallbackIdentities[2])
	v.OnRefill, v.OnRestart, v.OnEnd, v.UserData = nil, nil, nil, nil
	v.Kind = 1
	v.Flags, v.Repeat, v.Priority = 0, 0, 0
	v.Master = audioNativeMasterGroup()
	v.OwnerGroup = nil
	v.Group.Init()
	v.Buffer = nil
	return unsafe.Pointer(&v.Group)
}

func sub_4BD840Native(p unsafe.Pointer) {
	v := (*AudioVoiceNative)(p)
	v.Mixed.Init()
	v.Mixed.Mix(&v.Group)
	v.Group.ClearUpdated()
	if v.OwnerGroup != nil {
		v.Mixed.Mix(v.OwnerGroup)
		v.OwnerGroup.ClearUpdated()
	}
	if v.Master != nil {
		v.Mixed.Mix(v.Master)
	}
	v.Mixed.Mix(&v.Context.Group)
	if v.Context.Master != nil {
		v.Mixed.Mix(v.Context.Master)
	}
}

func sub_4BD8C0Native(p unsafe.Pointer) int32 {
	v := (*AudioVoiceNative)(p)
	if v.OnRefill != nil {
		if result := audioNativeCall(v.OnRefill, p); result != 0 {
			v.Available, v.Remaining, v.Cursor = 0, 0, nil
			return int32(result)
		}
	} else {
		if v.Chunk != nil {
			v.Chunk = (*AudioChunkNative)(unsafe.Pointer(v.Chunk.Link.next()))
			if v.Chunk != nil {
				v.Cursor, v.Available, v.Remaining = v.Chunk.Data, v.Chunk.Size, v.Chunk.Size
				return 0
			}
		}
		v.Available = 0
	}
	return 0
}

func sub_4BD940Native(p unsafe.Pointer) int32 {
	v := (*AudioVoiceNative)(p)
	var buffer *AudioBufferNative
	if v.Repeat != 0 {
		if v.Repeat != -1 {
			v.Repeat--
		}
		buffer = v.Buffer
	}
	sub_4BDB90Native(p, unsafe.Pointer(buffer))
	audioNativeVoid(v.OnRestart, p)
	if v.Buffer != nil {
		audioNativeVoid(v.Methods.Restart, p)
	}
	return 0
}

func sub_4BD9B0Native(p unsafe.Pointer) int32 {
	v := (*AudioVoiceNative)(p)
	v.Buffer = nil
	v.Flags &^= 5
	v.Repeat = 0
	audioSourceDependency("timer_init", v)
	v.Group.Init()
	return int32(audioNativeCall(v.OnEnd, p))
}

func sub_4BDA60Native(p unsafe.Pointer) {
	sub_4BDA80Native(p)
	unlinkAudioVoice_486E90(p)
	sub_4BD7A0Native(p)
}

func sub_4BDA80Native(p unsafe.Pointer) int32 {
	v := (*AudioVoiceNative)(p)
	if v.Flags&5 != 0 {
		audioNativeVoid(v.Methods.Stop, p)
	}
	result := audioNativeCall(v.OnStop, p)
	v.Buffer = nil
	return int32(result)
}

func sub_4BDB20Native(p unsafe.Pointer) unsafe.Pointer {
	(*AudioVoiceNative)(p).Flags |= 0x10
	return p
}

func sub_4BDB30Native(p unsafe.Pointer) unsafe.Pointer {
	(*AudioVoiceNative)(p).Flags &^= 0x10
	return p
}

func sub_4BDB40Native(p unsafe.Pointer) int32 {
	v := (*AudioVoiceNative)(p)
	if v.Flags&5 != 0 {
		return -2146500608
	}
	if v.Buffer == nil {
		return -2147024896
	}
	audioSourceDependency("timer_update", v)
	v.Group.Update()
	audioSourceDependency("mix", v)
	sub_4BD840Native(p)
	result := audioNativeCall(v.Methods.Play, p)
	if result == 0 {
		v.Flags |= 1
	}
	return int32(result)
}

func sub_4BDB90Native(p, data unsafe.Pointer) {
	v, b := (*AudioVoiceNative)(p), (*AudioBufferNative)(data)
	v.Buffer = b
	if b != nil {
		v.Chunk = (*AudioChunkNative)(unsafe.Pointer(b.Chunks.first()))
		if v.Chunk != nil {
			v.Cursor, v.Available, v.Remaining = v.Chunk.Data, v.Chunk.Size, v.Chunk.Size
			b.Data = nil
		} else {
			v.Cursor, v.Available, v.Remaining = b.Data, b.Size, b.Size
		}
	}
}

func sub_4BDC00Native(p unsafe.Pointer) unsafe.Pointer {
	// This helper receives the adjacent priority/flags/repeat scalar triplet.
	v := unsafe.Slice((*uint32)(p), 3)
	v[1], v[2] = 0, 0
	return p
}
