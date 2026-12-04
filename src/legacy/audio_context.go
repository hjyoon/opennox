package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/timer"
)

var audioGlobalOwner *audioGlobalNative

func releasePlaybackAudioContext_431270() {
	if context := audioPointers.playbackContext_6991F4; context != nil {
		destroyAudioContext_487680(context)
		audioPointers.playbackContext_6991F4 = nil
	}
}

func stopPlaybackAudioVoices_431290() {
	if context := audioPointers.playbackContext_6991F4; context != nil {
		stopAudioVoicesByKind_487970(context, -1)
	}
}

func audioNativeGlobal() *audioGlobalNative {
	if audioGlobalOwner == nil {
		audioGlobalOwner = (*audioGlobalNative)(audioNativeAlloc(unsafe.Sizeof(audioGlobalNative{})))
		audioGlobalOwner.Devices.init()
		audioGlobalOwner.Contexts.init()
	}
	return audioGlobalOwner
}

func audioNativeMasterGroup() *timer.TimerGroup {
	g := audioNativeGlobal()
	if g.GroupInitialized == 0 {
		g.Group.Init()
		g.GroupInitialized = 1
	}
	return &g.Group
}

// The blob's old 128-byte DWORD/list record is no longer a native owner.
// Reconnect its external global after each blob initialization.
func initAudioNativeGlobal() {
	audioPointers.audioRuntimeState_5ACE08 = unsafe.Pointer(audioNativeGlobal())
}

func AudioInitNative() {
	g := audioNativeGlobal()
	g.Devices.init()
	g.Contexts.init()
	g.Busy = 0
	g.Group.Init()
	g.GroupInitialized = 1
	initAudioNativeGlobal()
}

func AudioServeNative() {
	g := audioNativeGlobal()
	if g.Busy != 0 {
		return
	}
	for n := g.Contexts.first(); n != nil; {
		next := n.next()
		ctx := (*AudioContextNative)(unsafe.Pointer(n))
		if ctx.Kind&2 == 0 {
			audioNativeCall(ctx.Update, unsafe.Pointer(ctx))
		}
		n = next
	}
}

func audioBusyEnd(busy *int32) int32 {
	*busy--
	result := *busy
	if result < 0 {
		*busy = 0
	}
	return result
}

func linkAudioVoice_486E30(contextPtr, voicePtr unsafe.Pointer) int32 {
	ctx, voice := (*AudioContextNative)(contextPtr), (*AudioVoiceNative)(voicePtr)
	voice.Context = ctx
	ctx.Count++
	ctx.Busy++
	ctx.Voices.append(&voice.Link)
	return int32(audioBusyEnd(&ctx.Busy))
}

func unlinkAudioVoice_486E90(voicePtr unsafe.Pointer) int32 {
	voice := (*AudioVoiceNative)(voicePtr)
	ctx := voice.Context
	voice.Link.remove()
	ctx.Count--
	ctx.Busy++
	voice.Link.remove()
	return int32(audioBusyEnd(&ctx.Busy))
}

func registerAudioDevice_486FA0(classPtr unsafe.Pointer) unsafe.Pointer {
	device := createAudioDevice_486FE0(classPtr)
	if device != nil {
		class := (*AudioClassNative)(classPtr)
		class.State |= 1
		linkAudioDevice_487050(device)
		if class.Flags&2 != 0 {
			*memmap.PtrUint32(0x5D4594, 1193332) = 1
		}
	}
	return device
}

func createAudioDevice_486FE0(classPtr unsafe.Pointer) unsafe.Pointer {
	device := (*AudioDeviceNative)(audioNativeAlloc(unsafe.Sizeof(AudioDeviceNative{})))
	if device == nil {
		return nil
	}
	device.Link.init()
	device.Class = (*AudioClassNative)(classPtr)
	if audioNativeCall(device.Class.Create, unsafe.Pointer(device)) == 0 {
		return unsafe.Pointer(device)
	}
	freeAudioDevice_487030(unsafe.Pointer(device))
	return nil
}

func freeAudioDevice_487030(devicePtr unsafe.Pointer) {
	device := (*AudioDeviceNative)(devicePtr)
	audioNativeVoid(device.Class.Destroy, devicePtr)
	device.Class.State &^= 1
	audioNativeFree(devicePtr)
}

func linkAudioDevice_487050(device unsafe.Pointer) {
	audioNativeGlobal().Devices.append(&(*AudioDeviceNative)(device).Link)
}

