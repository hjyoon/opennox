package legacy

import (
	"encoding/binary"
	"fmt"
	"io"
	"strings"
	"sync"
	"unsafe"

	"github.com/opennox/libs/ifs"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/timer"
)

type game2AudioSample struct {
	Token, Data    unsafe.Pointer
	Size           int
	Name           string
	SampleRate     uint32
	FormatFlags    uint32
	ADPCMBlockSize uint32
	References     uint32
}
type game2AudioBank struct {
	Token       unsafe.Pointer
	Driver      uintptr // AIL native opaque handle, not a pointer reconstructed from DWORD.
	Samples     []*game2AudioSample
	Names       map[string]int16
	Voices      []*game2AudioVoice
	Handles     map[*game2AudioVoice]ail.Sample
	Generations map[*game2AudioVoice]uint64
}

var game2AudioMu sync.Mutex
var game2AudioPendingMu sync.Mutex

type game2AudioCompletion struct {
	voice      *game2AudioVoice
	bank       *game2AudioBank
	generation uint64
}

var game2AudioPending []game2AudioCompletion
var game2AudioBanks = make(map[unsafe.Pointer]*game2AudioBank)
var game2AudioContexts = make(map[unsafe.Pointer]*game2AudioContext)
var game2AudioSamples = make(map[unsafe.Pointer]*game2AudioSample)

// Synchronous fixtures can supply memory and the 200-byte definition owner.
var game2AudioAllocationService func(uintptr) unsafe.Pointer
var game2AudioReleaseService func(unsafe.Pointer)
var game2AudioDefinitionService func(int) unsafe.Pointer

func game2AudioAlloc(n uintptr) unsafe.Pointer {
	if game2AudioAllocationService != nil {
		return game2AudioAllocationService(n)
	}
	ptr, _ := alloc.Calloc(1, max(n, 1))
	return ptr
}
func game2AudioFree(p unsafe.Pointer) {
	if game2AudioReleaseService != nil {
		game2AudioReleaseService(p)
	} else if p != nil {
		alloc.FreePtr(p)
	}
}
func game2AudioDefinitionPointer(i int) unsafe.Pointer {
	if game2AudioDefinitionService != nil {
		return game2AudioDefinitionService(i)
	}
	return memmap.PtrOff(0x5d4594, uintptr(game2AudioDefinitionsOffset_6A1948+game2AudioDefinitionSizePE32*i))
}
func game2AudioBankFor(p unsafe.Pointer) *game2AudioBank { return game2AudioBanks[p] }

// A device context address is NOT an AIL numeric driver handle. Only a context
// created by this typed adapter can initialize the native public entry.
func Game2AudioOpenContext(driver ail.Driver) unsafe.Pointer {
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	return game2AudioOpenContext(driver)
}
func game2AudioOpenContext(driver ail.Driver) unsafe.Pointer {
	if driver == 0 {
		return nil
	}
	p := game2AudioAlloc(unsafe.Sizeof(game2AudioContext{}))
	if p == nil {
		return nil
	}
	ctx := (*game2AudioContext)(p)
	ctx.BaseGroup.Init()
	ctx.Driver = uintptr(driver)
	game2AudioContexts[p] = ctx
	return p
}
func Game2AudioCloseContext(p unsafe.Pointer) {
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	game2AudioCloseContext(p)
}
func game2AudioCloseContext(p unsafe.Pointer) {
	ctx := game2AudioContexts[p]
	if ctx == nil {
		return
	}
	if game2Audio.Context == ctx {
		game2Audio.OwnContext = false
		game2AudioShutdown451970()
	}
	delete(game2AudioContexts, p)
	game2AudioFree(p)
}
func game2AudioSoundName(i int) unsafe.Pointer {
	return unsafe.Pointer(alloc.InternCString(sound.ID(i).String()))
}
func game2AudioNextSerial() uint32 {
	const audioEventSerialCounterOffset_5A6018 = 0x5A6018 - 0x587000 // GAME.EXE 004523B5 increments this counter.
	counter := memmap.PtrUint32(0x587000, audioEventSerialCounterOffset_5A6018)
	serial := *counter
	*counter = serial + 1
	return serial
}
func game2AudioReadFile(path string) ([]byte, error) {
	f, e := ifs.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	return io.ReadAll(f)
}

