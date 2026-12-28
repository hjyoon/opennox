package opennox

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/log"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/legacy/timer"
)

const (
	nativeAudioVoiceCount  = 16 // GAME.EXE 0043124F allocates the effect voices.
	nativeSoundDefCount    = 1024
	nativeSoundSampleLimit = 32 // PE32 definition +0x80 holds 32 sample indices.
	audioDistanceScale     = 15 // GAME.EXE 00452A31 stores the scaled AVNT distance.
)

var (
	audioEffectsLog   = log.New("audio-effects")
	audioEffectsDebug = os.Getenv("NOX_DEBUG_AUDIO") == "true"
	nativeAudioFX     nativeAudioEffectsState
)

type nativeAudioBankEntry struct {
	name           string
	sampleRate     uint32
	formatFlags    uint32
	adpcmBlockSize uint32
	data           []byte
	cached         *nativeAudioCachedSample
}

func (e *nativeAudioBankEntry) playable() bool {
	return e != nil && len(e.data) != 0 && (e.formatFlags&sound.BankFormatADPCM == 0 || e.adpcmBlockSize != 0)
}

type nativeAudioBank struct {
	entries       map[string]*nativeAudioBankEntry
	data          []byte
	waveDirectory string
	cache         nativeAudioSampleCache
}

func (bank *nativeAudioBank) lookupSample_486A10(name string) *nativeAudioBankEntry {
	return bank.entries[legacycrt.ASCIINameKey_407B00(name)]
}

func loadNativeAudioBank(base string) (*nativeAudioBank, error) {
	if i := strings.LastIndexByte(base, '.'); i >= 0 {
		base = base[:i]
	}
	idx, err := readNativeAudioFile(base + ".idx")
	if err != nil {
		return nil, err
	}
	bag, err := readNativeAudioFile(base + ".bag")
	if err != nil {
		return nil, err
	}
	bank, err := parseNativeAudioBank(idx, bag)
	if err != nil {
		return nil, err
	}
	// GAME.EXE 004310DD passes "audio" as the override directory.
	dir := filepath.Join(filepath.Dir(base), "audio")
	if info, err := ifs.Stat(dir); err == nil && info.IsDir() {
		bank.waveDirectory = dir
	}
	return bank, nil
}

func readNativeAudioFile(path string) ([]byte, error) {
	f, err := ifs.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return b, nil
}

func parseNativeAudioBank(idx, bag []byte) (*nativeAudioBank, error) {
	if len(idx) < sound.BankIndexHeaderSize {
		return nil, fmt.Errorf("audio index header is truncated")
	}
	signature := idx[:sound.BankIndexVersionOffset]
	if string(signature) != sound.BankIndexSignature {
		return nil, fmt.Errorf("unexpected audio index signature %q", signature)
	}
	version := binary.LittleEndian.Uint32(idx[sound.BankIndexVersionOffset:])
	recordSize := uint64(0)
	switch version {
	case sound.BankIndexVersion1:
		recordSize = sound.BankIndexEntrySize1
	case sound.BankIndexVersion2:
		recordSize = sound.BankIndexEntrySize2
	default:
		return nil, fmt.Errorf("unsupported audio index version %d", version)
	}
	count := uint64(binary.LittleEndian.Uint32(idx[sound.BankIndexCountOffset:]))
	want := sound.BankIndexHeaderSize + count*recordSize
	if want > uint64(len(idx)) {
		return nil, fmt.Errorf("audio index records are truncated: need %d bytes, have %d", want, len(idx))
	}

	bank := &nativeAudioBank{
		entries: make(map[string]*nativeAudioBankEntry, int(count)),
		data:    bag,
	}
	for i := uint64(0); i < count; i++ {
		recordOffset := sound.BankIndexHeaderSize + i*recordSize
		record := sound.DecodeBankIndexEntry(idx[recordOffset : recordOffset+recordSize])
		name := record.Name()
		if name == "" {
			return nil, fmt.Errorf("audio index record %d has an empty name", i)
		}
		dataOff := uint64(record.BagOffset)
		dataSize := uint64(record.PayloadSize)
		dataEnd := dataOff + dataSize
		if dataEnd < dataOff || dataEnd > uint64(len(bag)) {
			return nil, fmt.Errorf("audio sample %q points outside the bag", name)
		}
		entry := &nativeAudioBankEntry{
			name:           name,
			sampleRate:     record.SampleRate,
			formatFlags:    record.FormatFlags,
			adpcmBlockSize: record.ADPCMBlockSize,
			data:           bag[dataOff:dataEnd],
		}
		if entry.formatFlags&sound.BankFormatADPCM != 0 {
			if entry.adpcmBlockSize == 0 || dataSize%uint64(entry.adpcmBlockSize) != 0 {
				return nil, fmt.Errorf("audio sample %q has invalid ADPCM block size %d", name, entry.adpcmBlockSize)
			}
		}
		bank.entries[legacycrt.ASCIINameKey_407B00(name)] = entry
	}
	return bank, nil
}

