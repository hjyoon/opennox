package opennox

import (
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"

	"github.com/opennox/libs/ifs"
	"github.com/opennox/libs/log"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
)

const (
	nativeAudioVoiceCount = 16
	nativeSoundDefCount   = 1024
	audioDistanceScale    = 15 // GAME.EXE 00452A31 stores the scaled AVNT distance.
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
}

type nativeAudioBank struct {
	entries map[string]*nativeAudioBankEntry
	data    []byte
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
	return parseNativeAudioBank(idx, bag)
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
		bank.entries[strings.ToLower(name)] = entry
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
	mu              sync.Mutex
	bank            *nativeAudioBank
	defs            [nativeSoundDefCount]nativeSoundDef
	voices          []ail.Sample
	voicePriorities map[ail.Sample]int
	events          []*nativeAudioEffectEvent
	ambient         map[*client.Drawable]*nativeAmbientLoop
	next            int
	sequence        uint32
}

func (s *nativeAudioEffectsState) init(driver ail.Driver, base string) error {
	s.close()
	bank, err := loadNativeAudioBank(base)
	if err != nil {
		return err
	}
	voices := make([]ail.Sample, 0, nativeAudioVoiceCount)
	for len(voices) < nativeAudioVoiceCount {
		h := driver.AllocateSample()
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
	s.next = 0
	s.sequence = 0
	s.resetDefsLocked()
	s.mu.Unlock()
	audioEffectsLog.Printf("loaded %d samples and allocated %d voices", len(bank.entries), len(voices))
	return nil
}

func (s *nativeAudioEffectsState) close() {
	s.mu.Lock()
	voices := s.voices
	s.voices = nil
	s.voicePriorities = nil
	s.bank = nil
	s.events = nil
	s.ambient = nil
	s.next = 0
	s.mu.Unlock()
	for _, h := range voices {
		h.Release()
	}
}

func (s *nativeAudioEffectsState) stopPlayback() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, voice := range s.voices {
		voice.Init()
	}
	clear(s.events)
	s.events = s.events[:0]
	clear(s.voicePriorities)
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
	for source := range s.ambient {
		s.stopAmbientOwnerLocked(source)
	}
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
		if mirrored, mirrorErr := legacy.Game2AudioReadAUDData(input); mirrorErr != nil {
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
		if mirrored, mirrorErr := legacy.Game2AudioReadAVNTData(input); mirrorErr != nil {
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
		def := defaultNativeSoundDef()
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
		for {
			sample, err := r.string8()
			if err != nil {
				return r.off, i, fmt.Errorf("AUD record %q sample: %w", name, err)
			}
			if sample == "" {
				break
			}
			if ext := strings.LastIndexByte(sample, '.'); ext >= 0 {
				sample = sample[:ext]
			}
			if len(def.sampleIDs) < 32 {
				def.sampleIDs = append(def.sampleIDs, sample)
			}
		}
		def.enabled = true
		if id, ok := nativeSoundID(name); ok {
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
	id, update := nativeSoundID(name)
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
			def.sampleIDs = def.sampleIDs[:0]
			for {
				sample, err := r.string8()
				if err != nil {
					return r.off, err
				}
				if sample == "" {
					break
				}
				if len(def.sampleIDs) < 32 {
					def.sampleIDs = append(def.sampleIDs, sample)
				}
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

func nativeSoundID(name string) (int, bool) {
	id := int(sound.ByName(name))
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
	return s.playPanned(id, requestedVolume, 0, 0)
}

func (s *nativeAudioEffectsState) playSampleLocked(id sound.ID, def *nativeSoundDef, sample string, requestedVolume int) bool {
	return s.playSamplePannedLocked(id, def, sample, requestedVolume, 0, int(def.voicePriorityClass), s.playbackPitchLocked(def))
}

func (s *nativeAudioEffectsState) takeVoiceLocked(priority int) ail.Sample {
	// Use a free voice first. GAME.EXE 00452810 otherwise selects the quietest
	// voice in the lowest priority category, up to the requested category.
	selected := -1
	lowestPriority, lowestGain := priority, ^uint32(0)
	for i := 0; i < len(s.voices); i++ {
		ind := (s.next + i) % len(s.voices)
		voice := s.voices[ind]
		if voice.Status() != 4 {
			selected = ind
			break
		}
		category := s.voicePriorities[voice]
		gain, _ := voice.UserData().(uint32)
		if category <= lowestPriority && (selected < 0 || category < lowestPriority || gain < lowestGain) {
			selected, lowestPriority, lowestGain = ind, category, gain
		}
	}
	if selected < 0 {
		return 0
	}
	voice := s.voices[selected]
	s.next = (selected + 1) % len(s.voices)
	if s.voicePriorities == nil {
		s.voicePriorities = make(map[ail.Sample]int, len(s.voices))
	}
	s.voicePriorities[voice] = priority
	e2eObserveShopAudioVoiceReuseLocked(s, voice)
	e2eObserveDoorAudioVoiceReuseLocked(s, voice)
	return voice
}
