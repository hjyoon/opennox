package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/timer"
)

// Only C-owned pointers are stored in these C-compatible structs. Definitions
// keep their 200-byte scalar representation; native linkage is separate.
type game2AudioEvent struct {
	Next, Prev, RankNext, RankPrev *game2AudioEvent
	Definition                     unsafe.Pointer // PE32 +0x24, written at 00452366.
	LifecycleFlags                 uint32         // PE32 +0x18, updated at 00452400 and 004524C2.
	PlaybackState                  uint32         // PE32 +0x1C, advanced at 00452526.
	ResumeState                    uint32         // PE32 +0x20, set at 00452699 and restored at 0045254E.
	Samples                        [32]unsafe.Pointer
	SampleCount                    uint32
	Cursor                         int32
	Voice                          *game2AudioVoice // PE32 +0xB0, reserved at 004525B8.
	Group                          timer.TimerGroup // PE32 +0xB8, installed on the voice at 0045264D.
	AudioSample                    unsafe.Pointer
	Serial                         uint32         // PE32 +0x118. Stop invalidates the event handle at 004523F1.
	RefillDelayMillis              uint32         // PE32 +0x11C, staged at 004527F2 for buffer completion.
	ResumeAtMillis                 uint64         // PE32 +0x120 and +0x124, written at 004526AD and 004526B3.
	PendingBuffer                  unsafe.Pointer // PE32 +0x128, handed to the voice at 004524A9.
	Category                       int32
	Order                          [32]uint32
	Remaining, Loops               uint32
	Shuffle                        [32]uint32
	ShuffleRemaining               uint32
}
type game2AudioVoice struct {
	Owner            *game2AudioEvent // PE32 +0x98, set at 00452604.
	Group            timer.TimerGroup
	Mixed            timer.TimerGroup
	Master           *timer.TimerGroup // PE32 +0x74, set at 00452851.
	Priority         int32             // PE32 +0x78, compared at 00452839.
	RepeatsRemaining int32             // PE32 +0x80, set at 0045285F and 0045286B.
	Flags            uint32            // PE32 +0x7C, tested at 0045282E.
	Buffer           unsafe.Pointer    // PE32 +0x120, attached by 004BDB90.
}
type game2AudioHandle struct {
	Event      *game2AudioEvent
	Serial     uint32
	Definition unsafe.Pointer
}
type game2AudioContext struct {
	BaseGroup   timer.TimerGroup
	EventMaster *timer.TimerGroup // PE32 context +0xB8. Set at 0045190C.
	Driver      uintptr
}
type game2AudioDefinition struct {
	Pointer                      unsafe.Pointer
	Name                         unsafe.Pointer
	Ranked                       []*game2AudioEvent
	BucketCategory, BucketVolume int32
	BucketLinked                 bool
}

const (
	audioEventAwaitingVoice = 0 // GAME.EXE 0045236E writes the initial state.
	audioEventReadyToPlay   = 1 // GAME.EXE 0045263A writes this after reserving a voice.
	audioEventWaiting       = 2 // GAME.EXE 004526B9 waits until the playback deadline.
	audioEventPlaying       = 3 // GAME.EXE 004524B6 enters playback.
	audioEventFinished      = 4 // GAME.EXE 004526DA marks the end of playback.

	audioEventStopped      = 0x01 // GAME.EXE 00452400 marks the event for release.
	audioEventVoiceStarted = 0x02 // GAME.EXE 004524C2 marks the voice started by the event.
)