// Game2AudioOpenBank uses the same GABA v1/v2 sound index and native AIL
// driver used by audio_effects.go. C pool/driver structs are never interpreted.
// The caller owns this bank until Game2AudioCloseBank; initialization borrows it.
func Game2AudioOpenBank(driver ail.Driver, base string) (unsafe.Pointer, error) {
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	return game2AudioOpenBank(driver, base)
}
func game2AudioOpenBank(driver ail.Driver, base string) (unsafe.Pointer, error) {
	idx, e := game2AudioReadFile(strings.TrimSuffix(base, ".bag") + ".idx")
	if e != nil {
		return nil, e
	}
	data, e := game2AudioReadFile(strings.TrimSuffix(base, ".bag") + ".bag")
	if e != nil {
		return nil, e
	}
	return game2AudioOpenBankData(driver, idx, data)
}
func game2AudioOpenBankData(driver ail.Driver, idx, data []byte) (unsafe.Pointer, error) {
	if driver == 0 {
		return nil, fmt.Errorf("audio driver is zero")
	}
	if len(idx) < sound.BankIndexHeaderSize || string(idx[:sound.BankIndexVersionOffset]) != sound.BankIndexSignature {
		return nil, fmt.Errorf("invalid audio index header")
	}
	version := binary.LittleEndian.Uint32(idx[sound.BankIndexVersionOffset:])
	stride := uint64(0)
	switch version {
	case sound.BankIndexVersion1:
		stride = sound.BankIndexEntrySize1
	case sound.BankIndexVersion2:
		stride = sound.BankIndexEntrySize2
	default:
		return nil, fmt.Errorf("unsupported audio index version %d", version)
	}
	count := uint64(binary.LittleEndian.Uint32(idx[sound.BankIndexCountOffset:]))
	if count > 32768 || sound.BankIndexHeaderSize+count*stride > uint64(len(idx)) {
		return nil, fmt.Errorf("truncated or oversized audio index")
	}
	b := &game2AudioBank{Driver: uintptr(driver), Names: make(map[string]int16), Handles: make(map[*game2AudioVoice]ail.Sample), Generations: make(map[*game2AudioVoice]uint64)}
	b.Token = game2AudioAlloc(1)
	if b.Token == nil {
		return nil, fmt.Errorf("audio bank allocation")
	}
	game2AudioBanks[b.Token] = b
	fail := func(e error) (unsafe.Pointer, error) { game2AudioCloseBank(b.Token); return nil, e }
	for i := uint64(0); i < count; i++ {
		recordOffset := sound.BankIndexHeaderSize + i*stride
		record := sound.DecodeBankIndexEntry(idx[recordOffset : recordOffset+stride])
		name := record.Name()
		off, n := uint64(record.BagOffset), uint64(record.PayloadSize)
		if len(name) == 0 || off+n > uint64(len(data)) {
			return fail(fmt.Errorf("audio index sample %d range", i))
		}
		s := &game2AudioSample{
			Name: name, Size: int(n), SampleRate: record.SampleRate,
			FormatFlags: record.FormatFlags, ADPCMBlockSize: record.ADPCMBlockSize,
		}
		if s.FormatFlags&sound.BankFormatADPCM != 0 && (s.ADPCMBlockSize == 0 || n%uint64(s.ADPCMBlockSize) != 0) {
			return fail(fmt.Errorf("invalid ADPCM sample %d", i))
		}
		s.Token = game2AudioAlloc(1)
		s.Data = game2AudioAlloc(uintptr(n) + 1)
		if s.Token == nil || s.Data == nil {
			game2AudioFree(s.Token)
			game2AudioFree(s.Data)
			return fail(fmt.Errorf("audio sample allocation"))
		}
		copy(unsafe.Slice((*byte)(s.Data), int(n)), data[off:off+n])
		b.Names[strings.ToLower(s.Name)] = int16(i)
		b.Samples = append(b.Samples, s)
		game2AudioSamples[s.Token] = s
	}
	// The original event pool holds 200 events; the existing platform backend
	// supplies sixteen native voices. Each voice is C-owned and independently
	// holds a real AIL sample handle in this Go sidecar.
	for i := 0; i < 16; i++ {
		h := driver.AllocateSample()
		if h == 0 {
			return fail(fmt.Errorf("allocate audio voice %d", i))
		}
		p := game2AudioAlloc(unsafe.Sizeof(game2AudioVoice{}))
		if p == nil {
			h.Release()
			return fail(fmt.Errorf("audio voice allocation"))
		}
		voice := (*game2AudioVoice)(p)
		voice.Group.Init()
		voice.Mixed.Init()
		b.Voices = append(b.Voices, voice)
		b.Handles[voice] = h
	}
	return b.Token, nil
}
func Game2AudioCloseBank(p unsafe.Pointer) {
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	game2AudioCloseBank(p)
}
func game2AudioCloseBank(p unsafe.Pointer) {
	b := game2AudioBanks[p]
	if b == nil {
		return
	}
	if game2Audio.Bank == b {
		game2Audio.OwnBank = false
		game2AudioShutdown451970()
	}
	for _, v := range b.Voices {
		h := b.Handles[v]
		h.RegisterEOSCallback(nil)
		h.End()
		h.Release()
		game2AudioFree(unsafe.Pointer(v))
	}
	for _, s := range b.Samples {
		delete(game2AudioSamples, s.Token)
		game2AudioFree(s.Data)
		game2AudioFree(s.Token)
	}
	delete(game2AudioBanks, p)
	game2AudioFree(b.Token)
}

