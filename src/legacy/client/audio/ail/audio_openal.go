//go:build !server

package ail

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/timshannon/go-openal/openal"

	"github.com/opennox/libs/env"
	"github.com/opennox/libs/log"

	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

var (
	audioLog     = log.New("audio")
	audioDebug   = os.Getenv("NOX_DEBUG_AUDIO") == "true"
	audioSamples struct {
		sync.RWMutex
		byHandle map[Sample]*audioSample
	}
	audioStreams struct {
		sync.RWMutex
		byHandle map[Stream]*audioStream
	}
	audioDrivers struct {
		sync.RWMutex
		byHandle map[Driver]*audioDriver
	}
	audioTimers struct {
		sync.RWMutex
		byHandle map[Timer]*audioTimer
	}
)

func init() {
	audioSamples.byHandle = make(map[Sample]*audioSample)
	audioStreams.byHandle = make(map[Stream]*audioStream)
	audioDrivers.byHandle = make(map[Driver]*audioDriver)
	audioTimers.byHandle = make(map[Timer]*audioTimer)
}

func useE2EAudioHandles() bool {
	// This mode retains deterministic no-output audio, but assigns valid nonzero
	// native handles so headless GUI scenarios exercise all handle bridges.
	return useE2EMockAudio() && os.Getenv("NOX_E2E_AUDIO_HANDLES") == "true"
}

func useE2EMockAudio() bool {
	return e2eMockAudio(env.IsE2E(), os.Getenv("NOX_E2E_AUDIO"))
}

func e2eMockAudio(e2e bool, backend string) bool {
	return e2e && backend != "openal"
}

func (dig Driver) get() *audioDriver {
	if dig == 0 {
		return nil
	}
	handles.AssertValid(uintptr(dig))
	audioDrivers.RLock()
	s := audioDrivers.byHandle[dig]
	audioDrivers.RUnlock()
	return s
}

func (h Stream) get() *audioStream {
	if h == 0 {
		return nil
	}
	handles.AssertValid(uintptr(h))
	audioStreams.RLock()
	s := audioStreams.byHandle[h]
	audioStreams.RUnlock()
	return s
}

func (h Sample) get() *audioSample {
	if h == 0 {
		return nil
	}
	handles.AssertValid(uintptr(h))
	audioSamples.RLock()
	s := audioSamples.byHandle[h]
	audioSamples.RUnlock()
	return s
}

func (h Timer) get() *audioTimer {
	if h == 0 {
		return nil
	}
	handles.AssertValid(uintptr(h))
	audioTimers.RLock()
	s := audioTimers.byHandle[h]
	audioTimers.RUnlock()
	return s
}

// Miles preference 1 defaults to 64. The driver allocates the pool at 2100F746.
const milesSampleSlotCount = 64

type audioDriver struct {
	h              Driver
	dev            *openal.Device
	ctx            *openal.Context
	mu             sync.Mutex
	closing        bool
	outputPaused   bool
	mixer          *waveOutMixer
	mixLead        int
	sampleSlots    [milesSampleSlotCount]audioSampleSlot
	t              *time.Ticker
	stats          PlaybackStats
	decodePCM      []int16 // reused by sample and stream decoding under mu
	resampledPCM   []int16 // reused at the original WaveOut rate under mu
	channelPCM     []int16 // left and right stereo buffers, reused under mu
	directChannels int32
}

type audioSampleSlot struct {
	sample       *audioSample
	stream       *audioStream
	userWords    [8]uint32 // Miles 21010640 stores these in the driver slot at +0x7C.
	writtenWords uint8     // Go callers can distinguish a stored zero from an unset word.
}

type audioSampleBuf struct {
	buf []byte
	pos int
	end bool // Miles 2101017A and 210107CA maintain per-slot end markers.
}

type audioSampleOutput struct {
	source openal.Source
	hwbuf  openal.Buffers
	// Keep allocated IDs separate from the mutable recycling free list.
	ownedBuffers openal.Buffers
}

type audioSample struct {
	h      Sample
	d      *audioDriver
	status atomic.Uint32

	driverSlot int
	audioSampleOutput
	right       audioSampleOutput
	hwready     int
	volume, pan int

	bmu        sync.Mutex
	buffers    [2]audioSampleBuf
	current    byte
	lastReady  int8 // Miles 2101083E. -2 and -1 precede the first two slots.
	singleSlot bool // Miles 210105A8 uses one input slot when resuming a done sample.

	format       int32
	playbackRate uint32
	blockSize    uint32
	rateState    milesSampleRateState
	pendingPCM   []int16 // An unusually long decoded block can span output buffers.

	mixedPlayback *SamplePlayback
	mixedADPCM    milesADPCMState

	eob           func()
	eos           func()
	callbackOwner any // Scoped to the live handle.
}

// resetPlayback_21010140 applies Miles sample defaults before the handle is
// published or under the driver's lock. User data and output handles survive.
func (s *audioSample) resetPlayback_21010140() {
	s.bmu.Lock()
	s.buffers = [2]audioSampleBuf{1: {end: true}}
	s.current = 0
	s.lastReady = -2
	s.singleSlot = false
	s.eob, s.eos = nil, nil
	s.bmu.Unlock()

	s.format = SampleFormatMonoPCM8
	s.playbackRate = 11025
	s.blockSize = 256
	s.rateState = milesSampleRateState{}
	s.pendingPCM = nil
	s.mixedADPCM = milesADPCMState{}
	if s.mixedPlayback != nil {
		s.mixedPlayback = &SamplePlayback{driver: s.d}
	}
	s.volume, s.pan = 127, StereoSampleDefaultPan
	s.status.Store(SampleStatusDone)
}