const (
	game2AudioDefinitionCount          = 1023 // GAME.EXE 00452281 bounds the definition index.
	game2AudioDefinitionSizePE32       = 200  // GAME.EXE 00452288 through 0045228E scale the index.
	game2AudioDefinitionsOffset_6A1948 = 0x6A1948 - 0x5D4594

	audioDefEnabledWord                      = 0   // PE32 +0x00. GAME.EXE 00452D3C enables the loaded definition.
	audioDefPlaybackFlagsWord                = 1   // PE32 +0x04. GAME.EXE 00452A0E stores the AVNT flags.
	audioDefHearingFlagsWord                 = 2   // PE32 +0x08. GAME.EXE 00452A45 stores the flags used by monster hearing at 0050190D.
	audioDefVolumeTimerOffset                = 16  // PE32 +0x10. GAME.EXE 00452A86 addresses the gain timer.
	audioDefVoicePriorityClassWord           = 12  // PE32 +0x30. GAME.EXE 004525A8 adds this to the event category.
	audioDefRankedEventCountWord             = 13  // PE32 +0x34. GAME.EXE 00451C70 checks the ranked count against the limit.
	game2AudioMaxConcurrentEventsWord_4529D6 = 14  // PE32 +0x38.
	game2AudioMaxLoopCyclesWord_4529F2       = 15  // PE32 +0x3C.
	audioDefAudibleDistanceWord              = 16  // PE32 +0x40. GAME.EXE 00452A31 stores the scaled distance.
	audioDefMinSampleDelayWord               = 17  // PE32 +0x44. GAME.EXE 004529AC stores the lower delay.
	audioDefMaxSampleDelayWord               = 18  // PE32 +0x48. GAME.EXE 004529BA stores the upper delay.
	audioDefMinPitchWord                     = 19  // PE32 +0x4C. GAME.EXE 00452A56 stores the lower pitch offset.
	audioDefMaxPitchWord                     = 20  // PE32 +0x50. GAME.EXE 00452A65 stores the upper pitch offset.
	audioDefRankingFrameWord                 = 25  // PE32 +0x64. GAME.EXE 00451A45 records the event ranking frame.
	audioDefBucketFrameWord                  = 26  // PE32 +0x68. GAME.EXE 004520EF records the mix bucket frame.
	audioDefBucketCategoryWord               = 27  // PE32 +0x6C. GAME.EXE 004520F2 stores the bucket category.
	audioDefBucketVolumeWord                 = 31  // PE32 +0x7C. GAME.EXE 004520F5 stores the bucket volume.
	audioDefSampleTableOffset                = 128 // PE32 +0x80. GAME.EXE 00452CC2 addresses the sample IDs.
	audioDefSampleCountWord                  = 48  // PE32 +0xC0. GAME.EXE 00452D42 stores the loaded sample count.
)

var _ = [1]struct{}{}[0x14-audioDefVolumeTimerOffset-unsafe.Offsetof(timer.Timer{}.Current)]

func (d *game2AudioDefinition) word(i int) uint32   { return *(*uint32)(unsafe.Add(d.Pointer, 4*i)) }
func (d *game2AudioDefinition) set(i int, v uint32) { *(*uint32)(unsafe.Add(d.Pointer, 4*i)) = v }
func (d *game2AudioDefinition) volume() *timer.Timer {
	return (*timer.Timer)(unsafe.Add(d.Pointer, audioDefVolumeTimerOffset))
}
func (d *game2AudioDefinition) sample(i int) int16 {
	return *(*int16)(unsafe.Add(d.Pointer, audioDefSampleTableOffset+2*i))
}
func (d *game2AudioDefinition) setSample(i int, v int16) {
	*(*int16)(unsafe.Add(d.Pointer, audioDefSampleTableOffset+2*i)) = v
}

type game2AudioState struct {
	Initialized   bool // PE32 006D394C. Audio event service is ready.
	Busy          bool // PE32 006D395C. Audio frame reentrancy guard.
	Definitions   [game2AudioDefinitionCount]game2AudioDefinition
	DefinitionMap map[unsafe.Pointer]*game2AudioDefinition
	Pool          []*game2AudioEvent
	Free          []*game2AudioEvent
	Live          map[*game2AudioEvent]bool
	First, Last   *game2AudioEvent
	Buckets       [6][10][]*game2AudioDefinition
	Frame         uint32 // PE32 006D3954. Incremented at 00451A07.
	BucketFrame   uint32
	Master        *timer.TimerGroup // PE32 006D3880. Audio event mix timers.
	Bank          *game2AudioBank   // Original bank reference at 006D3940.
	OwnBank       bool
	Context       *game2AudioContext // Original context reference at 006D3948.
	OwnContext    bool
}

var game2Audio game2AudioState