func destroyAudioDevice_487070(device unsafe.Pointer) {
	unlinkAudioDevice_487090(device)
	freeAudioDevice_487030(device)
	*memmap.PtrUint32(0x5D4594, 1193332) = 0
}

func unlinkAudioDevice_487090(device unsafe.Pointer) { (*AudioDeviceNative)(device).Link.remove() }

func destroyAllAudioDevices_4870A0() {
	for n := audioNativeGlobal().Devices.first(); n != nil; {
		next := n.next()
		destroyAudioDevice_487070(unsafe.Pointer(n))
		n = next
	}
}

func firstAudioDevice_4870E0(cursor unsafe.Pointer) unsafe.Pointer {
	firstDevice := audioNativeGlobal().Devices.first()
	*(*unsafe.Pointer)(cursor) = unsafe.Pointer(firstDevice)
	return unsafe.Pointer(firstDevice)
}

func nextAudioDevice_487100(cursor unsafe.Pointer) unsafe.Pointer {
	device := (*unsafe.Pointer)(cursor)
	if *device != nil {
		*device = unsafe.Pointer((*AudioDeviceNative)(*device).Link.next())
	}
	return *device
}

func acquireAudioContext_487150(contextIndex int32, format unsafe.Pointer) unsafe.Pointer {
	requestedIndex := int32(contextIndex)
	if requestedIndex == -1 {
		requestedIndex = 0
	}
	if requestedIndex < 0 {
		return nil
	}
	var device unsafe.Pointer
	var slot int32
	resolveAudioContextSlot_487360(int32(requestedIndex), unsafe.Pointer(&device), (*int32)(unsafe.Pointer(&slot)))
	if device == nil {
		return nil
	}
	audioDevice := (*AudioDeviceNative)(device)
	if slot < 0 || slot >= int32(len(audioDevice.Contexts)) {
		return nil
	}
	ctx := audioDevice.Contexts[slot]
	if ctx == nil {
		ctx = (*AudioContextNative)(createAudioDeviceContext_4871C0(device, int32(slot), format))
		if ctx == nil {
			return nil
		}
		ctx.Priority = requestedIndex
		linkAudioContext_487310(unsafe.Pointer(ctx))
	}
	ctx.Users++
	return unsafe.Pointer(ctx)
}

func createAudioDeviceContext_4871C0(devicePtr unsafe.Pointer, slot int32, format unsafe.Pointer) unsafe.Pointer {
	device := (*AudioDeviceNative)(devicePtr)
	// Native arrays have sixteen slots, matching the original devicePtr owner.
	if slot < 0 || slot >= int32(len(device.Contexts)) {
		return nil
	}
	ctx := (*AudioContextNative)(audioNativeAlloc(unsafe.Sizeof(AudioContextNative{})))
	if ctx == nil {
		return nil
	}
	ctx.Link.init()
	ctx.Index, ctx.Device = int32(slot), device
	device.Count++
	device.Contexts[slot] = ctx
	ctx.Methods = device.Class.Methods
	ctx.Voices.init()
	ctx.Group.Init()
	ctx.Interval = 33
	ctx.Update = audioCallbackIdentities[3]
	if format != nil {
		setAudioContextFormat_487590(unsafe.Pointer(ctx), format)
	}
	if audioNativeCall(device.Class.ContextCreate, unsafe.Pointer(ctx)) == 0 {
		return unsafe.Pointer(ctx)
	}
	freeAudioDeviceContext_4872C0(unsafe.Pointer(ctx))
	return nil
}

func freeAudioDeviceContext_4872C0(contextPtr unsafe.Pointer) {
	ctx := (*AudioContextNative)(contextPtr)
	destroyAudioVoicesByKind_487910(contextPtr, -1)
	device := ctx.Device
	audioNativeVoid(device.Class.ContextDestroy, contextPtr)
	device.Contexts[ctx.Index] = nil
	device.Count--
	if int32(device.Count) < 0 {
		device.Count = 0
	}
	audioNativeFree(contextPtr)
}

func linkAudioContext_487310(context unsafe.Pointer) int32 {
	g := audioNativeGlobal()
	g.Busy++
	g.Contexts.append(&(*AudioContextNative)(context).Link)
	return int32(audioBusyEnd(&g.Busy))
}

