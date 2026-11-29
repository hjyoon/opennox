package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/timer"
)

var audioGlobalOwner *audioGlobalNative

func sub_431270Native() {
	if p := audioPointers.audioPlaybackContext; p != nil {
		sub_487680Native(p)
		audioPointers.audioPlaybackContext = nil
	}
}

func sub_431290Native() {
	if p := audioPointers.audioPlaybackContext; p != nil {
		sub_487970Native(p, -1)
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
func initAudioNativeGlobal() { audioPointers.audioGlobal = unsafe.Pointer(audioNativeGlobal()) }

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

func sub_486E30Native(p, voice unsafe.Pointer) int32 {
	ctx, v := (*AudioContextNative)(p), (*AudioVoiceNative)(voice)
	v.Context = ctx
	ctx.Count++
	ctx.Busy++
	ctx.Voices.append(&v.Link)
	return int32(audioBusyEnd(&ctx.Busy))
}

func sub_486E90Native(p unsafe.Pointer) int32 {
	v := (*AudioVoiceNative)(p)
	ctx := v.Context
	v.Link.remove()
	ctx.Count--
	ctx.Busy++
	v.Link.remove()
	return int32(audioBusyEnd(&ctx.Busy))
}

func sub_486FA0Native(p unsafe.Pointer) unsafe.Pointer {
	result := sub_486FE0Native(p)
	if result != nil {
		class := (*AudioClassNative)(p)
		class.State |= 1
		sub_487050Native(result)
		if class.Flags&2 != 0 {
			*memmap.PtrUint32(0x5D4594, 1193332) = 1
		}
	}
	return result
}

func sub_486FE0Native(p unsafe.Pointer) unsafe.Pointer {
	d := (*AudioDeviceNative)(audioNativeAlloc(unsafe.Sizeof(AudioDeviceNative{})))
	if d == nil {
		return nil
	}
	d.Link.init()
	d.Class = (*AudioClassNative)(p)
	if audioNativeCall(d.Class.Create, unsafe.Pointer(d)) == 0 {
		return unsafe.Pointer(d)
	}
	sub_487030Native(unsafe.Pointer(d))
	return nil
}

func sub_487030Native(p unsafe.Pointer) {
	d := (*AudioDeviceNative)(p)
	audioNativeVoid(d.Class.Destroy, p)
	d.Class.State &^= 1
	audioNativeFree(p)
}

func sub_487050Native(p unsafe.Pointer) {
	audioNativeGlobal().Devices.append(&(*AudioDeviceNative)(p).Link)
}

func sub_487070Native(p unsafe.Pointer) {
	sub_487090Native(p)
	sub_487030Native(p)
	*memmap.PtrUint32(0x5D4594, 1193332) = 0
}

func sub_487090Native(p unsafe.Pointer) { (*AudioDeviceNative)(p).Link.remove() }

func sub_4870A0Native() {
	for n := audioNativeGlobal().Devices.first(); n != nil; {
		next := n.next()
		sub_487070Native(unsafe.Pointer(n))
		n = next
	}
}

func sub_4870E0Native(out unsafe.Pointer) unsafe.Pointer {
	n := audioNativeGlobal().Devices.first()
	*(*unsafe.Pointer)(out) = unsafe.Pointer(n)
	return unsafe.Pointer(n)
}

func sub_487100Native(out unsafe.Pointer) unsafe.Pointer {
	p := (*unsafe.Pointer)(out)
	if *p != nil {
		*p = unsafe.Pointer((*AudioDeviceNative)(*p).Link.next())
	}
	return *p
}

func sub_487150Native(index int32, format unsafe.Pointer) unsafe.Pointer {
	requested := int32(index)
	if requested == -1 {
		requested = 0
	}
	if requested < 0 {
		return nil
	}
	var device unsafe.Pointer
	var slot int32
	sub_487360Native(int32(requested), unsafe.Pointer(&device), (*int32)(unsafe.Pointer(&slot)))
	if device == nil {
		return nil
	}
	d := (*AudioDeviceNative)(device)
	if slot < 0 || slot >= int32(len(d.Contexts)) {
		return nil
	}
	v := d.Contexts[slot]
	if v == nil {
		v = (*AudioContextNative)(sub_4871C0Native(device, int32(slot), format))
		if v == nil {
			return nil
		}
		v.Priority = requested
		sub_487310Native(unsafe.Pointer(v))
	}
	v.Users++
	return unsafe.Pointer(v)
}

func sub_4871C0Native(device unsafe.Pointer, index int32, format unsafe.Pointer) unsafe.Pointer {
	d := (*AudioDeviceNative)(device)
	// Native arrays have sixteen slots, matching the original device owner.
	if index < 0 || index >= int32(len(d.Contexts)) {
		return nil
	}
	ctx := (*AudioContextNative)(audioNativeAlloc(unsafe.Sizeof(AudioContextNative{})))
	if ctx == nil {
		return nil
	}
	ctx.Link.init()
	ctx.Index, ctx.Device = int32(index), d
	d.Count++
	d.Contexts[index] = ctx
	ctx.Methods = d.Class.Methods
	ctx.Voices.init()
	ctx.Group.Init()
	ctx.Interval = 33
	ctx.Update = audioCallbackIdentities[3]
	if format != nil {
		sub_487590Native(unsafe.Pointer(ctx), format)
	}
	if audioNativeCall(d.Class.ContextCreate, unsafe.Pointer(ctx)) == 0 {
		return unsafe.Pointer(ctx)
	}
	sub_4872C0Native(unsafe.Pointer(ctx))
	return nil
}

func sub_4872C0Native(p unsafe.Pointer) {
	ctx := (*AudioContextNative)(p)
	sub_487910Native(p, -1)
	d := ctx.Device
	audioNativeVoid(d.Class.ContextDestroy, p)
	d.Contexts[ctx.Index] = nil
	d.Count--
	if int32(d.Count) < 0 {
		d.Count = 0
	}
	audioNativeFree(p)
}

func sub_487310Native(p unsafe.Pointer) int32 {
	g := audioNativeGlobal()
	g.Busy++
	g.Contexts.append(&(*AudioContextNative)(p).Link)
	return int32(audioBusyEnd(&g.Busy))
}

func sub_487360Native(index int32, device unsafe.Pointer, slot *int32) unsafe.Pointer {
	remaining := int32(index)
	n := audioNativeGlobal().Devices.first()
	for n != nil {
		d := (*AudioDeviceNative)(unsafe.Pointer(n))
		if remaining < int32(d.Limit) {
			break
		}
		remaining -= int32(d.Limit)
		n = n.next()
	}
	*(*unsafe.Pointer)(device) = unsafe.Pointer(n)
	if n != nil {
		*slot = int32(remaining)
		return unsafe.Pointer(slot)
	}
	*slot = -1
	return nil
}

func sub_4873C0Native(p unsafe.Pointer) int32 {
	ctx := (*AudioContextNative)(p)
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
	for n := ctx.Voices.first(); n != nil; {
		next := n.next()
		v := (*AudioVoiceNative)(unsafe.Pointer(n))
		if v.Flags&1 != 0 && v.Buffer != nil {
			v.Group.Update()
			if updated || v.Group.IsUpdated() || v.Master != nil && v.Master.IsUpdated() || v.OwnerGroup != nil && v.OwnerGroup.IsUpdated() {
				sub_4BD840Native(unsafe.Pointer(v))
				audioNativeVoid(v.Methods.Refresh, unsafe.Pointer(v))
			}
		}
		n = next
	}
	if ctx.Master != nil {
		ctx.Master.ClearUpdated()
	}
	ctx.Group.ClearUpdated()
	return 0
}

func sub_487590Native(p unsafe.Pointer, format unsafe.Pointer) unsafe.Pointer {
	(*AudioContextNative)(p).Format60 = *(*[7]uint32)(unsafe.Pointer(format))
	return p
}

func sub_4875B0Native(out unsafe.Pointer) unsafe.Pointer {
	n := audioNativeGlobal().Contexts.first()
	*(*unsafe.Pointer)(out) = unsafe.Pointer(n)
	return unsafe.Pointer(n)
}

func sub_4875D0Native(out unsafe.Pointer) unsafe.Pointer {
	p := (*unsafe.Pointer)(out)
	if *p != nil {
		*p = unsafe.Pointer((*AudioContextNative)(*p).Link.next())
	}
	return *p
}

func sub_4875F0Native() int32 {
	g := audioNativeGlobal()
	g.Busy++
	for n := g.Contexts.first(); n != nil; {
		next := n.next()
		sub_487680Native(unsafe.Pointer(n))
		n = next
	}
	return int32(audioBusyEnd(&g.Busy))
}

func sub_487680Native(p unsafe.Pointer) {
	sub_4876A0Native(p)
	sub_4872C0Native(p)
}

func sub_4876A0Native(p unsafe.Pointer) unsafe.Pointer {
	g := audioNativeGlobal()
	g.Busy++
	(*AudioContextNative)(p).Link.remove()
	audioBusyEnd(&g.Busy)
	// The historical mixed pointer/status return is ignored by every caller.
	return nil
}

func sub_487750Native(p unsafe.Pointer) unsafe.Pointer {
	ctx := (*AudioContextNative)(p)
	if ctx.Count >= ctx.Limit {
		return nil
	}
	v := sub_4BD720Native(p)
	if v != nil {
		sub_486E30Native(p, v)
	}
	return v
}

func sub_487790Native(p unsafe.Pointer, count int32) int32 {
	var n int32
	if sub_487750Native(p) != nil {
		n++
		for left := int32(count) - 1; left != 0 && sub_487750Native(p) != nil; left-- {
			n++
		}
	}
	return int32(n)
}

func sub_4877D0Native(p, out unsafe.Pointer) unsafe.Pointer {
	n := (*AudioContextNative)(p).Voices.first()
	*(*unsafe.Pointer)(out) = unsafe.Pointer(n)
	return unsafe.Pointer(n)
}

func sub_4877F0Native(out unsafe.Pointer) unsafe.Pointer {
	p := (*unsafe.Pointer)(out)
	if *p != nil {
		*p = unsafe.Pointer((*AudioVoiceNative)(*p).Link.next())
	}
	return *p
}

func sub_487810Native(p unsafe.Pointer, kind int32) unsafe.Pointer {
	if kind == -1 {
		kind = 1
	}
	level := uint32(0xffffffff)
	activePriority, idlePriority := int32(127), int32(127)
	var active, idle *AudioVoiceNative
	for n := (*AudioContextNative)(p).Voices.first(); n != nil; n = n.next() {
		v := (*AudioVoiceNative)(unsafe.Pointer(n))
		if v.Kind != int32(kind) {
			continue
		}
		if v.Flags&0x15 == 0 {
			return unsafe.Pointer(v)
		}
		if v.Flags&1 != 0 {
			gain := v.Mixed.Timers[0].Current
			if v.Priority < activePriority || v.Priority == activePriority && gain < level && level-gain >= 0x666 {
				active, activePriority, level = v, v.Priority, gain
			}
		} else if v.Priority < idlePriority {
			idle, idlePriority = v, v.Priority
		}
	}
	if idle != nil && idlePriority <= activePriority {
		return unsafe.Pointer(idle)
	}
	return unsafe.Pointer(active)
}

func sub_487910Native(p unsafe.Pointer, kind int32) int32 {
	for n := (*AudioContextNative)(p).Voices.first(); n != nil; {
		next := n.next()
		v := (*AudioVoiceNative)(unsafe.Pointer(n))
		if kind == -1 || v.Kind == int32(kind) {
			sub_4BDA60Native(unsafe.Pointer(v))
		}
		n = next
	}
	return 0
}

func sub_487970Native(p unsafe.Pointer, kind int32) unsafe.Pointer {
	for n := (*AudioContextNative)(p).Voices.first(); n != nil; {
		next := n.next()
		v := (*AudioVoiceNative)(unsafe.Pointer(n))
		if kind == -1 || v.Kind == int32(kind) {
			sub_4BDA80Native(unsafe.Pointer(v))
		}
		n = next
	}
	return nil // discarded historical callback/status residue
}

func sub_487C30Native(p unsafe.Pointer) {
	b := (*AudioBufferNative)(p)
	b.Data, b.Size, b.Format, b.Field24 = nil, 0, nil, 0
	b.Chunks.init()
}

func sub_487C50Native(p, chunk unsafe.Pointer) int32 {
	b, c := (*AudioBufferNative)(p), (*AudioChunkNative)(chunk)
	b.Chunks.append(&c.Link)
	b.Size += c.Size
	c.Buffer = b
	return int32(b.Size)
}

func sub_487C80Native(p unsafe.Pointer) unsafe.Pointer {
	return unsafe.Pointer((*AudioBufferNative)(p).Chunks.first())
}

func sub_487D00Native(p *uint32) int32 {
	v := (*[6]uint32)(unsafe.Pointer(p))
	result := v[2] * v[3] * v[4]
	if v[1] == 1 {
		result >>= 2
	}
	v[5] = result
	return int32(result)
}

func sub_487D30Native(p, data unsafe.Pointer, size int32) unsafe.Pointer {
	c := (*AudioChunkNative)(p)
	c.Size, c.Data = uint32(size), (*byte)(data)
	c.Link.init()
	c.Buffer = nil
	return p
}

func sub_487D60Native(p unsafe.Pointer) unsafe.Pointer {
	(*AudioChunkNative)(p).Buffer = nil
	return p
}