func game2AudioDef(p unsafe.Pointer) *game2AudioDefinition { return game2Audio.DefinitionMap[p] }
func game2AudioEnabled() bool                              { return game2AudioFXFlag() != 0 }
func initAudioEventService_451850(context unsafe.Pointer, bank unsafe.Pointer) int32 {
	game2AudioShutdown451970()
	s := &game2Audio
	s.DefinitionMap = make(map[unsafe.Pointer]*game2AudioDefinition, game2AudioDefinitionCount)
	for i := range s.Definitions {
		d := &s.Definitions[i]
		// Actual existing C-owned scalar owner, preserving record stride.
		d.Pointer = game2AudioDefinitionPointer(i)
		d.Name = game2AudioSoundName(i)
		s.DefinitionMap[d.Pointer] = d
		game2AudioReset451920(d.Pointer)
	}
	b := game2AudioBankFor(bank)
	ctx := game2AudioContexts[context]
	if ctx == nil || ctx.Driver == 0 || b == nil || b.Driver != ctx.Driver {
		return 0
	}
	s.Bank = b
	s.Context = ctx
	s.Live = make(map[*game2AudioEvent]bool)
	for i := 0; i < 200; i++ {
		p := game2AudioAlloc(unsafe.Sizeof(game2AudioEvent{}))
		if p == nil {
			game2AudioShutdown451970()
			return 0
		}
		e := (*game2AudioEvent)(p)
		s.Pool = append(s.Pool, e)
		s.Free = append(s.Free, e)
	}
	s.Master = (*timer.TimerGroup)(game2AudioAlloc(unsafe.Sizeof(timer.TimerGroup{})))
	if s.Master == nil {
		game2AudioShutdown451970()
		return 0
	}
	s.Master.Init()
	ctx.EventMaster = s.Master
	s.Initialized = true
	game2AudioSetInitialized(true)
	return 1
}
func game2AudioReset451920(p unsafe.Pointer) int32 {
	if p == nil {
		return 0
	}
	for _, word := range []int{
		audioDefEnabledWord, audioDefPlaybackFlagsWord, audioDefHearingFlagsWord,
		game2AudioMaxConcurrentEventsWord_4529D6, game2AudioMaxLoopCyclesWord_4529F2,
		audioDefMinPitchWord, audioDefMaxPitchWord, audioDefSampleCountWord,
		audioDefMaxSampleDelayWord, audioDefMinSampleDelayWord, audioDefRankingFrameWord, audioDefBucketFrameWord,
	} {
		*(*uint32)(unsafe.Add(p, 4*word)) = 0
	}
	*(*uint32)(unsafe.Add(p, 4*audioDefVoicePriorityClassWord)) = 1
	*(*uint32)(unsafe.Add(p, 4*audioDefAudibleDistanceWord)) = 600
	return game2AudioBool((*timer.Timer)(unsafe.Add(p, audioDefVolumeTimerOffset)).Init(0x4000))
}
func game2AudioShutdown451970() {
	s := &game2Audio
	if s.Initialized {
		game2AudioClear4521F0()
		purgeStoppedAudioEvents_452230()
	}
	for _, e := range s.Pool {
		game2AudioFree(unsafe.Pointer(e))
	}
	b, owned := s.Bank, s.OwnBank
	ctx, ownedContext := s.Context, s.OwnContext
	if ctx != nil {
		ctx.EventMaster = nil
	}
	game2AudioFree(unsafe.Pointer(s.Master))
	// Banks and driver voices are owned by Game2AudioCloseBank, not by an
	// arbitrary borrowed initialization argument; all retained events ended.
	*s = game2AudioState{}
	game2AudioSetInitialized(false)
	if owned && b != nil {
		game2AudioCloseBank(b.Token)
	}
	if ownedContext && ctx != nil {
		game2AudioCloseContext(unsafe.Pointer(ctx))
	}
}
func game2AudioAppend(e *game2AudioEvent) {
	s := &game2Audio
	e.Prev = s.Last
	e.Next = nil
	if s.Last != nil {
		s.Last.Next = e
	} else {
		s.First = e
	}
	s.Last = e
}
func game2AudioRelease451FE0(e *game2AudioEvent) unsafe.Pointer {
	s := &game2Audio
	if !s.Live[e] {
		return nil
	}
	if e.Prev != nil {
		e.Prev.Next = e.Next
	} else {
		s.First = e.Next
	}
	if e.Next != nil {
		e.Next.Prev = e.Prev
	} else {
		s.Last = e.Prev
	}
	if d := game2AudioDef(e.Definition); d != nil {
		game2AudioUnrank(d, e)
	}
	e.Serial = 0
	e.Next = nil
	e.Prev = nil
	delete(s.Live, e)
	s.Free = append(s.Free, e)
	// Native opaque freed-slot token. The original returned its private
	// PE32 allocator-header address (event-4), not a scalar success value.
	return unsafe.Pointer(e)
}
func game2AudioUnrank(d *game2AudioDefinition, e *game2AudioEvent) {
	for i, v := range d.Ranked {
		if v == e {
			d.Ranked = append(d.Ranked[:i], d.Ranked[i+1:]...)
			break
		}
	}
	e.RankNext = nil
	e.RankPrev = nil
}
func allocateLegacyAudioEvent_452300(definitionPtr unsafe.Pointer) *game2AudioEvent {
	state := &game2Audio
	definition := game2AudioDef(definitionPtr)
	if !state.Initialized || !game2AudioEnabled() || definition == nil || definition.word(audioDefEnabledWord) == 0 {
		return nil
	}
	if len(state.Free) == 0 {
		purgeStoppedAudioEvents_452230()
	}
	if len(state.Free) == 0 {
		return nil
	}
	lastFreeIndex := len(state.Free) - 1
	event := state.Free[lastFreeIndex]
	state.Free = state.Free[:lastFreeIndex]
	*event = game2AudioEvent{Definition: definitionPtr}
	event.Group.Init()
	event.Serial = game2AudioNextSerial()
	state.Live[event] = true
	game2AudioAppend(event)
	return event
}
func game2AudioLookup452270(i int32) unsafe.Pointer {
	if !game2Audio.Initialized || i < 0 || i >= game2AudioDefinitionCount {
		return nil
	}
	return game2Audio.Definitions[i].Pointer
}