func resolveAudioContextSlot_487360(contextIndex int32, deviceOut unsafe.Pointer, slotOut *int32) unsafe.Pointer {
	remaining := int32(contextIndex)
	node := audioNativeGlobal().Devices.first()
	for node != nil {
		device := (*AudioDeviceNative)(unsafe.Pointer(node))
		if remaining < int32(device.Limit) {
			break
		}
		remaining -= int32(device.Limit)
		node = node.next()
	}
	*(*unsafe.Pointer)(deviceOut) = unsafe.Pointer(node)
	if node != nil {
		*slotOut = int32(remaining)
		return unsafe.Pointer(slotOut)
	}
	*slotOut = -1
	return nil
}

func refreshAudioContext_4873C0(contextPtr unsafe.Pointer) int32 {
	ctx := (*AudioContextNative)(contextPtr)
	if ctx.Busy != 0 {
		return -2146304000
	}
	now := PlatformTicks()
	delta := now - ctx.Last
	if delta < ctx.Interval {
		return 0
	}
	ctx.Delta = delta
	if ctx.Peak > 10*ctx.Interval {
		ctx.Peak = 0
	}
	if delta > ctx.Peak {
		ctx.Peak = delta
	}
	ctx.Group.Update()
	if ctx.Master != nil {
		ctx.Master.Update()
	}
	updated := ctx.Master != nil && ctx.Master.IsUpdated() || ctx.Group.IsUpdated()
	ctx.Last = now
	for node := ctx.Voices.first(); node != nil; {
		next := node.next()
		voice := (*AudioVoiceNative)(unsafe.Pointer(node))
		if voice.Flags&audioVoicePlaying != 0 && voice.Buffer != nil {
			voice.Group.Update()
			if updated || voice.Group.IsUpdated() || voice.Master != nil && voice.Master.IsUpdated() || voice.OwnerMixTimers != nil && voice.OwnerMixTimers.IsUpdated() {
				mixAudioVoiceTimers_4BD840(unsafe.Pointer(voice))
				audioNativeVoid(voice.Methods.Refresh, unsafe.Pointer(voice))
			}
		}
		node = next
	}
	if ctx.Master != nil {
		ctx.Master.ClearUpdated()
	}
	ctx.Group.ClearUpdated()
	return 0
}

func setAudioContextFormat_487590(context unsafe.Pointer, format unsafe.Pointer) unsafe.Pointer {
	(*AudioContextNative)(context).PlaybackFormat = *(*[7]uint32)(unsafe.Pointer(format))
	return context
}

func firstAudioContext_4875B0(cursor unsafe.Pointer) unsafe.Pointer {
	firstContext := audioNativeGlobal().Contexts.first()
	*(*unsafe.Pointer)(cursor) = unsafe.Pointer(firstContext)
	return unsafe.Pointer(firstContext)
}

func nextAudioContext_4875D0(cursor unsafe.Pointer) unsafe.Pointer {
	ctx := (*unsafe.Pointer)(cursor)
	if *ctx != nil {
		*ctx = unsafe.Pointer((*AudioContextNative)(*ctx).Link.next())
	}
	return *ctx
}

func destroyAllAudioContexts_4875F0() int32 {
	g := audioNativeGlobal()
	g.Busy++
	for n := g.Contexts.first(); n != nil; {
		next := n.next()
		destroyAudioContext_487680(unsafe.Pointer(n))
		n = next
	}
	return int32(audioBusyEnd(&g.Busy))
}

func destroyAudioContext_487680(context unsafe.Pointer) {
	unlinkAudioContext_4876A0(context)
	freeAudioDeviceContext_4872C0(context)
}

func unlinkAudioContext_4876A0(context unsafe.Pointer) unsafe.Pointer {
	g := audioNativeGlobal()
	g.Busy++
	(*AudioContextNative)(context).Link.remove()
	audioBusyEnd(&g.Busy)
	// The historical mixed pointer/status return is ignored by every caller.
	return nil
}

func createAudioContextVoice_487750(contextPtr unsafe.Pointer) unsafe.Pointer {
	ctx := (*AudioContextNative)(contextPtr)
	if ctx.Count >= ctx.Limit {
		return nil
	}
	voice := allocateAudioVoice_4BD720(contextPtr)
	if voice != nil {
		linkAudioVoice_486E30(contextPtr, voice)
	}
	return voice
}

func allocateAudioContextVoices_487790(context unsafe.Pointer, count int32) int32 {
	var created int32
	if createAudioContextVoice_487750(context) != nil {
		created++
		for left := int32(count) - 1; left != 0 && createAudioContextVoice_487750(context) != nil; left-- {
			created++
		}
	}
	return int32(created)
}