type nativeSoundDef struct {
	enabled             bool
	playbackFlags       uint8
	hearingFlags        int16
	volume              uint32
	audibleRadius       int // PE32 sound definition +0x40. Read by GAME.EXE 004522B0.
	voicePriorityClass  int8
	maxConcurrentEvents uint8 // PE32 definition +0x38. The limit for instances of the same sound.
	maxLoopCycles       uint8 // PE32 definition +0x3C. The limit for complete loop cycles.
	pitchMin            int8
	pitchMax            int8
	delayMin            uint32
	delayMax            uint32
	sampleIDs           []string
}

func defaultNativeSoundDef() nativeSoundDef {
	return nativeSoundDef{
		volume:             0x4000,
		audibleRadius:      600,
		voicePriorityClass: 1,
	}
}

type nativeAudioEffectsState struct {
	mu       sync.Mutex
	bank     *nativeAudioBank
	defs     [nativeSoundDefCount]nativeSoundDef
	voices   []ail.Sample
	driver   ail.Driver
	voiceMix map[ail.Sample]nativeAudioVoiceMix
	events   []*nativeAudioEffectEvent
	ambient  map[*client.Drawable]*nativeAudioEffectEvent
	sequence uint32
	// GAME.EXE 006D3880 supplies the event context's dynamic master gain.
	eventMasterVolume timer.Timer
}

type nativeAudioVoiceMix struct {
	priority  int32
	mixedGain uint32 // Current 16.16 gain, corresponding to the PE32 voice at +0xB4.
	samplePan int
	reserved  bool
}

func (s *nativeAudioEffectsState) init(driver ail.Driver, base string) error {
	s.close()
	bank, err := loadNativeAudioBank(base)
	if err != nil {
		return err
	}
	voices := make([]ail.Sample, 0, nativeAudioVoiceCount)
	for len(voices) < nativeAudioVoiceCount {
		h := driver.AllocateMixedSample()
		if h == 0 {
			for _, allocated := range voices {
				allocated.Release()
			}
			return fmt.Errorf("allocate audio voice %d of %d", len(voices)+1, nativeAudioVoiceCount)
		}
		voices = append(voices, h)
	}
	s.mu.Lock()
	s.bank = bank
	s.voices = voices
	s.driver = driver
	s.sequence = 0
	s.resetDefsLocked()
	s.mu.Unlock()
	audioEffectsLog.Printf("loaded %d samples and allocated %d voices", len(bank.entries), len(voices))
	return nil
}

func (s *nativeAudioEffectsState) close() {
	s.mu.Lock()
	driver := s.driver
	voices := s.voices
	s.driver = 0
	s.voices = nil
	s.voiceMix = nil
	s.bank = nil
	for _, event := range s.events {
		event.sequence.releaseBatch_451F90()
	}
	s.events = nil
	s.ambient = nil
	s.eventMasterVolume = timer.Timer{}
	s.mu.Unlock()
	for _, h := range voices {
		h.Release()
	}
	driver.FlushMixedOutput()
}

func (s *nativeAudioEffectsState) stopPlayback() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, voice := range s.voices {
		voice.Init()
	}
	s.driver.FlushMixedOutput()
	for _, event := range s.events {
		event.sequence.releaseBatch_451F90()
	}
	clear(s.events)
	s.events = s.events[:0]
	clear(s.voiceMix)
	// The audio timer still runs while the world is hidden by a briefing.
	clear(s.ambient)
}

func (s *nativeAudioEffectsState) resetDefs() {
	legacy.Game2AudioResetDefinitions()
	s.mu.Lock()
	s.resetDefsLocked()
	s.mu.Unlock()
}

func (s *nativeAudioEffectsState) resetDefsLocked() {
	for i := len(s.events) - 1; i >= 0; i-- {
		event := s.events[i]
		def := &event.sequence.def
		if event.ambientOwner != nil || event.phase != audioEventPlaying ||
			def.playbackFlags&(sound.EventPlaySampleSequence|sound.EventRepeatSequence|sound.EventUseSampleDelay) != 0 ||
			def.delayMax >= sound.EventBufferDelayBoundaryMillis {
			s.removeAudioEventLocked(i)
		}
	}
	clear(s.ambient)
	for i := range s.defs {
		s.defs[i] = defaultNativeSoundDef()
	}
}