// game2AudioAudibleDistance_4522A0 supplies the range used by the ambient calculation at 0045AA23.
func game2AudioAudibleDistance_4522A0(definition unsafe.Pointer) int32 {
	if !game2Audio.Initialized || definition == nil {
		return 0
	}
	return *(*int32)(unsafe.Add(definition, 4*audioDefAudibleDistanceWord))
}
func game2AudioClear4521F0() uintptr {
	if !game2Audio.Initialized {
		return 0
	}
	result := uintptr(1)
	for e := game2Audio.First; e != nil; {
		next := e.Next
		stopAudioEvent_4523D0(e)
		result = uintptr(game2AudioRelease451FE0(e))
		e = next
	}
	return result // scalar flag or opaque native slot bits; never a Go pointer.
}
func purgeStoppedAudioEvents_452230() unsafe.Pointer {
	// The original initialized-flag-as-pointer return was an accidental PE32
	// scalar alias. Native policy returns the actual terminal list pointer
	// (nil for the native empty sentinel), never unsafe.Pointer(uintptr(1)).
	if !game2Audio.Initialized {
		return nil
	}
	for e := game2Audio.First; e != nil; {
		next := e.Next
		if e.LifecycleFlags&audioEventStopped != 0 {
			game2AudioRelease451FE0(e)
		}
		e = next
	}
	return nil
}
func game2AudioBucketReset452010() int32 {
	s := &game2Audio
	for i := range s.Buckets {
		for j := range s.Buckets[i] {
			s.Buckets[i][j] = nil
		}
	}
	s.BucketFrame++
	return int32(s.BucketFrame)
}
func game2AudioBucketRemove452190(d *game2AudioDefinition) {
	if d == nil || !d.BucketLinked {
		return
	}
	a, b := d.BucketCategory, d.BucketVolume
	if a >= 0 && a < 6 && b >= 0 && b < 10 {
		v := game2Audio.Buckets[a][b]
		for i, x := range v {
			if x == d {
				game2Audio.Buckets[a][b] = append(v[:i], v[i+1:]...)
				break
			}
		}
	}
	d.BucketLinked = false
}
func game2AudioBucket452050(e *game2AudioEvent) {
	d := game2AudioDef(e.Definition)
	if d == nil {
		return
	}
	cat := int32(d.word(audioDefVoicePriorityClassWord)) + e.Category
	vol := int32((e.Group.Timers[0].Current >> 16) / 0x666)
	if d.word(audioDefBucketFrameWord) == game2Audio.BucketFrame {
		if cat < d.BucketCategory || (cat == d.BucketCategory && vol <= d.BucketVolume) {
			return
		}
		game2AudioBucketRemove452190(d)
	}
	d.set(audioDefBucketFrameWord, game2Audio.BucketFrame)
	d.set(audioDefBucketCategoryWord, uint32(cat))
	d.set(audioDefBucketVolumeWord, uint32(vol))
	d.BucketCategory, d.BucketVolume = cat, vol
	// Values outside the six-by-ten table were old out-of-bounds C accesses.
	// They are explicitly rejected rather than relocated to another owner.
	if cat < 0 || cat >= 6 || vol < 0 || vol >= 10 {
		return
	}
	game2Audio.Buckets[cat][vol] = append(game2Audio.Buckets[cat][vol], d)
	d.BucketLinked = true
}
func game2AudioFindBucket4521A0(limit int32) *game2AudioDefinition {
	if limit > 6 {
		limit = 6
	}
	for i := int32(0); i < limit; i++ {
		for j := 0; j < 10; j++ {
			if a := game2Audio.Buckets[i][j]; len(a) > 0 {
				return a[0]
			}
		}
	}
	return nil
}
func game2AudioSteal452120(e *game2AudioEvent) int32 {
	d := game2AudioDef(e.Definition)
	if d == nil {
		return 0
	}
	victim := game2AudioFindBucket4521A0(int32(d.word(audioDefVoicePriorityClassWord)) + e.Category)
	if victim == nil {
		return 0
	}
	game2AudioBucketRemove452190(victim)
	var found int32
	for v := game2Audio.First; v != nil; {
		next := v.Next
		if v.Definition == victim.Pointer {
			stopAudioEvent_4523D0(v)
			game2AudioRelease451FE0(v)
			found = 1
		}
		v = next
	}
	return found
}
func game2AudioRank451BE0(e *game2AudioEvent) int32 {
	d := game2AudioDef(e.Definition)
	if d == nil {
		return 0
	}
	level := e.Group.Timers[0].Current >> 16
	game2AudioUnrank(d, e)
	i := 0
	for i < len(d.Ranked) {
		other := d.Ranked[i]
		if sound.EventRanksBefore_451BE0(level, other.Group.Timers[0].Current>>16, d.volume().Current>>16,
			d.word(audioDefPlaybackFlagsWord), other.PlaybackState == audioEventAwaitingVoice) {
			break
		}
		i++
	}
	d.Ranked = append(d.Ranked, nil)
	copy(d.Ranked[i+1:], d.Ranked[i:])
	d.Ranked[i] = e
	d.set(audioDefRankedEventCountWord, d.word(audioDefRankedEventCountWord)+1)
	ret := int32(d.word(game2AudioMaxConcurrentEventsWord_4529D6))
	if ret != 0 && int32(d.word(audioDefRankedEventCountWord)) > ret {
		last := d.Ranked[len(d.Ranked)-1]
		game2AudioUnrank(d, last)
		stopAudioEvent_4523D0(last)
		d.set(audioDefRankedEventCountWord, d.word(audioDefRankedEventCountWord)-1)
		ret = int32(d.word(audioDefRankedEventCountWord))
	}
	return ret
}
func stopAudioEvent_4523D0(event *game2AudioEvent) int32 {
	if event == nil || event.LifecycleFlags&audioEventStopped != 0 {
		return 0
	}
	detachAudioEventVoice_452410(event)
	game2AudioReleaseSamples451F90(event)
	event.PlaybackState = audioEventFinished
	event.Serial = 0
	event.LifecycleFlags |= audioEventStopped
	return int32(event.LifecycleFlags)
}
func detachAudioEventVoice_452410(event *game2AudioEvent) unsafe.Pointer {
	if event == nil {
		return nil
	}
	voice := event.Voice
	if voice != nil && voice.Owner == event {
		if event.LifecycleFlags&audioEventVoiceStarted != 0 {
			game2AudioVoiceStop(voice)
		}
		voice.Flags &^= audioVoiceReserved
		voice.Owner = nil
		voice.Buffer = nil
		voice.Master = nil
		event.Voice = nil
	}
	return unsafe.Pointer(voice)
}
func startAudioEventBuffer_452490(event *game2AudioEvent) int32 {
	voice := event.Voice
	if voice == nil || voice.Owner != event {
		return 0
	}
	pendingBuffer := event.PendingBuffer
	voice.Buffer = pendingBuffer
	event.PlaybackState = audioEventPlaying
	event.LifecycleFlags |= audioEventVoiceStarted
	event.PendingBuffer = nil
	if game2AudioVoicePlay(voice) == 0 {
		return 1
	}
	event.PlaybackState = audioEventReadyToPlay
	event.PendingBuffer = pendingBuffer
	event.LifecycleFlags &^= audioEventVoiceStarted
	return 0
}
func scheduleAudioEventDelay_452690(event *game2AudioEvent, delayMillis int64, resumeState int32) int64 {
	return scheduleAudioEventDelayAt(event, delayMillis, resumeState, PlatformTicks())
}

