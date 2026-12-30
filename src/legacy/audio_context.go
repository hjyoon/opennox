package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/timer"
)

const (
	audioContextSkipRefresh           = 2       // GAME.EXE 00486F11.
	audioClassRegistered              = 1       // Set at 00486FBC and cleared at 00487040.
	audioClassSetsAvailability        = 2       // GAME.EXE 00486FCC.
	audioDeviceAvailableOffset_6F7B08 = 1193332 // Set at 00486FD0 and cleared at 00487084.
	audioContextDefaultRefreshMillis  = 33      // GAME.EXE 00487229.
)

var (
	audioGlobalOwner            *audioGlobalNative
	activeAudioContextRefreshes []*AudioContextNative
)

// StopNativeAudioEffects stops Go mixer voices outside the original context.
var StopNativeAudioEffects func()

func releasePlaybackAudioContext_431270() {
	if context := audioPointers.playbackContext_6991F4; context != nil {
		destroyAudioContext_487680(context)
		audioPointers.playbackContext_6991F4 = nil
	}
}

func stopPlaybackAudioVoices_431290() {
	// GAME.EXE PE32 file offset 0x031290 stops all gameplay playback voices.
	if context := audioPointers.playbackContext_6991F4; context != nil {
		stopAudioVoicesByKind_487970(context, -1)
	}
	if StopNativeAudioEffects != nil {
		StopNativeAudioEffects()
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
	runtimeState := audioNativeGlobal()
	if runtimeState.GroupInitialized == 0 {
		runtimeState.Group.Init()
		runtimeState.GroupInitialized = 1
	}
	return &runtimeState.Group
}

// Reconnect the native owner for the GAME.EXE global at 005ACE08.
func initAudioNativeGlobal() {
	audioPointers.audioRuntimeState_5ACE08 = unsafe.Pointer(audioNativeGlobal())
}

func AudioInitNative() {
	runtimeState := audioNativeGlobal()
	runtimeState.Devices.init()
	runtimeState.Contexts.init()
	runtimeState.ContextListEditDepth = 0
	runtimeState.Group.Init()
	runtimeState.GroupInitialized = 1
	initAudioNativeGlobal()
}

func AudioServeNative() {
	runtimeState := audioNativeGlobal()
	if runtimeState.ContextListEditDepth != 0 {
		return
	}
	contextLink := runtimeState.Contexts.first()
	if contextLink == nil {
		return
	}
	cursor := len(activeAudioContextRefreshes)
	activeAudioContextRefreshes = append(activeAudioContextRefreshes, nil)
	defer func() {
		activeAudioContextRefreshes[cursor] = nil
		activeAudioContextRefreshes = activeAudioContextRefreshes[:cursor]
	}()
	// GAME.EXE 00486F21 follows the live context link after the callback.
	for ; contextLink != nil; contextLink = contextLink.next() {
		audioContext := (*AudioContextNative)(unsafe.Pointer(contextLink))
		if audioContext.ServiceFlags&audioContextSkipRefresh != 0 {
			continue
		}
		activeAudioContextRefreshes[cursor] = audioContext
		audioNativeCall(audioContext.RefreshCallback, unsafe.Pointer(audioContext))
		if activeAudioContextRefreshes[cursor] == nil {
			return
		}
	}
}

func finishAudioListEdit(editDepth *int32) int32 {
	*editDepth--
	result := *editDepth
	if result < 0 {
		*editDepth = 0
	}
	return result
}

func linkAudioVoice_486E30(contextPtr, voicePtr unsafe.Pointer) int32 {
	audioContext, voice := (*AudioContextNative)(contextPtr), (*AudioVoiceNative)(voicePtr)
	voice.Context = audioContext
	audioContext.VoiceCount++
	audioContext.VoiceListEditDepth++
	audioContext.Voices.append(&voice.Link)
	return int32(finishAudioListEdit(&audioContext.VoiceListEditDepth))
}

func unlinkAudioVoice_486E90(voicePtr unsafe.Pointer) int32 {
	voice := (*AudioVoiceNative)(voicePtr)
	audioContext := voice.Context
	voice.Link.remove()
	audioContext.VoiceCount--
	audioContext.VoiceListEditDepth++
	voice.Link.remove()
	return int32(finishAudioListEdit(&audioContext.VoiceListEditDepth))
}

func registerAudioDevice_486FA0(classPtr unsafe.Pointer) unsafe.Pointer {
	device := createAudioDevice_486FE0(classPtr)
	if device != nil {
		class := (*AudioClassNative)(classPtr)
		class.RegistrationFlags |= audioClassRegistered
		linkAudioDevice_487050(device)
		if class.Flags&audioClassSetsAvailability != 0 {
			*memmap.PtrUint32(0x5D4594, audioDeviceAvailableOffset_6F7B08) = 1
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
	device.Class.RegistrationFlags &^= audioClassRegistered
	audioNativeFree(devicePtr)
}

func linkAudioDevice_487050(device unsafe.Pointer) {
	audioNativeGlobal().Devices.append(&(*AudioDeviceNative)(device).Link)
}

func destroyAudioDevice_487070(device unsafe.Pointer) {
	unlinkAudioDevice_487090(device)
	freeAudioDevice_487030(device)
	*memmap.PtrUint32(0x5D4594, audioDeviceAvailableOffset_6F7B08) = 0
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
	var deviceSlot int32
	resolveAudioContextSlot_487360(int32(requestedIndex), unsafe.Pointer(&device), (*int32)(unsafe.Pointer(&deviceSlot)))
	if device == nil {
		return nil
	}
	audioDevice := (*AudioDeviceNative)(device)
	if deviceSlot < 0 || deviceSlot >= int32(len(audioDevice.Contexts)) {
		return nil
	}
	audioContext := audioDevice.Contexts[deviceSlot]
	if audioContext == nil {
		audioContext = (*AudioContextNative)(createAudioDeviceContext_4871C0(device, int32(deviceSlot), format))
		if audioContext == nil {
			return nil
		}
		audioContext.GlobalIndex = requestedIndex
		linkAudioContext_487310(unsafe.Pointer(audioContext))
	}
	audioContext.AcquireCount++
	return unsafe.Pointer(audioContext)
}

func createAudioDeviceContext_4871C0(devicePtr unsafe.Pointer, deviceSlot int32, format unsafe.Pointer) unsafe.Pointer {
	device := (*AudioDeviceNative)(devicePtr)
	// The device's PE32 context table holds sixteen slots at +0x18.
	if deviceSlot < 0 || deviceSlot >= int32(len(device.Contexts)) {
		return nil
	}
	audioContext := (*AudioContextNative)(audioNativeAlloc(unsafe.Sizeof(AudioContextNative{})))
	if audioContext == nil {
		return nil
	}
	audioContext.Link.init()
	audioContext.DeviceSlot, audioContext.Device = int32(deviceSlot), device
	device.ContextCount++
	device.Contexts[deviceSlot] = audioContext
	audioContext.Methods = device.Class.Methods
	audioContext.Voices.init()
	audioContext.MixTimers.Init()
	audioContext.RefreshIntervalMillis = audioContextDefaultRefreshMillis
	audioContext.RefreshCallback = audioCallbackIdentities[3]
	if format != nil {
		setAudioContextFormat_487590(unsafe.Pointer(audioContext), format)
	}
	if audioNativeCall(device.Class.ContextCreate, unsafe.Pointer(audioContext)) == 0 {
		return unsafe.Pointer(audioContext)
	}
	freeAudioDeviceContext_4872C0(unsafe.Pointer(audioContext))
	return nil
}

func freeAudioDeviceContext_4872C0(contextPtr unsafe.Pointer) {
	audioContext := (*AudioContextNative)(contextPtr)
	destroyAudioVoicesByKind_487910(contextPtr, -1)
	device := audioContext.Device
	audioNativeVoid(device.Class.ContextDestroy, contextPtr)
	device.Contexts[audioContext.DeviceSlot] = nil
	device.ContextCount--
	if int32(device.ContextCount) < 0 {
		device.ContextCount = 0
	}
	// A refresh can release a context before returning. Invalidate all
	// active cursors for that allocation before another context can reuse it.
	for i, refreshing := range activeAudioContextRefreshes {
		if refreshing == audioContext {
			activeAudioContextRefreshes[i] = nil
		}
	}
	audioNativeFree(contextPtr)
}

func linkAudioContext_487310(context unsafe.Pointer) int32 {
	runtimeState := audioNativeGlobal()
	runtimeState.ContextListEditDepth++
	runtimeState.Contexts.append(&(*AudioContextNative)(context).Link)
	return int32(finishAudioListEdit(&runtimeState.ContextListEditDepth))
}

func resolveAudioContextSlot_487360(contextIndex int32, deviceOut unsafe.Pointer, slotOut *int32) unsafe.Pointer {
	indexWithinDevice := int32(contextIndex)
	node := audioNativeGlobal().Devices.first()
	for node != nil {
		device := (*AudioDeviceNative)(unsafe.Pointer(node))
		if indexWithinDevice < int32(device.ContextLimit) {
			break
		}
		indexWithinDevice -= int32(device.ContextLimit)
		node = node.next()
	}
	*(*unsafe.Pointer)(deviceOut) = unsafe.Pointer(node)
	if node != nil {
		*slotOut = int32(indexWithinDevice)
		return unsafe.Pointer(slotOut)
	}
	*slotOut = -1
	return nil
}

func refreshAudioContext_4873C0(contextPtr unsafe.Pointer) int32 {
	audioContext := (*AudioContextNative)(contextPtr)
	if audioContext.VoiceListEditDepth != 0 {
		return -2146304000
	}
	nowMillis := PlatformTicks()
	elapsedMillis := nowMillis - audioContext.LastRefreshMillis
	if elapsedMillis < audioContext.RefreshIntervalMillis {
		return 0
	}
	audioContext.LastRefreshDeltaMillis = elapsedMillis
	if audioContext.PeakRefreshDeltaMillis > 10*audioContext.RefreshIntervalMillis {
		audioContext.PeakRefreshDeltaMillis = 0
	}
	if elapsedMillis > audioContext.PeakRefreshDeltaMillis {
		audioContext.PeakRefreshDeltaMillis = elapsedMillis
	}
	audioContext.MixTimers.Update()
	if audioContext.Master != nil {
		audioContext.Master.Update()
	}
	mixTimersUpdated := audioContext.Master != nil && audioContext.Master.IsUpdated() || audioContext.MixTimers.IsUpdated()
	audioContext.LastRefreshMillis = nowMillis
	for node := audioContext.Voices.first(); node != nil; {
		// Unlike the context service loop, GAME.EXE 004874E3 saves the
		// next voice before applying this voice's mix.
		next := node.next()
		voice := (*AudioVoiceNative)(unsafe.Pointer(node))
		if voice.Flags&audioVoicePlaying != 0 && voice.Buffer != nil {
			voice.Group.Update()
			if mixTimersUpdated || voice.Group.IsUpdated() || voice.Master != nil && voice.Master.IsUpdated() || voice.OwnerMixTimers != nil && voice.OwnerMixTimers.IsUpdated() {
				mixAudioVoiceTimers_4BD840(unsafe.Pointer(voice))
				audioNativeVoid(voice.Methods.Refresh, unsafe.Pointer(voice))
			}
		}
		node = next
	}
	if audioContext.Master != nil {
		audioContext.Master.ClearUpdated()
	}
	audioContext.MixTimers.ClearUpdated()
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
	audioContext := (*unsafe.Pointer)(cursor)
	if *audioContext != nil {
		*audioContext = unsafe.Pointer((*AudioContextNative)(*audioContext).Link.next())
	}
	return *audioContext
}

func destroyAllAudioContexts_4875F0() int32 {
	runtimeState := audioNativeGlobal()
	runtimeState.ContextListEditDepth++
	for n := runtimeState.Contexts.first(); n != nil; {
		next := n.next()
		destroyAudioContext_487680(unsafe.Pointer(n))
		n = next
	}
	return int32(finishAudioListEdit(&runtimeState.ContextListEditDepth))
}

func destroyAudioContext_487680(context unsafe.Pointer) {
	unlinkAudioContext_4876A0(context)
	freeAudioDeviceContext_4872C0(context)
}

func unlinkAudioContext_4876A0(context unsafe.Pointer) unsafe.Pointer {
	runtimeState := audioNativeGlobal()
	runtimeState.ContextListEditDepth++
	(*AudioContextNative)(context).Link.remove()
	finishAudioListEdit(&runtimeState.ContextListEditDepth)
	// The historical mixed pointer/status return is ignored by every caller.
	return nil
}

func createAudioContextVoice_487750(contextPtr unsafe.Pointer) unsafe.Pointer {
	audioContext := (*AudioContextNative)(contextPtr)
	if audioContext.VoiceCount >= audioContext.VoiceLimit {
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
	selected, _ := SelectAudioVoice_487810(func(visit func(*AudioVoiceNative, AudioVoiceCandidate) bool) {
		for node := (*AudioContextNative)(context).Voices.first(); node != nil; node = node.next() {
			voice := (*AudioVoiceNative)(unsafe.Pointer(node))
			if voice.Kind == kind && !visit(voice, audioVoiceCandidate487810(voice.Flags, voice.Priority, voice.Mixed.Timers[0].Current)) {
				return
			}
		}
	})
	return unsafe.Pointer(selected)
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
	buffer.Data, buffer.Size, buffer.Format, buffer.Reserved18 = nil, 0, nil, 0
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
	byteRate := format[AudioFormatSampleRateWord] * format[AudioFormatChannelsWord] * format[AudioFormatBytesPerSampleWord]
	if format[AudioFormatEncodingWord] == audioEncodingQuarterRate_487D12 {
		// GAME.EXE 00487D1A uses an arithmetic shift on the wrapped product.
		byteRate = uint32(int32(byteRate) >> 2)
	}
	format[AudioFormatBytesPerSecondWord] = byteRate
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