func (s *audioSample) IsPlaying() bool {
	return s.status.Load() == SampleStatusPlaying
}

func (s *audioSample) notify(callback func()) {
	if callback != nil {
		s.d.mu.Unlock()
		defer s.d.mu.Lock()
		callback()
	}
}

func (s *audioSample) notifyEndCallbacks(completed int, ended bool) {
	for range completed {
		if s.status.Load() == sampleStatusFree {
			return
		}
		s.bmu.Lock()
		eob := s.eob
		s.bmu.Unlock()
		s.notify(eob)
	}
	if ended && s.status.Load() != sampleStatusFree {
		// The Miles mixer and explicit end both read EOS after EOB.
		s.bmu.Lock()
		eos := s.eos
		s.bmu.Unlock()
		s.notify(eos)
	}
}

func (s *audioSample) endInput_210105E0() {
	status := s.status.Load()
	if status == sampleStatusFree || status == SampleStatusDone {
		return
	}
	s.status.Store(SampleStatusDone)
	s.notifyEndCallbacks(1, true)
}

type audioStream struct {
	h Stream
	d *audioDriver

	driverSlot int
	audioSampleOutput
	hwready int

	status int
	eof    bool
	dialog bool

	dec   audioDecoder
	mixed *milesWaveStream
}

type audioTimer struct {
	h    Timer
	t    *time.Ticker
	dt   time.Duration
	f    func(u uint32)
	user uint32
}

func audioCheckError() bool {
	if err := openal.Err(); err != nil {
		audioLog.Println(err)
		return false
	}
	return true
}

func (s *audioSample) processedBuffers() int {
	// Movie playback uses GetSource to queue its own buffers. Only report the
	// effect buffers that this sample queued and still owns.
	processed := min(int(s.source.BuffersProcessed()), len(s.hwbuf)-s.hwready)
	if s.right.source != 0 {
		processed = min(processed, int(s.right.source.BuffersProcessed()))
	}
	return max(0, processed)
}

func (s *audioSample) unqueueBuffers(countPlayback bool) {
	processed := s.processedBuffers()
	if processed == 0 || !audioCheckError() {
		return
	}
	end := s.hwready + processed
	s.source.UnqueueBuffers(s.hwbuf[s.hwready:end])
	if s.right.source != 0 {
		s.right.source.UnqueueBuffers(s.right.hwbuf[s.hwready:end])
	}
	if !audioCheckError() {
		s.clearOutputQueue()
		return
	}
	if countPlayback {
		s.d.stats.SampleBuffersProcessed += uint64(processed)
	}
	s.hwready = end
}

func (s *audioSample) clearOutputQueue() {
	if s.right.source != 0 {
		openal.Sources{s.source, s.right.source}.Stop()
		s.right.clearQueue()
	} else {
		s.source.Stop()
	}
	s.audioSampleOutput.clearQueue()
	s.hwready = len(s.hwbuf)
}

func (o *audioSampleOutput) clearQueue() {
	o.source.Seti(openal.AlBuffer, 0)
	copy(o.hwbuf, o.ownedBuffers)
}

func (s *audioSample) outputPlaying() bool {
	return s.source.State() == openal.Playing || (s.right.source != 0 && s.right.source.State() == openal.Playing)
}

func newAudioSampleOutput(bufferCount int) audioSampleOutput {
	source := openal.NewSource()
	if !audioCheckError() {
		return audioSampleOutput{}
	}
	buffers := openal.NewBuffers(bufferCount)
	if !audioCheckError() {
		source.Delete()
		return audioSampleOutput{}
	}
	return audioSampleOutput{source: source, hwbuf: buffers, ownedBuffers: append(openal.Buffers(nil), buffers...)}
}

func (o *audioSampleOutput) close() {
	if o.source != 0 {
		o.source.Stop()
		o.source.Delete()
		o.ownedBuffers.Delete()
	}
}

func (s *audioStream) unqueueBuffers(countPlayback bool) {
	processed := int(s.source.Geti(openal.AlBuffersProcessed))
	if !audioCheckError() {
		return
	}
	if processed != 0 {
		s.source.UnqueueBuffers(s.hwbuf[s.hwready : s.hwready+processed])
		if !audioCheckError() {
			return
		}
		if countPlayback {
			s.d.stats.StreamBuffersProcessed += uint64(processed)
			if s.dialog {
				s.d.stats.DialogBuffersProcessed += uint64(processed)
			}
		}
	}
	s.hwready += processed
}

func (dig Driver) AllocateSample() Sample {
	return dig.allocateSample(false)
}

// AllocateMixedSample allocates a voice in the driver's shared Miles mixer.
func (dig Driver) AllocateMixedSample() Sample {
	return dig.allocateSample(true)
}

func (d *audioDriver) firstFreeSampleSlot_21012333() int {
	for i := range d.sampleSlots {
		if slot := &d.sampleSlots[i]; slot.sample == nil && slot.stream == nil {
			return i
		}
	}
	return -1
}