func firstAudioVoice_4877D0(context, cursor unsafe.Pointer) unsafe.Pointer {
	firstVoice := (*AudioContextNative)(context).Voices.first()
	*(*unsafe.Pointer)(cursor) = unsafe.Pointer(firstVoice)
	return unsafe.Pointer(firstVoice)
}

func nextAudioVoice_4877F0(cursor unsafe.Pointer) unsafe.Pointer {
	voice := (*unsafe.Pointer)(cursor)
	if *voice != nil {
		*voice = unsafe.Pointer((*AudioVoiceNative)(*voice).Link.next())
	}
	return *voice
}

func selectAudioVoice_487810(context unsafe.Pointer, kind int32) unsafe.Pointer {
	if kind == -1 {
		kind = 1
	}
	selectedGain := uint32(0xffffffff)
	activePriority, idlePriority := int32(127), int32(127)
	var active, idle *AudioVoiceNative
	for node := (*AudioContextNative)(context).Voices.first(); node != nil; node = node.next() {
		voice := (*AudioVoiceNative)(unsafe.Pointer(node))
		if voice.Kind != int32(kind) {
			continue
		}
		if voice.Flags&audioVoiceOccupiedMask == 0 {
			return unsafe.Pointer(voice)
		}
		if voice.Flags&audioVoicePlaying != 0 {
			gain := voice.Mixed.Timers[0].Current
			if voice.Priority < activePriority || voice.Priority == activePriority && gain < selectedGain && selectedGain-gain >= 0x666 {
				active, activePriority, selectedGain = voice, voice.Priority, gain
			}
		} else if voice.Priority < idlePriority {
			idle, idlePriority = voice, voice.Priority
		}
	}
	if idle != nil && idlePriority <= activePriority {
		return unsafe.Pointer(idle)
	}
	return unsafe.Pointer(active)
}

func destroyAudioVoicesByKind_487910(context unsafe.Pointer, kind int32) int32 {
	for node := (*AudioContextNative)(context).Voices.first(); node != nil; {
		next := node.next()
		voice := (*AudioVoiceNative)(unsafe.Pointer(node))
		if kind == -1 || voice.Kind == int32(kind) {
			destroyAudioVoice_4BDA60(unsafe.Pointer(voice))
		}
		node = next
	}
	return 0
}

func stopAudioVoicesByKind_487970(context unsafe.Pointer, kind int32) unsafe.Pointer {
	for node := (*AudioContextNative)(context).Voices.first(); node != nil; {
		next := node.next()
		voice := (*AudioVoiceNative)(unsafe.Pointer(node))
		if kind == -1 || voice.Kind == int32(kind) {
			stopAudioVoice_4BDA80(unsafe.Pointer(voice))
		}
		node = next
	}
	return nil // discarded historical callback/status residue
}

func initAudioBuffer_487C30(bufferPtr unsafe.Pointer) {
	buffer := (*AudioBufferNative)(bufferPtr)
	buffer.Data, buffer.Size, buffer.Format, buffer.Field24 = nil, 0, nil, 0
	buffer.Chunks.init()
}

func appendAudioChunk_487C50(bufferPtr, chunkPtr unsafe.Pointer) int32 {
	buffer, chunk := (*AudioBufferNative)(bufferPtr), (*AudioChunkNative)(chunkPtr)
	buffer.Chunks.append(&chunk.Link)
	buffer.Size += chunk.Size
	chunk.Buffer = buffer
	return int32(buffer.Size)
}

func firstAudioBufferChunk_487C80(buffer unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer((*AudioBufferNative)(buffer).Chunks.first())
}

func computeAudioFormatRate_487D00(formatPtr *uint32) int32 {
	format := (*[6]uint32)(unsafe.Pointer(formatPtr))
	byteRate := format[2] * format[3] * format[4]
	if format[1] == 1 {
		byteRate >>= 2
	}
	format[5] = byteRate
	return int32(byteRate)
}

func initAudioChunk_487D30(chunkPtr, data unsafe.Pointer, size int32) unsafe.Pointer {
	chunk := (*AudioChunkNative)(chunkPtr)
	chunk.Size, chunk.Data = uint32(size), (*byte)(data)
	chunk.Link.init()
	chunk.Buffer = nil
	return chunkPtr
}

func clearAudioChunkBuffer_487D60(chunk unsafe.Pointer) unsafe.Pointer {
	(*AudioChunkNative)(chunk).Buffer = nil
	return chunk
}