// Game2AudioInitialize is the native Go startup adapter. It accepts the actual
// AIL handle, never the old packed service object. Root calls it after opening
// the native audio device; errors leave the subsystem disabled.
func Game2AudioInitialize(driver ail.Driver, base string) error {
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	old := game2Audio.Bank
	p, e := game2AudioOpenBank(driver, base)
	if e != nil {
		return e
	}
	ctx := game2AudioOpenContext(driver)
	if ctx == nil {
		game2AudioCloseBank(p)
		return fmt.Errorf("audio device context allocation")
	}
	if initAudioEventService_451850(ctx, p) == 0 {
		game2AudioCloseBank(p)
		game2AudioCloseContext(ctx)
		return fmt.Errorf("initialize audio event service")
	}
	game2Audio.OwnBank = true
	game2Audio.OwnContext = true
	if old != nil {
		game2AudioCloseBank(old.Token)
	}
	return nil
}
func game2AudioSampleLookup(name string) int16 {
	if b := game2Audio.Bank; b != nil {
		if i, ok := b.Names[strings.ToLower(name)]; ok {
			return i
		}
	}
	return -1
}
func game2AudioSampleAt(i int16) unsafe.Pointer {
	b := game2Audio.Bank
	if b == nil || i < 0 || int(i) >= len(b.Samples) {
		return nil
	}
	return b.Samples[i].Token
}
func game2AudioRetain(p unsafe.Pointer) {
	if s := game2AudioSamples[p]; s != nil {
		s.References++
	}
}
func game2AudioRelease(p unsafe.Pointer) {
	if s := game2AudioSamples[p]; s != nil && s.References != 0 {
		s.References--
	}
}
func game2AudioVoiceStop(v *game2AudioVoice) {
	if b := game2Audio.Bank; b != nil {
		b.Generations[v]++
		if h := b.Handles[v]; h != 0 {
			h.End()
		}
	}
	markAudioEventFinished_4526D0(v)
	v.Buffer = nil
	v.Flags &^= audioVoiceActiveMask
}
func game2AudioVoicePlay(v *game2AudioVoice) int32 {
	if v.Flags&audioVoiceActiveMask != 0 {
		return -2146500608
	}
	s := game2AudioSamples[v.Buffer]
	b := game2Audio.Bank
	if s == nil || b == nil {
		return -2147024896
	}
	h := b.Handles[v]
	if h == 0 {
		return -2147221504
	}
	b.Generations[v]++
	generation := b.Generations[v]
	h.RegisterEOSCallback(func() {
		game2AudioPendingMu.Lock()
		game2AudioPending = append(game2AudioPending, game2AudioCompletion{v, b, generation})
		game2AudioPendingMu.Unlock()
	})
	h.Init()
	sampleFormat := int32(0)
	if s.FormatFlags&sound.BankFormatStereo != 0 {
		sampleFormat |= ail.SampleFormatStereo
	}
	if s.FormatFlags&sound.BankFormatPCM16 != 0 {
		sampleFormat |= ail.SampleFormat16Bit
	}
	if s.FormatFlags&sound.BankFormatADPCM != 0 {
		sampleFormat = ail.SampleFormatMonoADPCM
		if s.FormatFlags&sound.BankFormatStereo != 0 {
			sampleFormat = ail.SampleFormatStereoADPCM
		}
	}
	h.SetType(sampleFormat, 0)
	if s.FormatFlags&sound.BankFormatADPCM != 0 {
		h.SetADPCMBlockSize(s.ADPCMBlockSize)
	}
	game2AudioUpdateMixSources(v)
	game2AudioMixVoice4BD840(v)
	gain, pan, rate := game2AudioMixedSampleParameters(v, s.SampleRate)
	h.SetVolume(gain)
	h.SetPan(pan)
	h.SetPlaybackRate(rate)
	ready := h.BufferReady()
	if ready < 0 {
		return -2147221504
	}
	h.LoadBuffer(uint32(ready), unsafe.Slice((*byte)(s.Data), s.Size))
	v.Flags |= audioVoicePlaying
	return 0
}
func game2AudioVoiceRefresh(v *game2AudioVoice) {
	b := game2Audio.Bank
	if b == nil || v.Owner == nil || v.Flags&audioVoicePlaying == 0 {
		return
	}
	h := b.Handles[v]
	if h == 0 {
		return
	}
	game2AudioUpdateMixSources(v)
	game2AudioMixVoice4BD840(v)
	if s := game2AudioSamples[v.Buffer]; s != nil {
		gain, pan, rate := game2AudioMixedSampleParameters(v, s.SampleRate)
		h.SetVolume(gain)
		h.SetPan(pan)
		h.SetPlaybackRate(rate)
	}
}
func game2AudioUpdateMixSources(v *game2AudioVoice) {
	v.Group.Update()
	if v.Owner != nil {
		v.Owner.Group.Update()
	}
	if v.Master != nil {
		v.Master.Update()
	}
	if ctx := game2Audio.Context; ctx != nil {
		ctx.BaseGroup.Update()
		if ctx.EventMaster != nil {
			ctx.EventMaster.Update()
		}
	}
}