func (dig Driver) allocateSample(mixed bool) Sample {
	if useE2EMockAudio() {
		if useE2EAudioHandles() {
			handles.AssertValid(uintptr(dig))
		}
		h := handles.New()
		return Sample(h)
	}
	if audioDebug {
		audioLog.Println("AIL_allocate_sample_handle")
	}
	d := dig.get()
	if d == nil {
		return 0
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closing {
		return 0
	}
	slot := d.firstFreeSampleSlot_21012333()
	if slot == -1 {
		return 0
	}
	s := &audioSample{h: Sample(handles.New()), d: d, driverSlot: slot}
	s.resetPlayback_21010140()
	if mixed {
		if !d.openMixedOutput() {
			return 0
		}
		s.mixedPlayback = &SamplePlayback{driver: d}
	} else {
		s.audioSampleOutput = newAudioSampleOutput(4)
		if s.source == 0 {
			return 0
		}
		s.hwready = len(s.hwbuf)
	}

	d.sampleSlots[slot].sample = s

	audioSamples.Lock()
	audioSamples.byHandle[s.h] = s
	audioSamples.Unlock()
	return s.h
}

func (s Sample) Release() {
	if audioDebug {
		audioLog.Println("AIL_release_sample_handle")
	}
	v := s.get()
	if v == nil {
		return
	}

	v.d.mu.Lock()
	defer v.d.mu.Unlock()
	v.release_21010120()
}

func (s *audioSample) release_21010120() {
	slot := s.liveDriverSlot()
	if slot == nil {
		return
	}
	// GAME.EXE 0043EAF8 sets Miles preference 33. Release frees the slot
	// on that path. Explicit End and natural playback deliver EOB and EOS.
	audioSamples.Lock()
	delete(audioSamples.byHandle, s.h)
	audioSamples.Unlock()
	slot.sample = nil
	s.callbackOwner = nil
	s.status.Store(sampleStatusFree)
	if s.d.ctx != nil && s.mixedPlayback == nil {
		s.d.stats.SampleBuffersProcessed += uint64(s.processedBuffers())
		s.audioSampleOutput.close()
		s.right.close()
	}
}

func openAudio(path string) (*wavReader, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	default:
		return nil, fmt.Errorf("unsupported audio file format: %s", path)
	case ".wav":
		r, err := openWav(path)
		if err != nil {
			return nil, err
		}
		return r, nil
	}
}

func (dig Driver) OpenStream(name string) Stream {
	return dig.openStream(name, streamGeneric)
}

// OpenMusicStream uses the original Miles byte cursor for PCM and IMA WAV.
func (dig Driver) OpenMusicStream(name string) Stream {
	return dig.openStream(name, streamMusic)
}

// OpenDialogStream mixes dialogue with the other voices at the device rate.
func (dig Driver) OpenDialogStream(name string) Stream {
	return dig.openStream(name, streamDialog)
}

type streamPurpose uint8

const (
	streamGeneric streamPurpose = iota
	streamMusic
	streamDialog
)