func scheduleAudioEventDelayAt(event *game2AudioEvent, delayMillis int64, resumeState int32, now uint64) int64 {
	event.ResumeState = uint32(resumeState)
	event.ResumeAtMillis = uint64(delayMillis) + now
	event.PlaybackState = audioEventWaiting
	return int64(event.ResumeAtMillis)
}
func advanceAudioEventPlayback_452510(event *game2AudioEvent) {
	if !game2AudioEnabled() {
		event.PlaybackState = audioEventFinished
	}
	for {
		switch event.PlaybackState {
		case audioEventAwaitingVoice:
			if prepareAudioEventVoice_452580(event) == 0 {
				stopAudioEvent_4523D0(event)
			}
			return
		case audioEventWaiting:
			if PlatformTicks() <= event.ResumeAtMillis {
				return
			}
			event.PlaybackState = event.ResumeState
		case audioEventFinished:
			stopAudioEvent_4523D0(event)
			return
		default:
			return
		}
	}
}
func markAudioEventFinished_4526D0(voice *game2AudioVoice) int32 {
	if voice != nil && voice.Owner != nil {
		voice.Owner.PlaybackState = audioEventFinished
	}
	return 0
}
func completeAudioEventBuffer_4526F0(voice *game2AudioVoice) int32 {
	return completeAudioEventBufferAt(voice, PlatformTicks())
}