// Exact composition order of GAME3_1.c:4BD840. TimerGroup.Mix already preserves
// the wrapping gain/pitch multiplications and centered, clipped pan operation.
// Only voice and owner updated bits are cleared here, as in that function.
func game2AudioMixVoice4BD840(v *game2AudioVoice) {
	v.Mixed.Init()
	v.Mixed.Mix(&v.Group)
	v.Group.ClearUpdated()
	if v.Owner != nil {
		v.Mixed.Mix(&v.Owner.Group)
		v.Owner.Group.ClearUpdated()
	}
	if v.Master != nil {
		v.Mixed.Mix(v.Master)
	}
	if ctx := game2Audio.Context; ctx != nil {
		v.Mixed.Mix(&ctx.BaseGroup)
		if ctx.EventMaster != nil {
			v.Mixed.Mix(ctx.EventMaster)
		}
	}
}
func game2AudioMixedSampleParameters(v *game2AudioVoice, rate uint32) (int, int, int) {
	// Actual 43F060 consumers read the composed group, not individual inputs.
	return int(uint32(127) * (v.Mixed.Timers[0].Current >> 16) >> 14), int(uint32(127) * (v.Mixed.Timers[2].Current >> 16) >> 14), int(timer.ScalePercentageNative486640(&v.Mixed, int32(rate)))
}
func acquireAudioEventVoice_452810(priority int32, repeatFlags int8) *game2AudioVoice {
	const audioVoiceRequestIndefiniteRepeat_452858 = 0x01
	b := game2Audio.Bank
	if b == nil {
		return nil
	}
	var chosen, pending *game2AudioVoice
	activePriority, pendingPriority := int32(127), int32(127)
	level := uint32(0xffffffff)
	for _, v := range b.Voices {
		if v.Flags&audioVoiceOccupiedMask == 0 {
			chosen = v
			break
		}
		if v.Flags&audioVoicePlaying != 0 {
			if v.Priority < activePriority || (v.Priority == activePriority && v.Mixed.Timers[0].Current < level && level-v.Mixed.Timers[0].Current >= 0x666) {
				chosen = v
				activePriority = v.Priority
				level = v.Mixed.Timers[0].Current
			}
		}
		if v.Flags&audioVoicePlaying == 0 && v.Priority < pendingPriority {
			pending = v
			pendingPriority = v.Priority
		}
	}
	if pending != nil && (chosen == nil || pendingPriority <= activePriority) {
		chosen = pending
	}
	if chosen == nil || chosen.Flags&audioVoiceOccupiedMask != 0 && chosen.Priority > priority {
		return nil
	}
	game2AudioVoiceStop(chosen)
	chosen.Master = game2AudioFXMaster()
	chosen.Priority = priority
	chosen.RepeatsRemaining = 0
	if repeatFlags&audioVoiceRequestIndefiniteRepeat_452858 != 0 {
		chosen.RepeatsRemaining = -1
	}
	chosen.Group.Timers[0].SetRaw(0x4000)
	return chosen
}
func game2AudioRandom(lo, hi int32, _ int) int32 {
	return commonRandomIntMinMax(lo, hi)
}

// No raw offset272 getter is used by the new path: these functions expose the
// native event's actual C-owned sample slot for any future typed integration.
func Game2AudioEventSample(p unsafe.Pointer) unsafe.Pointer {
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	if !game2Audio.Live[(*game2AudioEvent)(p)] {
		return nil
	}
	return (*game2AudioEvent)(p).AudioSample
}
func Game2AudioEventSetSample(p, value unsafe.Pointer) bool {
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	if !game2Audio.Live[(*game2AudioEvent)(p)] {
		return false
	}
	(*game2AudioEvent)(p).AudioSample = value
	return true
}
func game2AudioDrainCompletions() {
	game2AudioPendingMu.Lock()
	pending := game2AudioPending
	game2AudioPending = nil
	game2AudioPendingMu.Unlock()
	for _, p := range pending {
		b := game2Audio.Bank
		if b != p.bank || b == nil || b.Generations[p.voice] != p.generation {
			continue
		}
		v := p.voice
		if v.Owner == nil {
			continue
		}
		v.Flags &^= audioVoiceActiveMask
		refillAudioEventVoice_452770(v)
		if b.Generations[v] == p.generation {
			completeAudioEventBuffer_4526F0(v)
		}
	}
}
