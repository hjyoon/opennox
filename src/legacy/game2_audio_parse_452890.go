package legacy

import (
	"encoding/binary"
	"fmt"
	"strings"
	"unsafe"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

// The native client loader already decodes these sections for its platform FX
// implementation. These taps keep the public event-service scalar owner in
// sync without changing the caller's stream position or retaining its buffer.
// Root wires them into nativeAudioFX.readAUD/readAVNT after successful parsing.
func Game2AudioResetDefinitions() {
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	if !game2Audio.Initialized {
		return
	}
	game2AudioClear4521F0()
	game2AudioBucketReset452010()
	for i := range game2Audio.Definitions {
		d := &game2Audio.Definitions[i]
		game2AudioReset451920(d.Pointer)
		d.Ranked = nil
		d.BucketLinked = false
	}
}
func ReleaseAudioEventService_451970() {
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	game2AudioShutdown451970()
}
func Game2AudioReadAVNTData(data []byte) (int, error) {
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	if !game2Audio.Initialized {
		return 0, nil
	}
	p, _ := alloc.Malloc(uintptr(len(data) + 1))
	if p == nil {
		return 0, fmt.Errorf("AVNT mirror allocation")
	}
	copy(unsafe.Slice((*byte)(p), len(data)), data)
	f := binfile.NewMemFile(p, len(data))
	defer f.Free()
	if readClientAVNTDefinition_452890(f, nil) == 0 {
		return len(data) - len(f.Data()), fmt.Errorf("AVNT event definition")
	}
	return len(data) - len(f.Data()), nil
}
func Game2AudioReadAUDData(data []byte) (int, error) {
	game2AudioMu.Lock()
	defer game2AudioMu.Unlock()
	if !game2Audio.Initialized {
		return 0, nil
	}
	p, _ := alloc.Malloc(uintptr(len(data) + 1))
	if p == nil {
		return 0, fmt.Errorf("AUD mirror allocation")
	}
	copy(unsafe.Slice((*byte)(p), len(data)), data)
	f := binfile.NewMemFile(p, len(data))
	defer f.Free()
	r := game2AudioReader{f: f}
	count := int32(r.u32())
	if r.bad {
		return len(data) - len(f.Data()), fmt.Errorf("AUD count")
	}
	for i := int32(0); i < count; i++ {
		if readClientAUDDefinition_452BD0(f, nil) == 0 {
			return len(data) - len(f.Data()), fmt.Errorf("AUD event definition %d", i)
		}
	}
	return len(data) - len(f.Data()), nil
}

type game2AudioReader struct {
	f          *binfile.MemFile
	bad        bool
	scratch    unsafe.Pointer
	lastLength int
}

func (r *game2AudioReader) take(n int) []byte {
	if r.bad || r.f == nil {
		return nil
	}
	d := r.f.Data()
	if len(d) < n {
		r.f.Skip(len(d))
		r.bad = true
		return nil
	}
	p := d[:n]
	r.f.Skip(n)
	return p
}
func (r *game2AudioReader) u8() uint8 {
	p := r.take(1)
	if p == nil {
		return 0
	}
	return p[0]
}
func (r *game2AudioReader) i8() int8 { return int8(r.u8()) }
func (r *game2AudioReader) i16() int16 {
	p := r.take(2)
	if p == nil {
		return 0
	}
	return int16(binary.LittleEndian.Uint16(p))
}
func (r *game2AudioReader) u32() uint32 {
	p := r.take(4)
	if p == nil {
		return 0
	}
	return binary.LittleEndian.Uint32(p)
}
func (r *game2AudioReader) name() string {
	return r.nameBytes(int(r.u8()))
}
func (r *game2AudioReader) sampleName() string {
	n := int(r.u8())
	if n == 0 {
		// The list terminator is consumed before the C parser touches scratch.
		// An initial empty sound name still writes NUL through name().
		r.lastLength = 0
		return ""
	}
	return r.nameBytes(n)
}
func (r *game2AudioReader) nameBytes(n int) string {
	r.lastLength = n
	p := r.take(n)
	if r.bad {
		return ""
	}
	if r.scratch != nil {
		dst := unsafe.Slice((*byte)(r.scratch), n+1)
		copy(dst, p)
		dst[n] = 0
	}
	// C string consumers stop at the first NUL even when the byte-counted
	// record contains more bytes. Cursor consumption remains the full length.
	for i, c := range p {
		if c == 0 {
			p = p[:i]
			break
		}
	}
	return string(p)
}
func readClientAVNTDefinition_452890(file *binfile.MemFile, scratch unsafe.Pointer) int32 {
	r := game2AudioReader{f: file, scratch: scratch}
	name := r.name()
	if r.bad {
		return 0
	}
	eventID := int32(sound.ByLegacyName_40AF50(name))
	definitionPtr := game2AudioLookup452270(eventID)
	if eventID == 0 || definitionPtr == nil {
		game2AudioSkipInner(&r)
		if r.bad {
			return 0
		}
		return 1
	}
	d := game2AudioDef(definitionPtr)
	for !r.bad {
		op := r.u8()
		if r.bad {
			return 0
		}
		switch op {
		case sound.AVNTEnd:
			d.set(audioDefEnabledWord, 1)
			return 1
		case sound.AVNTVoicePriorityClass:
			v := r.u8()
			if !r.bad {
				d.set(audioDefVoicePriorityClassWord, uint32(v))
			}
		case sound.AVNTPlaybackFlags:
			v := r.u8()
			if !r.bad {
				d.set(audioDefPlaybackFlagsWord, uint32(v))
			}
		case sound.AVNTVolumePercent:
			v := r.u8()
			if !r.bad {
				d.volume().Init(163 * int32(v))
			}
		case sound.AVNTConcurrentEventLimit:
			v := r.u8()
			if !r.bad {
				d.set(game2AudioMaxConcurrentEventsWord_4529D6, uint32(v))
			}
		case sound.AVNTLoopCycleLimit:
			v := r.u8()
			if !r.bad {
				d.set(game2AudioMaxLoopCyclesWord_4529F2, uint32(v))
			}
		case sound.AVNTPitchRange:
			minPitch, maxPitch := r.i8(), r.i8()
			if !r.bad {
				d.set(audioDefMinPitchWord, uint32(int32(minPitch)))
				d.set(audioDefMaxPitchWord, uint32(int32(maxPitch)))
			}
		case sound.AVNTSampleList:
			n := 0
			for !r.bad {
				name := r.sampleName()
				if r.bad {
					return 0
				}
				if r.lastLength == 0 {
					break
				}
				if n < 32 {
					id := game2AudioSampleLookup(name)
					d.setSample(n, id)
					if id != -1 {
						n++
					}
				}
			}
			d.set(audioDefSampleCountWord, uint32(n))
		case sound.AVNTSampleDelayRange:
			minDelay, maxDelay := r.u32(), r.u32()
			if !r.bad {
				d.set(audioDefMinSampleDelayWord, minDelay)
				d.set(audioDefMaxSampleDelayWord, maxDelay)
			}
		case sound.AVNTAudibleDistance:
			v := r.i16()
			if !r.bad && v > 0 {
				d.set(audioDefAudibleDistanceWord, 15*uint32(v))
			}
		case sound.AVNTHearingFlags:
			v := r.i16()
			if !r.bad {
				d.set(audioDefHearingFlagsWord, uint32(int32(v)))
			}
		default:
			return 0
		}
	}
	return 0
}
func game2AudioSkipInner(r *game2AudioReader) int32 {
	for !r.bad {
		op := r.u8()
		if r.bad {
			return 0
		}
		switch op {
		case sound.AVNTEnd:
			return 1
		case sound.AVNTVoicePriorityClass, sound.AVNTPlaybackFlags, sound.AVNTVolumePercent, sound.AVNTConcurrentEventLimit, sound.AVNTLoopCycleLimit:
			r.take(1)
		case sound.AVNTPitchRange, sound.AVNTAudibleDistance, sound.AVNTHearingFlags:
			r.take(2)
		case sound.AVNTSampleList:
			for !r.bad {
				n := int(r.u8())
				if n == 0 {
					break
				}
				r.take(n)
			}
		case sound.AVNTSampleDelayRange:
			r.take(8)
		default:
			return 0
		}
	}
	return 0
}
func game2AudioSkip452B30(f *binfile.MemFile) int32 {
	return game2AudioSkipInner(&game2AudioReader{f: f})
}
func game2AudioSkip452B00(f *binfile.MemFile) int32 {
	r := game2AudioReader{f: f}
	n := int(r.u8())
	r.take(n)
	return game2AudioSkipInner(&r)
}
func readClientAUDDefinition_452BD0(file *binfile.MemFile, scratch unsafe.Pointer) int32 {
	r := game2AudioReader{f: file, scratch: scratch}
	name := r.name()
	if r.bad {
		return 0
	}
	eventID := int32(sound.ByLegacyName_40AF50(name))
	definitionPtr := game2AudioLookup452270(eventID)
	if eventID == 0 || definitionPtr == nil {
		r.take(9)
		for !r.bad {
			n := int(r.u8())
			if n == 0 {
				return game2AudioBool(!r.bad)
			}
			r.take(n)
		}
		return 0
	}
	d := game2AudioDef(definitionPtr)
	d.set(audioDefPlaybackFlagsWord, sound.EventRandomSampleOrder)
	hearingFlags := r.i16()
	if r.bad {
		return 0
	}
	d.set(audioDefHearingFlagsWord, uint32(int32(hearingFlags)))
	gain := r.u8()
	if r.bad {
		return 0
	}
	d.volume().Init(163 * int32(gain))
	distanceUnits := r.i16()
	if r.bad {
		return 0
	}
	if distanceUnits > 0 {
		d.set(audioDefAudibleDistanceWord, 15*uint32(distanceUnits))
	}
	for _, field := range []int{game2AudioMaxConcurrentEventsWord_4529D6, audioDefMinPitchWord, audioDefMaxPitchWord} {
		v := r.i8()
		if r.bad {
			return 0
		}
		d.set(field, uint32(int32(v)))
	}
	voicePriorityClass := r.i8()
	if r.bad {
		return 0
	}
	d.set(audioDefVoicePriorityClassWord, uint32(int32(voicePriorityClass)))
	if voicePriorityClass >= 3 {
		return 0
	}
	count := 0
	for !r.bad {
		name := r.sampleName()
		if r.bad {
			return 0
		}
		if r.lastLength == 0 {
			break
		}
		if i := strings.LastIndexByte(name, '.'); i >= 0 {
			name = name[:i]
			if scratch != nil {
				dst := unsafe.Slice((*byte)(scratch), len(name)+1)
				dst[len(name)] = 0
			}
		}
		if count < 32 {
			id := game2AudioSampleLookup(name)
			d.setSample(count, id)
			if id != -1 {
				count++
			}
		}
		// More than32 valid names formerly overwrote adjacent definitions.
		// Consume them without storing or issuing further bank lookups.
	}
	if r.bad {
		return 0
	}
	d.set(audioDefEnabledWord, 1)
	d.set(audioDefSampleCountWord, uint32(count))
	return 1
}