func (dig Driver) openStream(name string, purpose streamPurpose) Stream {
	if audioDebug {
		audioLog.Println("AIL_open_stream")
	}
	if useE2EMockAudio() {
		if useE2EAudioHandles() {
			handles.AssertValid(uintptr(dig))
			if strings.HasPrefix(name, "dialog/") {
				audioLog.Printf("E2E stream driver handle ok: %#x (%q)", dig, name)
			}
		}
		h := handles.New()
		return Stream(h)
	}
	d := dig.get()
	if d == nil {
		return 0
	}

	s := &audioStream{d: d, h: Stream(handles.New()), status: SampleStatusDone}
	var err error
	var requested int
	switch purpose {
	case streamMusic:
		requested = milesMusicMemory_43D779
	case streamDialog:
		requested = milesDialogMemory_44D6F9
	}
	if requested != 0 && strings.EqualFold(filepath.Ext(name), ".wav") {
		s.mixed, err = openMilesWaveStream_2101FD40(d, name, requested)
	}
	if err == nil && s.mixed == nil {
		var wav *wavReader
		wav, err = openAudio(name)
		if err == nil {
			if purpose == streamDialog {
				s.mixed, err = newMilesMP3WaveStream(d, wav)
				if err != nil {
					wav.Close()
				}
			} else {
				s.dec = wav
			}
		}
	}
	if err != nil {
		audioLog.Printf("open stream %q: %v", name, err)
		return 0
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	slot := d.firstFreeSampleSlot_21012333()
	if d.closing || slot == -1 {
		s.closeInput()
		return 0
	}
	if s.mixed == nil {
		s.audioSampleOutput = newAudioSampleOutput(2)
		if s.source == 0 {
			s.closeInput()
			return 0
		}
		s.hwready = len(s.hwbuf)
	}

	if s.mixed != nil && !d.openMixedOutput() {
		s.closeInput()
		return 0
	}
	s.driverSlot = slot
	d.sampleSlots[slot].stream = s
	// Miles 2101FF31 writes the stream context to word 4. The Go stream
	// owns that context through the slot's stream reference.
	d.sampleSlots[slot].userWords[4] = 0
	d.sampleSlots[slot].writtenWords &^= 1 << 4
	d.stats.StreamsOpened++
	lowerName := strings.ToLower(filepath.ToSlash(name))
	if purpose == streamMusic || strings.HasPrefix(lowerName, "music/") {
		d.stats.MusicStreamsOpened++
	} else if (purpose == streamDialog || strings.HasPrefix(lowerName, "dialog/")) && filepath.Base(lowerName) != "empty.wav" {
		s.dialog = true
		d.stats.DialogStreamsOpened++
	}
	audioStreams.Lock()
	audioStreams.byHandle[s.h] = s
	audioStreams.Unlock()
	return s.h
}

func (s *audioStream) closeInput() {
	if s.mixed != nil {
		s.mixed.close()
	} else {
		s.dec.Close()
	}
}

func (h Stream) Close() error {
	if audioDebug {
		audioLog.Println("AIL_close_stream")
	}
	if useE2EMockAudio() {
		handles.AssertValid(uintptr(h))
		return nil
	}
	s := h.get()
	if s == nil {
		return nil
	}
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	s.close()
	return nil
}

// close releases the stream while holding its driver's lock.
func (s *audioStream) close() {
	slot := &s.d.sampleSlots[s.driverSlot]
	if slot.stream != s {
		return
	}
	audioStreams.Lock()
	delete(audioStreams.byHandle, s.h)
	audioStreams.Unlock()
	slot.stream = nil
	s.status = SampleStatusDone
	if s.mixed == nil {
		processed := uint64(s.source.BuffersProcessed())
		s.d.stats.StreamBuffersProcessed += processed
		if s.dialog {
			s.d.stats.DialogBuffersProcessed += processed
		}
		s.audioSampleOutput.close()
	}
	s.closeInput()
}

func RegisterTimer(f func(u uint32)) Timer {
	if audioDebug {
		audioLog.Println("AIL_register_timer")
	}
	if useE2EMockAudio() {
		h := handles.New()
		return Timer(h)
	}
	h := Timer(handles.New())
	t := &audioTimer{h: h, f: f}

	audioTimers.Lock()
	audioTimers.byHandle[h] = t
	audioTimers.Unlock()
	return h
}

func (h Timer) Release() {
	if audioDebug {
		audioLog.Println("AIL_release_timer_handle")
	}
	handles.AssertValid(uintptr(h))
	if t := audioTimers.byHandle[h]; t != nil {
		if t.t != nil {
			t.t.Stop()
		}
		delete(audioTimers.byHandle, h)
	}
}

func (h Sample) GetSource() *uint32 {
	if useE2EMockAudio() {
		return nil
	}
	s := h.get()
	if s == nil || s.source == 0 {
		return nil
	}
	return (*uint32)(&s.source)
}

func (h Sample) End() {
	if audioDebug {
		audioLog.Println("AIL_end_sample")
	}
	if useE2EMockAudio() {
		return
	}
	s := h.get()
	if s == nil {
		return
	}

	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	s.endInput_210105E0()
}

func (h Sample) Init() {
	if audioDebug {
		audioLog.Println("AIL_init_sample")
	}
	if useE2EMockAudio() {
		return
	}
	s := h.get()
	if s == nil {
		return
	}

	s.d.mu.Lock()
	defer s.d.mu.Unlock()

	s.resetPlayback_21010140()
	if s.mixedPlayback != nil {
		return
	}
	s.d.stats.SampleBuffersProcessed += uint64(s.processedBuffers())
	s.clearOutputQueue()
	s.source.Setf(openal.AlPitch, 1)
	if s.right.source != 0 {
		s.right.source.Setf(openal.AlPitch, 1)
	}
	s.applyOutputMix()
}

func LastError() string {
	if audioDebug {
		audioLog.Println("AIL_last_error")
	}
	return ""
}

func (h Sample) LoadBuffer(num uint32, buf []byte) {
	if audioDebug {
		audioLog.Printf("AIL_load_sample_buffer: [%d]", len(buf))
	}
	if useE2EMockAudio() {
		return
	}
	s := h.get()
	if s == nil {
		return
	}
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	s.bmu.Lock()
	defer s.bmu.Unlock()
	s.buffers[num] = audioSampleBuf{buf: buf, end: len(buf) == 0}
	if uint32(s.current) == num {
		s.pendingPCM = nil
		s.mixedADPCM = milesADPCMState{}
	}
	if len(buf) != 0 && !s.IsPlaying() {
		s.singleSlot = false
		s.status.Store(s.d.activeSampleStatus())
		if s.mixedPlayback != nil {
			s.mixedPlayback.finished = false
		}
	}
}

func (h Stream) Pause(pause bool) {
	if audioDebug {
		audioLog.Println("AIL_pause_stream")
	}
	if useE2EMockAudio() {
		return
	}
	s := h.get()
	if s == nil {
		return
	}
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	if pause {
		if s.status == SampleStatusPlaying {
			s.status = SampleStatusPaused
			// Miles 21020D00 stops filling this sample into the mix.
			// The fragments already submitted to the device still play.
			if s.mixed == nil {
				s.source.Pause()
			}
		}
		return
	}
	s.status = SampleStatusPlaying
	if s.mixed == nil && s.source.State() == openal.Paused {
		s.source.Play()
	}
}

func (h Sample) RegisterEOBCallback(f func()) {
	if audioDebug {
		audioLog.Println("AIL_register_EOB_callback")
	}
	if useE2EMockAudio() {
		return
	}
	s := h.get()
	if s == nil {
		return
	}
	s.bmu.Lock()
	defer s.bmu.Unlock()
	s.eob = f
}

func (h Sample) RegisterEOSCallback(f func()) {
	if audioDebug {
		audioLog.Println("AIL_register_EOS_callback")
	}
	if useE2EMockAudio() {
		return
	}
	s := h.get()
	if s == nil {
		return
	}
	s.bmu.Lock()
	defer s.bmu.Unlock()
	s.eos = f
}

func (h Sample) BufferReady() int {
	if audioDebug {
		audioLog.Println("AIL_sample_buffer_ready")
	}
	if useE2EMockAudio() {
		return -1
	}
	s := h.get()
	if s == nil {
		return -1
	}
	s.bmu.Lock()
	defer s.bmu.Unlock()
	switch s.lastReady {
	case -2:
		// The first streaming query clears the default end marker.
		s.buffers[1].end = false
		s.lastReady = -1
		return 0
	case -1:
		s.lastReady = int8(s.current)
		return 1
	}
	if s.lastReady == int8(s.current) {
		return -1
	}
	s.lastReady = int8(s.current)
	return int(s.current ^ 1)
}

func Serve() {
	if audioDebug {
		audioLog.Println("AIL_serve")
	}
	for _, d := range audioDrivers.byHandle {
		select {
		case <-d.t.C:
			d.doWork()
		default:
			d.mu.Lock()
			d.serviceMixedSamples()
			d.mu.Unlock()
		}
	}
	for _, t := range audioTimers.byHandle {
		select {
		case <-t.t.C:
			t.f(t.user)
			t.t.Reset(t.dt)
		default:
		}
	}
}

// SetBlockingWorkMixLead applies GAME.EXE 0043F140 and Miles 2100EDF3.
// Zero restores the normal lead while previously queued audio drains.
func (dig Driver) SetBlockingWorkMixLead(intervalMillis int) {
	d := dig.get()
	if d == nil {
		return
	}
	lead := intervalMillis / milesMixFragmentMillis
	if lead <= 0 {
		lead = DefaultMixLead
	}
	d.mu.Lock()
	d.mixLead = min(lead, milesMixRingSize-1)
	d.mu.Unlock()
}

func (h Sample) SetADPCMBlockSize(block uint32) {
	if audioDebug {
		audioLog.Println("AIL_set_sample_adpcm_block_size")
	}
	if useE2EMockAudio() {
		return
	}
	s := h.get()
	if s == nil {
		return
	}
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	s.blockSize = block
}

func (h Sample) SetPan(pan int) {
	if audioDebug {
		audioLog.Println("AIL_set_sample_pan")
	}
	if useE2EMockAudio() {
		return
	}
	s := h.get()
	if s == nil {
		return
	}
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	s.pan = min(127, max(0, pan))
	s.applyOutputMix()
}

func (h Sample) SetPlaybackRate(rate int) {
	if audioDebug {
		audioLog.Println("AIL_set_sample_playback_rate")
	}
	if useE2EMockAudio() {
		return
	}
	s := h.get()
	if s == nil {
		return
	}
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	s.playbackRate = uint32(rate)
}

func (h Sample) SetType(format int32, flags uint32) {
	if audioDebug {
		audioLog.Println("AIL_set_sample_type")
	}
	if useE2EMockAudio() {
		return
	}
	s := h.get()
	if s == nil {
		return
	}
	if flags != 0 {
		panic("abort")
	}
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	s.format = format
	if s.mixedPlayback != nil {
		return
	}
	if s.right.source == 0 {
		s.right = newAudioSampleOutput(4)
		if s.right.source != 0 {
			// Movies keep the original single, directly accessible source.
			// Typed samples use two stereo outputs with one speaker each.
			for _, source := range [...]openal.Source{s.source, s.right.source} {
				source.Set3f(openal.AlPosition, 0, 0, 0)
				if s.d.directChannels != 0 {
					const alDirectChannels = 0x1033
					source.Seti(alDirectChannels, s.d.directChannels)
				}
			}
			s.applyOutputMix()
		}
	}
}

func (h Sample) SetVolume(volume int) {
	if audioDebug {
		audioLog.Println("AIL_set_sample_volume")
	}
	if useE2EMockAudio() {
		return
	}
	s := h.get()
	if s == nil {
		return
	}
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	s.volume = min(127, max(0, volume))
	s.applyOutputMix()
}

func (s *audioSample) applyOutputMix() {
	if s.mixedPlayback != nil {
		return
	}
	if s.right.source != 0 {
		left, right := milesStereoGains_21010270(s.volume, s.pan)
		s.source.Setf(openal.AlGain, left)
		s.right.source.Setf(openal.AlGain, right)
		return
	}
	x := float32(s.pan-63) / 64
	s.source.Set3f(openal.AlPosition, x, 0, -float32(math.Sqrt(float64(1-x*x))))
	s.source.Setf(openal.AlGain, float32(s.volume)/127)
}

// OutputGains exposes the channel gains used by the playback backend.
// A single-source sample reports its source gain in the first result.
func (h Sample) OutputGains() (left, right float32) {
	if useE2EMockAudio() {
		return 0, 0
	}
	s := h.get()
	if s == nil {
		return 0, 0
	}
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	if s.mixedPlayback != nil {
		return milesStereoGains_21010270(s.volume, s.pan)
	}
	left = s.source.Getf(openal.AlGain)
	if s.right.source != 0 {
		right = s.right.source.Getf(openal.AlGain)
	}
	return left, right
}

func (h Stream) SetPosition(offset int) {
	if audioDebug {
		audioLog.Println("AIL_set_stream_position")
	}
	if useE2EMockAudio() {
		return
	}
	s := h.get()
	if s == nil {
		return
	}
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	if s.mixed != nil {
		s.mixed.setPosition_21020A10(offset)
		return
	}
	s.unqueueBuffers(true)
	s.source.Stop()
	s.unqueueBuffers(false)
	s.dec.Seek(offset)
	s.eof = false
}

func (h Stream) SetVolume(volume int) {
	if audioDebug {
		audioLog.Println("AIL_set_stream_volume", int(volume))
	}
	if useE2EMockAudio() {
		return
	}
	s := h.get()
	if s == nil {
		return
	}
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	if s.mixed != nil {
		s.mixed.voice.volume = min(127, max(0, volume))
	} else {
		s.source.Setf(openal.AlGain, float32(volume)/127.0)
	}
}

func (h Timer) SetFrequency(hertz uint) {
	if audioDebug {
		audioLog.Println("AIL_set_timer_frequency")
	}
	if useE2EMockAudio() {
		return
	}
	t := h.get()
	if t == nil {
		return
	}
	t.dt = time.Duration(1000.0/float32(hertz)) * time.Millisecond
}

func (h Stream) Start() {
	if audioDebug {
		audioLog.Println("AIL_start_stream")
	}
	if useE2EMockAudio() {
		return
	}
	s := h.get()
	if s == nil {
		return
	}
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	s.status = SampleStatusPlaying
}

func (h Timer) Start() {
	if audioDebug {
		audioLog.Println("AIL_start_timer")
	}
	if useE2EMockAudio() {
		return
	}
	t := h.get()
	if t == nil {
		return
	}
	if t.t != nil {
		t.t.Stop()
	}
	t.t = time.NewTicker(t.dt)
}

func Startup() int {
	if audioDebug {
		audioLog.Println("AIL_startup")
	}
	return -1
}

func Shutdown() {
	if audioDebug {
		audioLog.Println("AIL_shutdown")
	}
	if useE2EMockAudio() {
		return
	}
	audioTimers.Lock()
	for h, t := range audioTimers.byHandle {
		if t.t != nil {
			t.t.Stop()
		}
		delete(audioTimers.byHandle, h)
	}
	audioTimers.Unlock()
	audioDrivers.RLock()
	drivers := make([]Driver, 0, len(audioDrivers.byHandle))
	for h := range audioDrivers.byHandle {
		drivers = append(drivers, h)
	}
	audioDrivers.RUnlock()
	for _, h := range drivers {
		_ = h.Close()
	}
}

func (h Sample) Stop() {
	if audioDebug {
		audioLog.Println("AIL_stop_sample")
	}
	if useE2EMockAudio() {
		return
	}
	s := h.get()
	if s == nil {
		return
	}
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	// Miles 21010560 pauses input while already mixed sound plays out.
	s.status.CompareAndSwap(SampleStatusPlaying, SampleStatusPaused)
}

func (h Sample) Resume() {
	if audioDebug {
		audioLog.Println("AIL_resume_sample")
	}
	if useE2EMockAudio() {
		return
	}
	s := h.get()
	if s == nil {
		return
	}
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	switch s.status.Load() {
	case SampleStatusDone:
		slot := &s.buffers[s.current]
		if len(slot.buf) == 0 && slot.pos == 0 {
			return
		}
		s.singleSlot = true
	case SampleStatusPaused:
	default:
		return
	}
	s.status.Store(s.d.activeSampleStatus())
}

func (h Sample) Status() int {
	if useE2EMockAudio() {
		return SampleStatusDone
	}
	s := h.get()
	if s == nil {
		return SampleStatusDone
	}
	status := s.status.Load()
	// Keep the voice reserved until OpenAL has rendered its queued tail.
	if status == SampleStatusDone && s.source != 0 && s.outputPlaying() {
		return SampleStatusPlaying
	}
	return int(status)
}

func (h Timer) Stop() {
	if audioDebug {
		audioLog.Println("AIL_stop_timer")
	}
	if useE2EMockAudio() {
		return
	}
	t := h.get()
	if t == nil {
		return
	}
	if t.t != nil {
		t.t.Stop()
	}
}

// Position returns the Miles byte cursor for input on the shared mixer.
// Streams with separate OpenAL sources report a decoded PCM frame position.
func (h Stream) Position() int {
	if audioDebug {
		audioLog.Println("AIL_stream_position")
	}
	if useE2EMockAudio() {
		return -1
	}
	s := h.get()
	if s == nil {
		return -1
	}
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	if s.mixed != nil {
		return s.mixed.position_21020BE0()
	}
	return s.dec.Position()
}

func (h Stream) Status() int {
	if useE2EMockAudio() {
		return SampleStatusDone
	}
	s := h.get()
	if s == nil {
		return SampleStatusDone
	}
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	return s.status
}

func (d *audioDriver) activeSampleStatus() uint32 {
	if d.outputPaused {
		return SampleStatusDeviceReleased
	}
	return SampleStatusPlaying
}

// SetPlaybackPaused suspends the device and releases the Miles output queues.
func (dig Driver) SetPlaybackPaused(paused bool) bool {
	// Closing removes the driver from this map before destroying its device.
	audioDrivers.RLock()
	defer audioDrivers.RUnlock()
	d := audioDrivers.byHandle[dig]
	if d == nil {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.outputPaused == paused {
		return true
	}
	if !d.dev.SetPlaybackPaused(paused) {
		return false
	}
	d.outputPaused = paused
	// Miles 2100FF2C and 21010055 move only device-owned playing voices.
	from, to := uint32(SampleStatusDeviceReleased), uint32(SampleStatusPlaying)
	if paused {
		from, to = to, from
		// Miles 2100FEF8–2100FF8B releases the old output. The sample
		// cursors already reflect what the mixer submitted to that ring.
		d.discardMixedOutput()
	}
	for i := range d.sampleSlots {
		if s := d.sampleSlots[i].sample; s != nil {
			s.status.CompareAndSwap(from, to)
		}
	}
	return true
}

func (dig Driver) Close() error {
	if audioDebug {
		audioLog.Println("AIL_waveOutClose")
	}
	if useE2EMockAudio() || dig == 0 {
		return nil
	}
	handles.AssertValid(uintptr(dig))
	audioDrivers.Lock()
	d := audioDrivers.byHandle[dig]
	delete(audioDrivers.byHandle, dig)
	audioDrivers.Unlock()
	if d == nil {
		return nil
	}
	if d.t != nil {
		d.t.Stop()
	}
	d.mu.Lock()
	d.closing = true
	// All sources belong to this context. Release them before destroying it.
	d.ctx.Activate()
	for i := range d.sampleSlots {
		slot := &d.sampleSlots[i]
		if s := slot.sample; s != nil {
			s.release_21010120()
		}
		if s := slot.stream; s != nil {
			s.close()
		}
	}
	if d.mixer != nil {
		d.mixer.output.close()
		d.mixer = nil
	}
	ctx := d.ctx
	d.ctx = nil
	d.mu.Unlock()
	openal.NullContext.Activate()
	ctx.Destroy()
	if !d.dev.CloseDevice() {
		return fmt.Errorf("cannot close OpenAL playback device")
	}
	return nil
}

func (s *audioSample) inputChunkSize(remaining int) int {
	if s.format&SampleFormatADPCM != 0 {
		return int(s.blockSize)
	}
	frameBytes := 1
	if s.format&SampleFormatStereo != 0 {
		frameBytes *= 2
	}
	if s.format&SampleFormat16Bit != 0 {
		frameBytes *= 2
	}
	// Keep decoded PCM submissions bounded and allow several chunks to
	// remain queued between calls to the 20 Hz AIL service.
	frames := int(max(1, min(s.playbackRate/50, 4096)))
	return min(remaining/frameBytes, frames) * frameBytes
}

func (s *audioSample) queueSampleInput(data []byte, terminal bool) bool {
	decoded := s.d.decodePCM[:0]
	stereo := s.format&SampleFormatStereo != 0
	switch {
	case s.format&SampleFormatADPCM == 0:
		decoded = decodeSamplePCM_2101D651(decoded, data, s.format&SampleFormat16Bit != 0)
	case stereo:
		decoded = decodeADPCMStereo(decoded, data)
	default:
		decoded = decodeADPCMMono(decoded, data)
	}
	s.d.decodePCM = decoded
	consumed, ok := s.queueResampledPCM(decoded, terminal)
	if !ok {
		return false
	}
	if consumed < len(decoded) {
		s.pendingPCM = append(s.pendingPCM[:0], decoded[consumed:]...)
	}
	return true
}

func (s *audioSample) queueResampledPCM(decoded []int16, terminal bool) (int, bool) {
	pcm, consumed := decoded, len(decoded)
	rateState := s.rateState
	if s.playbackRate != milesPlaybackRate_431212 {
		channels := 1
		if s.format&SampleFormatStereo != 0 {
			channels = 2
		}
		// Bound work and memory even for very low input rates. For normal bank
		// samples each decoded block completes in one output buffer.
		const maxOutputFrames = 16 * 1024
		size := maxOutputFrames * channels
		if cap(s.d.resampledPCM) < size {
			s.d.resampledPCM = make([]int16, size)
		}
		dst := s.d.resampledPCM[:size]
		stereoPCM8 := channels == 2 && s.format&(SampleFormatADPCM|SampleFormat16Bit) == 0
		var written int
		written, consumed = rateState.renderPCM_2101D651(dst, decoded, channels, s.playbackRate, stereoPCM8)
		pcm = dst[:written]
	}
	if !s.queueSamplePCM(pcm, terminal && consumed == len(decoded)) {
		return 0, false
	}
	s.rateState = rateState
	return consumed, true
}

func (s *audioSample) queueSamplePCM(decoded []int16, terminal bool) bool {
	if len(decoded) == 0 {
		return false
	}
	format := openal.FormatMono16
	channels := 1
	if s.format&SampleFormatStereo != 0 {
		format = openal.FormatStereo16
		channels = 2
	}
	if terminal {
		// OpenAL can extend the last frame through the end of a rendering
		// block. Miles stops adding to the shared buffer when input ends.
		var silence [2]int16
		decoded = append(decoded, silence[:channels]...)
	}
	var right []int16
	if s.right.source != 0 {
		decoded, right = s.splitSpeakerPCM(decoded)
		format = openal.FormatStereo16
	}
	slot := s.hwready - 1
	// OpenAL requires a single rate for every buffer queued on a source.
	s.hwbuf[slot].SetDataInt16(format, decoded, milesPlaybackRate_431212)
	if right != nil {
		s.right.hwbuf[slot].SetDataInt16(format, right, milesPlaybackRate_431212)
	}
	if !audioCheckError() {
		return false
	}
	s.source.QueueBuffer(s.hwbuf[slot])
	if right != nil {
		s.right.source.QueueBuffer(s.right.hwbuf[slot])
	}
	if !audioCheckError() {
		s.clearOutputQueue()
		return false
	}
	s.hwready = slot
	s.d.stats.SampleBuffersQueued++
	if !s.outputPlaying() {
		if s.right.source != 0 {
			openal.Sources{s.source, s.right.source}.Play()
		} else {
			s.source.Play()
		}
	}
	return true
}

func (s *audioSample) splitSpeakerPCM(decoded []int16) (left, right []int16) {
	channels := 1
	if s.format&SampleFormatStereo != 0 {
		channels = 2
	}
	samples := 2 * len(decoded) / channels
	if cap(s.d.channelPCM) < 2*samples {
		s.d.channelPCM = make([]int16, 2*samples)
	}
	left, right = s.d.channelPCM[:samples], s.d.channelPCM[samples:2*samples]
	for i, j := 0, 0; i < len(decoded); i, j = i+channels, j+2 {
		left[j], left[j+1] = decoded[i], 0
		right[j], right[j+1] = 0, decoded[i+channels-1]
	}
	return left, right
}

func (s *audioSample) endsAfterCurrentBuffer() bool {
	return s.singleSlot || s.buffers[s.current^1].end
}

func (s *audioSample) work() {
	if !s.IsPlaying() {
		return
	}

	s.bmu.Lock()
	s.unqueueBuffers(true)

	var completed int
	ended := false
	for s.hwready != 0 {
		buf := &s.buffers[s.current]
		if len(s.pendingPCM) != 0 {
			terminal := len(buf.buf) == 0 && s.endsAfterCurrentBuffer()
			consumed, ok := s.queueResampledPCM(s.pendingPCM, terminal)
			if !ok {
				ended = true
				break
			}
			s.pendingPCM = s.pendingPCM[consumed:]
			continue
		}
		if len(buf.buf) == 0 {
			// Miles 2100E81D inspects the alternate slot after finishing
			// the current one. Missing input stalls without reporting EOS.
			completed++
			next := s.current ^ 1
			alternate := &s.buffers[next]
			if s.endsAfterCurrentBuffer() {
				ended = true
				break
			}
			if len(alternate.buf) == 0 || alternate.pos != 0 {
				break
			}
			s.current = next
			continue
		}
		remaining := len(buf.buf) - buf.pos
		size := s.inputChunkSize(remaining)
		if size <= 0 || size > remaining {
			// A truncated frame or ADPCM block cannot produce a
			// complete input unit for the mixer.
			buf.pos = len(buf.buf)
			buf.buf = nil
			continue
		}
		terminal := size == remaining && s.endsAfterCurrentBuffer()
		if !s.queueSampleInput(buf.buf[buf.pos:buf.pos+size], terminal) {
			ended = true
			break
		}
		buf.pos += size

		if buf.pos >= len(buf.buf) {
			// The encoded bytes can be discarded. Miles resume still
			// distinguishes a consumed slot from an unsubmitted one.
			buf.buf = nil
		}
	}
	if ended {
		s.status.Store(SampleStatusDone)
	}
	s.bmu.Unlock()

	// Miles 2100E8CA and 2100E8F5 deliver callbacks after mixing the span.
	s.notifyEndCallbacks(completed, ended)
}

func (s *audioStream) work() {
	if s.status != SampleStatusPlaying {
		return
	}
	channels := s.dec.Channels()
	sampleRate := s.dec.SampleRate()
	minSamples := sampleRate * channels / 10
	format := openal.FormatStereo16
	if channels == 1 {
		format = openal.FormatMono16
	}

	s.unqueueBuffers(true)

	for s.hwready != 0 && !s.eof {
		pcm := s.decodeBatch(minSamples)
		if len(pcm) == 0 {
			break
		}

		s.hwready--

		s.hwbuf[s.hwready].SetDataInt16(format, pcm, int32(sampleRate))
		if !audioCheckError() {
			s.hwready++
			return
		}
		s.source.QueueBuffer(s.hwbuf[s.hwready])
		if !audioCheckError() {
			s.hwready++
			return
		}
		s.d.stats.StreamBuffersQueued++
		if s.dialog {
			s.d.stats.DialogBuffersQueued++
		}
	}
	// Decoder EOF does not mean playback has finished: the final buffers still
	// need to play, including clips shorter than a single decode batch.
	if s.hwready != len(s.hwbuf) && s.source.State() != openal.Playing {
		s.source.Play()
	} else if s.eof && s.hwready == len(s.hwbuf) {
		s.status = SampleStatusDone
	}
}

func (s *audioStream) decodeBatch(minSamples int) []int16 {
	// Queue about 100 ms for streams using a decoded codec.
	const scratchSamples = 16 * 1024 * 3
	if cap(s.d.decodePCM) < scratchSamples {
		s.d.decodePCM = make([]int16, scratchSamples)
	}
	buffer := s.d.decodePCM[:scratchSamples:scratchSamples]
	offset := 0
	for offset < minSamples {
		samples, ok := s.dec.Decode(buffer[offset : minSamples*2])
		if !ok {
			s.eof = true
		}
		if samples == 0 {
			break
		}
		offset += samples
	}
	return buffer[:offset]
}

func (d *audioDriver) doWork() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.outputPaused {
		return
	}
	d.serviceMixedSamples()
	// Callbacks may allocate or release later slots in this mixing pass.
	for i := range d.sampleSlots {
		slot := &d.sampleSlots[i]
		if s := slot.sample; s != nil && s.mixedPlayback == nil {
			s.work()
			continue
		}
		if s := slot.stream; s != nil && s.mixed == nil {
			s.work()
		}
	}
}

func WaveOutOpen() Driver {
	if audioDebug {
		audioLog.Println("AIL_waveOutOpen")
	}
	if useE2EMockAudio() {
		if useE2EAudioHandles() {
			return Driver(handles.New())
		}
		return 0
	}
	h := Driver(handles.New())

	d := &audioDriver{h: h, mixLead: DefaultMixLead}
	d.dev = openal.OpenDevice("")
	if d.dev == nil {
		if err := openal.Err(); err != nil {
			audioLog.Println("error opening device:", err)
		} else {
			audioLog.Println("cannot open device")
		}
		return 0
	}
	audioLog.Println("device ok")
	d.ctx = d.dev.CreateContext()
	if d.ctx == nil {
		if err := d.dev.Err(); err != nil {
			audioLog.Println("error creating context:", err)
		} else {
			audioLog.Println("cannot create context")
		}
		d.dev.CloseDevice()
		return 0
	}
	audioLog.Println("context ok")
	if !d.ctx.Activate() {
		audioLog.Println("error activating context:", d.dev.Err())
		d.ctx.Destroy()
		d.dev.CloseDevice()
		return 0
	}

	openal.Listener{}.Setf(openal.AlGain, 1)
	openal.Listener{}.Setfv(openal.AlPosition, []float32{0, 0, 0})
	if openal.IsExtensionPresent("AL_SOFT_direct_channels_remix") {
		d.directChannels = 2 // AL_REMIX_UNMATCHED_SOFT
	} else if openal.IsExtensionPresent("AL_SOFT_direct_channels") {
		d.directChannels = 1 // AL_DROP_UNMATCHED_SOFT
	}
	d.t = time.NewTicker(time.Second / 20)

	audioDrivers.Lock()
	audioDrivers.byHandle[h] = d
	audioDrivers.Unlock()

	return h
}
