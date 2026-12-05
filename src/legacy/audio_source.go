package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	audioVoicePlaying      = 1                                         // 004BDB86 marks a started voice.
	audioVoicePaused       = 4                                         // 004BDAE3 marks a paused voice.
	audioVoiceReserved     = 0x10                                      // 004525F6 reserves a voice for an effect.
	audioVoiceActiveMask   = audioVoicePlaying | audioVoicePaused      // 004BDA85 accepts playing and paused voices.
	audioVoiceOccupiedMask = audioVoiceActiveMask | audioVoiceReserved // 00487810 looks for a voice with all three bits clear.
)

// Synchronous fixtures can supply their own allocation and release services.
var audioNativeAllocationService func(uintptr) unsafe.Pointer
var audioNativeReleaseService func(unsafe.Pointer)

func audioNativeAlloc(size uintptr) unsafe.Pointer {
	if audioNativeAllocationService != nil {
		return audioNativeAllocationService(size)
	}
	ptr, _ := alloc.Calloc(1, max(size, 1))
	return ptr
}
func audioNativeFree(address unsafe.Pointer) {
	if address == nil {
		return
	}
	if audioNativeReleaseService != nil {
		audioNativeReleaseService(address)
	} else {
		alloc.FreeWithCRT(address)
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

func audioSourceDependency(name string, voice *AudioVoiceNative) {
	if svc := audioSourceTestServices; svc != nil && svc.Dependency != nil {
		svc.Dependency(name, voice)
	}
}

func audioSourceEnd(sample *AudioSample) {
	if sample.EndNotified == 0 {
		voice := (*AudioVoiceNative)(sample.OwnerVoice)
		audioNativeCall(voice.Finish, unsafe.Pointer(voice))
		// GAME.EXE 0043EDD4 sets EndNotified after the finish callback returns.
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
				available := voice.AvailableBytes
				if available == 0 {
					audioNativeCall(voice.Refill, unsafe.Pointer(voice))
					available = voice.AvailableBytes
					if available == 0 {
						audioNativeCall(voice.Restart, unsafe.Pointer(voice))
						available = voice.AvailableBytes
						if available == 0 {
							sample.SourceExhausted = 1
							break
						}
					}
				}
				if bufferSize == 0 {
					bufferData = voice.ReadCursor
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
							copy(unsafe.Slice(destination, int(available)), unsafe.Slice(voice.ReadCursor, int(available)))
						} else if pendingSize == 0 {
							pendingData, pendingDestination, pendingSize = voice.ReadCursor, destination, available
						} else {
							copy(unsafe.Slice(destination, int(available)), unsafe.Slice(voice.ReadCursor, int(available)))
						}
						destination = (*byte)(unsafe.Add(unsafe.Pointer(destination), uintptr(available)))
					}
				}
				// A full first source uses all available bytes, even above 0x4000.
				// Only concatenated/deferred copies are bounded to the scratch size.
				voice.AvailableBytes -= available
				voice.RemainingBytes -= available
				voice.ReadCursor = (*byte)(unsafe.Add(unsafe.Pointer(voice.ReadCursor), uintptr(available)))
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

func allocateAudioVoice_4BD720(contextPtr unsafe.Pointer) unsafe.Pointer {
	context := (*AudioContextNative)(contextPtr)
	voice := (*AudioVoiceNative)(audioNativeAlloc(unsafe.Sizeof(AudioVoiceNative{})))
	if voice == nil {
		return nil
	}
	voice.Link.init()
	voice.Mixed.Init()
	resetAudioVoice_4BD7C0(unsafe.Pointer(voice))
	voice.Context, voice.Methods = context, context.Methods
	if audioNativeCall(voice.Methods.Create, unsafe.Pointer(voice)) == 0 {
		return unsafe.Pointer(voice)
	}
	freeAudioVoice_4BD7A0(unsafe.Pointer(voice))
	return nil
}

func freeAudioVoice_4BD7A0(voicePtr unsafe.Pointer) {
	voice := (*AudioVoiceNative)(voicePtr)
	audioNativeVoid(voice.Methods.Destroy, voicePtr)
	audioNativeFree(voicePtr)
}

func resetAudioVoice_4BD7C0(voicePtr unsafe.Pointer) unsafe.Pointer {
	voice := (*AudioVoiceNative)(voicePtr)
	// Native callback slots can be initialized before their previous bytes
	// hold valid pointers. Store the code addresses without a GC barrier.
	*(*uintptr)(unsafe.Pointer(&voice.Refill)) = uintptr(audioCallbackIdentities[0])
	*(*uintptr)(unsafe.Pointer(&voice.Restart)) = uintptr(audioCallbackIdentities[1])
	*(*uintptr)(unsafe.Pointer(&voice.Finish)) = uintptr(audioCallbackIdentities[2])
	voice.OnRefill, voice.OnRestart, voice.OnEnd, voice.UserData = nil, nil, nil, nil
	voice.Kind = 1
	voice.Flags, voice.RepeatsRemaining, voice.Priority = 0, 0, 0
	voice.Master = audioNativeMasterGroup()
	voice.OwnerMixTimers = nil
	voice.Group.Init()
	voice.Buffer = nil
	return unsafe.Pointer(&voice.Group)
}

func mixAudioVoiceTimers_4BD840(voicePtr unsafe.Pointer) {
	voice := (*AudioVoiceNative)(voicePtr)
	voice.Mixed.Init()
	voice.Mixed.Mix(&voice.Group)
	voice.Group.ClearUpdated()
	if voice.OwnerMixTimers != nil {
		voice.Mixed.Mix(voice.OwnerMixTimers)
		voice.OwnerMixTimers.ClearUpdated()
	}
	if voice.Master != nil {
		voice.Mixed.Mix(voice.Master)
	}
	voice.Mixed.Mix(&voice.Context.Group)
	if voice.Context.Master != nil {
		voice.Mixed.Mix(voice.Context.Master)
	}
}

func refillAudioVoice_4BD8C0(voicePtr unsafe.Pointer) int32 {
	voice := (*AudioVoiceNative)(voicePtr)
	if voice.OnRefill != nil {
		if result := audioNativeCall(voice.OnRefill, voicePtr); result != 0 {
			voice.AvailableBytes, voice.RemainingBytes, voice.ReadCursor = 0, 0, nil
			return int32(result)
		}
	} else {
		if voice.Chunk != nil {
			voice.Chunk = (*AudioChunkNative)(unsafe.Pointer(voice.Chunk.Link.next()))
			if voice.Chunk != nil {
				voice.ReadCursor, voice.AvailableBytes, voice.RemainingBytes = voice.Chunk.Data, voice.Chunk.Size, voice.Chunk.Size
				return 0
			}
		}
		voice.AvailableBytes = 0
	}
	return 0
}

func restartAudioVoice_4BD940(voicePtr unsafe.Pointer) int32 {
	voice := (*AudioVoiceNative)(voicePtr)
	var buffer *AudioBufferNative
	if voice.RepeatsRemaining != 0 {
		if voice.RepeatsRemaining != -1 {
			voice.RepeatsRemaining--
		}
		buffer = voice.Buffer
	}
	attachAudioVoiceBuffer_4BDB90(voicePtr, unsafe.Pointer(buffer))
	audioNativeVoid(voice.OnRestart, voicePtr)
	if voice.Buffer != nil {
		audioNativeVoid(voice.Methods.Restart, voicePtr)
	}
	return 0
}

func finishAudioVoice_4BD9B0(voicePtr unsafe.Pointer) int32 {
	voice := (*AudioVoiceNative)(voicePtr)
	voice.Buffer = nil
	voice.Flags &^= audioVoiceActiveMask
	voice.RepeatsRemaining = 0
	audioSourceDependency("timer_init", voice)
	voice.Group.Init()
	return int32(audioNativeCall(voice.OnEnd, voicePtr))
}

func destroyAudioVoice_4BDA60(voicePtr unsafe.Pointer) {
	stopAudioVoice_4BDA80(voicePtr)
	unlinkAudioVoice_486E90(voicePtr)
	freeAudioVoice_4BD7A0(voicePtr)
}

func stopAudioVoice_4BDA80(voicePtr unsafe.Pointer) int32 {
	voice := (*AudioVoiceNative)(voicePtr)
	if voice.Flags&audioVoiceActiveMask != 0 {
		audioNativeVoid(voice.Methods.Stop, voicePtr)
	}
	result := audioNativeCall(voice.OnStop, voicePtr)
	voice.Buffer = nil
	return int32(result)
}

func reserveAudioVoice_4BDB20(voicePtr unsafe.Pointer) unsafe.Pointer {
	(*AudioVoiceNative)(voicePtr).Flags |= audioVoiceReserved
	return voicePtr
}

func releaseAudioVoiceReservation_4BDB30(voicePtr unsafe.Pointer) unsafe.Pointer {
	(*AudioVoiceNative)(voicePtr).Flags &^= audioVoiceReserved
	return voicePtr
}

func playAudioVoice_4BDB40(voicePtr unsafe.Pointer) int32 {
	voice := (*AudioVoiceNative)(voicePtr)
	if voice.Flags&audioVoiceActiveMask != 0 {
		return -2146500608
	}
	if voice.Buffer == nil {
		return -2147024896
	}
	audioSourceDependency("timer_update", voice)
	voice.Group.Update()
	audioSourceDependency("mix", voice)
	mixAudioVoiceTimers_4BD840(voicePtr)
	result := audioNativeCall(voice.Methods.Play, voicePtr)
	if result == 0 {
		voice.Flags |= audioVoicePlaying
	}
	return int32(result)
}

func attachAudioVoiceBuffer_4BDB90(voicePtr, bufferPtr unsafe.Pointer) {
	voice, buffer := (*AudioVoiceNative)(voicePtr), (*AudioBufferNative)(bufferPtr)
	voice.Buffer = buffer
	if buffer != nil {
		voice.Chunk = (*AudioChunkNative)(unsafe.Pointer(buffer.Chunks.first()))
		if voice.Chunk != nil {
			voice.ReadCursor, voice.AvailableBytes, voice.RemainingBytes = voice.Chunk.Data, voice.Chunk.Size, voice.Chunk.Size
			buffer.Data = nil
		} else {
			voice.ReadCursor, voice.AvailableBytes, voice.RemainingBytes = buffer.Data, buffer.Size, buffer.Size
		}
	}
}

func resetAudioVoiceFlagsAndRepeat_4BDC00(priorityPtr unsafe.Pointer) unsafe.Pointer {
	// 004BD743 passes the address of the priority word at PE32 voice offset 0x78.
	playbackWords := unsafe.Slice((*uint32)(priorityPtr), 3)
	playbackWords[1], playbackWords[2] = 0, 0
	return priorityPtr
}