func completeAudioEventBufferAt(voice *game2AudioVoice, now uint64) int32 {
	if voice == nil || voice.Owner == nil {
		return 0
	}
	event := voice.Owner
	event.LifecycleFlags &^= audioEventVoiceStarted
	if event.PlaybackState != audioEventFinished {
		nextState := int32(audioEventFinished)
		if event.PendingBuffer != nil || event.ShuffleRemaining != 0 {
			nextState = audioEventReadyToPlay
		} else {
			event.RefillDelayMillis = 0
		}
		if event.RefillDelayMillis != 0 {
			scheduleAudioEventDelayAt(event, int64(event.RefillDelayMillis), nextState, now)
			event.RefillDelayMillis = 0
			return 0
		}
		event.PlaybackState = uint32(nextState)
	}
	return 0
}
func game2AudioVolume452F10(e *game2AudioEvent, volume int32) uint32 {
	if volume < 0 {
		volume = 0
	} else if volume > 100 {
		volume = 100
	}
	d := game2AudioDef(e.Definition)
	if d == nil {
		return 0
	}
	return (uint32(163) * uint32(volume) * (d.volume().Current >> 16)) >> 14
}
func game2AudioPan452FA0(pan int32) int32 {
	return int32(sound.EventPan_452FA0(int(pan)))
}
func game2AudioVolume452EE0(e *game2AudioEvent, v int32) int32 {
	e.Group.Timers[0].SetRaw(game2AudioVolume452F10(e, v))
	return game2AudioBool(e.Group.Timers[0].Update())
}
func game2AudioVolume452F50(e *game2AudioEvent, v int32) int32 {
	e.Group.Timers[0].SetInterp(game2AudioVolume452F10(e, v))
	return 0
}
func game2AudioPan452F80(e *game2AudioEvent, v int32) unsafe.Pointer {
	e.Group.Timers[2].SetRaw(uint32(game2AudioPan452FA0(v)))
	return nil
}
func game2AudioPan452FE0(e *game2AudioEvent, v int32) int32 {
	e.Group.Timers[2].SetInterp(uint32(game2AudioPan452FA0(v)))
	return 0
}
func game2AudioSetHandle452E90(h *game2AudioHandle, e *game2AudioEvent) unsafe.Pointer {
	h.Event = e
	if e == nil {
		return nil
	}
	h.Serial = e.Serial
	h.Definition = e.Definition
	return e.Definition
}
func game2AudioGetHandle452EB0(h *game2AudioHandle) *game2AudioEvent {
	e := h.Event
	// Stop keeps the slot on the owned list until Release, but invalidates its
	// handle. A zero generation can otherwise collide with Stop's zero serial
	// before blob initialization or after uint32 wrap; keep allocation order.
	if e != nil && (!game2Audio.Live[e] || e.LifecycleFlags&audioEventStopped != 0 || h.Definition != e.Definition || h.Serial != e.Serial) {
		h.Event = nil
		return nil
	}
	return e
}
func game2AudioPlayAt452DC0(id, volume, pan, category int32) {
	e := allocateLegacyAudioEvent_452300(game2AudioLookup452270(id))
	if e == nil {
		return
	}
	game2AudioVolume452EE0(e, volume)
	game2AudioPan452F80(e, pan)
	e.Category = category
	advanceAudioEventPlayback_452510(e)
}