func (s *nativeAudioEffectsState) readAUD(f *binfile.MemFile) error {
	input := f.Data()
	s.mu.Lock()
	n, records, err := s.parseAUDLocked(input)
	s.mu.Unlock()
	if err == nil {
		if mirrored, mirrorErr := legacy.Game2AudioReadAUDData(input[:n]); mirrorErr != nil {
			err = mirrorErr
		} else if mirrored != 0 && mirrored != n {
			err = fmt.Errorf("AUD event cursor %d != platform cursor %d", mirrored, n)
		}
	}
	f.Skip(n)
	if err == nil && audioEffectsDebug {
		audioEffectsLog.Printf("loaded %d AUD definitions", records)
	}
	return err
}

func (s *nativeAudioEffectsState) readAVNT(f *binfile.MemFile) error {
	input := f.Data()
	s.mu.Lock()
	n, err := s.parseAVNTLocked(input)
	s.mu.Unlock()
	if err == nil {
		if mirrored, mirrorErr := legacy.Game2AudioReadAVNTData(input[:n]); mirrorErr != nil {
			err = mirrorErr
		} else if mirrored != 0 && mirrored != n {
			err = fmt.Errorf("AVNT event cursor %d != platform cursor %d", mirrored, n)
		}
	}
	f.Skip(n)
	return err
}

func (s *nativeAudioEffectsState) parseAUDLocked(data []byte) (int, int, error) {
	r := nativeAudioDefDecoder{data: data}
	count, err := r.i32()
	if err != nil {
		return r.off, 0, err
	}
	if count <= 0 {
		return r.off, 0, nil
	}
	for i := 0; i < int(count); i++ {
		name, err := r.string8()
		if err != nil {
			return r.off, i, fmt.Errorf("AUD record %d name: %w", i, err)
		}
		id, known := resolveAudioEventName_40AF50(name)
		def := defaultNativeSoundDef()
		if known && s.defs[id].enabled {
			// The original retains fields outside the AUD record. At 00452C61
			// a non-positive distance also leaves the existing radius intact.
			def = s.defs[id]
		}
		def.playbackFlags = sound.EventRandomSampleOrder
		if def.hearingFlags, err = r.i16(); err != nil {
			return r.off, i, fmt.Errorf("AUD record %q priority: %w", name, err)
		}
		volume, err := r.u8()
		if err != nil {
			return r.off, i, fmt.Errorf("AUD record %q volume: %w", name, err)
		}
		def.volume = 163 * uint32(volume)
		distanceUnits, err := r.i16()
		if err != nil {
			return r.off, i, fmt.Errorf("AUD record %q distance: %w", name, err)
		}
		if distanceUnits > 0 {
			def.audibleRadius = audioDistanceScale * int(distanceUnits)
		}
		if def.maxConcurrentEvents, err = r.u8(); err != nil {
			return r.off, i, fmt.Errorf("AUD record %q field14: %w", name, err)
		}
		if def.pitchMin, err = r.i8(); err != nil {
			return r.off, i, fmt.Errorf("AUD record %q minimum pitch: %w", name, err)
		}
		if def.pitchMax, err = r.i8(); err != nil {
			return r.off, i, fmt.Errorf("AUD record %q maximum pitch: %w", name, err)
		}
		voicePriorityClass, err := r.i8()
		if err != nil {
			return r.off, i, fmt.Errorf("AUD record %q mode: %w", name, err)
		}
		def.voicePriorityClass = voicePriorityClass
		if voicePriorityClass >= 3 {
			return r.off, i, fmt.Errorf("AUD record %q has unsupported mode %d", name, voicePriorityClass)
		}
		def.sampleIDs, err = s.readAudioSampleList_45290F(&r, nil, true)
		if err != nil {
			return r.off, i, fmt.Errorf("AUD record %q sample: %w", name, err)
		}
		def.enabled = true
		if known {
			s.defs[id] = def
		}
	}
	return r.off, int(count), nil
}

func (s *nativeAudioEffectsState) parseAVNTLocked(data []byte) (int, error) {
	r := nativeAudioDefDecoder{data: data}
	name, err := r.string8()
	if err != nil {
		return r.off, fmt.Errorf("AVNT name: %w", err)
	}
	id, update := resolveAudioEventName_40AF50(name)
	def := defaultNativeSoundDef()
	if update {
		def = s.defs[id]
	}
	for {
		property, err := r.u8()
		if err != nil {
			return r.off, fmt.Errorf("AVNT %q property: %w", name, err)
		}
		switch property {
		case sound.AVNTEnd:
			if update {
				def.enabled = true
				s.defs[id] = def
			}
			return r.off, nil
		case sound.AVNTVoicePriorityClass:
			v, err := r.i8()
			if err != nil {
				return r.off, err
			}
			def.voicePriorityClass = v
		case sound.AVNTPlaybackFlags:
			v, err := r.u8()
			if err != nil {
				return r.off, err
			}
			def.playbackFlags = v
		case sound.AVNTVolumePercent:
			v, err := r.u8()
			if err != nil {
				return r.off, err
			}
			def.volume = 163 * uint32(v)
		case sound.AVNTConcurrentEventLimit:
			v, err := r.u8()
			if err != nil {
				return r.off, err
			}
			def.maxConcurrentEvents = v
		case sound.AVNTLoopCycleLimit:
			v, err := r.u8()
			if err != nil {
				return r.off, err
			}
			def.maxLoopCycles = v
		case sound.AVNTPitchRange:
			if def.pitchMin, err = r.i8(); err != nil {
				return r.off, err
			}
			if def.pitchMax, err = r.i8(); err != nil {
				return r.off, err
			}
		case sound.AVNTSampleList:
			if def.sampleIDs, err = s.readAudioSampleList_45290F(&r, def.sampleIDs[:0], false); err != nil {
				return r.off, err
			}
		case sound.AVNTSampleDelayRange:
			if def.delayMin, err = r.u32(); err != nil {
				return r.off, err
			}
			if def.delayMax, err = r.u32(); err != nil {
				return r.off, err
			}
		case sound.AVNTAudibleDistance:
			v, err := r.i16()
			if err != nil {
				return r.off, err
			}
			if v > 0 {
				def.audibleRadius = audioDistanceScale * int(v)
			}
		case sound.AVNTHearingFlags:
			if def.hearingFlags, err = r.i16(); err != nil {
				return r.off, err
			}
		default:
			return r.off, fmt.Errorf("AVNT %q has unknown property %d", name, property)
		}
	}
}

// A zero length ends the list. Each nonzero entry is consumed in full before
// the bank receives its C-string name. AUD 00452CD5 also strips the extension.
func (s *nativeAudioEffectsState) readAudioSampleList_45290F(r *nativeAudioDefDecoder, samples []string, stripExtension bool) ([]string, error) {
	for {
		name, err := r.string8()
		if err != nil || name == "" {
			return samples, err
		}
		if len(samples) >= nativeSoundSampleLimit {
			continue
		}
		name, _, _ = strings.Cut(name, "\x00")
		if stripExtension {
			if ext := strings.LastIndexByte(name, '.'); ext >= 0 {
				name = name[:ext]
			}
		}
		if name == "" || s.bank != nil && s.bank.lookupSample_486A10(name) == nil {
			continue
		}
		samples = append(samples, name)
	}
}

func resolveAudioEventName_40AF50(name string) (int, bool) {
	id := int(sound.ByLegacyName_40AF50(name))
	return id, id > 0 && id < nativeSoundDefCount
}

type nativeAudioDefDecoder struct {
	data []byte
	off  int
}

func (r *nativeAudioDefDecoder) take(n int) ([]byte, error) {
	if n < 0 || n > len(r.data)-r.off {
		return nil, io.ErrUnexpectedEOF
	}
	b := r.data[r.off : r.off+n]
	r.off += n
	return b, nil
}

func (r *nativeAudioDefDecoder) u8() (uint8, error) {
	b, err := r.take(1)
	if err != nil {
		return 0, err
	}
	return b[0], nil
}

func (r *nativeAudioDefDecoder) i8() (int8, error) {
	v, err := r.u8()
	return int8(v), err
}

func (r *nativeAudioDefDecoder) i16() (int16, error) {
	b, err := r.take(2)
	if err != nil {
		return 0, err
	}
	return int16(binary.LittleEndian.Uint16(b)), nil
}

func (r *nativeAudioDefDecoder) u32() (uint32, error) {
	b, err := r.take(4)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint32(b), nil
}

func (r *nativeAudioDefDecoder) i32() (int32, error) {
	v, err := r.u32()
	return int32(v), err
}

func (r *nativeAudioDefDecoder) string8() (string, error) {
	n, err := r.u8()
	if err != nil {
		return "", err
	}
	b, err := r.take(int(n))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (s *nativeAudioEffectsState) play(id sound.ID, requestedVolume int) bool {
	return s.playPanned(id, requestedVolume, 0, 0) != 0
}

func (s *nativeAudioEffectsState) playSampleLocked(id sound.ID, def *nativeSoundDef, sample string, requestedVolume int) bool {
	return s.playSamplePannedLocked(id, def, sample, requestedVolume, 0, int(def.voicePriorityClass), s.playbackPitchLocked(def)) != 0
}

func (s *nativeAudioEffectsState) selectVoiceLocked(priority int) ail.Sample {
	return legacy.AcquireAudioVoice_452810(func(visit func(ail.Sample, legacy.AudioVoiceCandidate) bool) {
		for _, voice := range s.voices {
			playing := voice.Status() != ail.SampleStatusDone
			mix := s.voiceMix[voice]
			state := legacy.AudioVoiceCandidate{Priority: mix.priority, MixedGain: mix.mixedGain, Playing: playing, Occupied: playing || mix.reserved}
			if !visit(voice, state) {
				return
			}
		}
	}, int32(priority))
}