func playPannedCategoryTwoSoundEffect_452E10(id, volume, pan int32) {
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	game2AudioPlayAt452DC0(id, volume, pan, 2)
}

func UpdateAudioEventService_4519C0() {
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	game2AudioFrame4519C0()
}

func game2AudioFrame4519C0() {
	s := &game2Audio
	if !s.Initialized || s.Busy {
		return
	}
	s.Busy = true
	defer func() { s.Busy = false }()
	game2AudioDrainCompletions()
	if fx := game2AudioFXMaster(); fx != nil {
		fx.Update()
	}
	s.Frame++
	for e := s.First; e != nil; e = e.Next {
		d := game2AudioDef(e.Definition)
		if d.word(audioDefRankingFrameWord) != s.Frame {
			d.Ranked = nil
			d.set(audioDefRankedEventCountWord, 0)
			d.set(audioDefRankingFrameWord, s.Frame)
		}
		e.Group.Update()
		if e.PlaybackState != audioEventFinished {
			game2AudioRank451BE0(e)
		}
	}
	for e := s.First; e != nil; e = e.Next {
		advanceAudioEventPlayback_452510(e)
	}
	total := int32(0)
	game2AudioBucketReset452010()
	for e := s.First; e != nil; {
		next := e.Next
		if e.Voice == nil || e.Voice.Owner != e {
			stopAudioEvent_4523D0(e)
		}
		if e.LifecycleFlags&audioEventStopped != 0 {
			game2AudioRelease451FE0(e)
		} else {
			// GAME.EXE 00451ADA reads the gain timer's current value at PE32 definition +0x14.
			total += int32(uint32(33) * (game2AudioDef(e.Definition).volume().Current >> 16) >> 14)
			game2AudioBucket452050(e)
		}
		e = next
	}
	target := uint32(0x4000)
	if total > 100 {
		target = 0x190000 / uint32(total)
	}
	s.Master.Timers[0].SetInterp(target)
	s.Master.Update()
	for e := s.First; e != nil; {
		next := e.Next
		if e.PlaybackState == audioEventReadyToPlay {
			game2AudioLoad451DC0(e)
			e.PendingBuffer = game2AudioStart451CA0(e)
			for e.PendingBuffer == nil {
				if game2AudioSteal452120(e) == 0 {
					break
				}
				next = e.Next
				game2AudioLoad451DC0(e)
				e.PendingBuffer = game2AudioStart451CA0(e)
			}
			// Preserve the original third selection, including its cursor advance.
			e.PendingBuffer = game2AudioStart451CA0(e)
			if e.PendingBuffer == nil || startAudioEventBuffer_452490(e) == 0 {
				stopAudioEvent_4523D0(e)
				game2AudioRelease451FE0(e)
			}
		}
		e = next
	}
	if s.Bank != nil {
		for _, v := range s.Bank.Voices {
			game2AudioVoiceRefresh(v)
		}
	}
}
func game2AudioBool(v bool) int32 {
	if v {
		return 1
	}
	return 0
}
