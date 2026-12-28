package opennox

import (
	"encoding/binary"
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy"
)

func TestParseNativeAudioBank(t *testing.T) {
	idx := make([]byte, 12+36)
	copy(idx[:4], "GABA")
	binary.LittleEndian.PutUint32(idx[4:8], 2)
	binary.LittleEndian.PutUint32(idx[8:12], 1)
	rec := idx[12:]
	copy(rec[:16], "sselect")
	binary.LittleEndian.PutUint32(rec[16:20], 2)
	binary.LittleEndian.PutUint32(rec[20:24], 8)
	binary.LittleEndian.PutUint32(rec[24:28], 22050)
	binary.LittleEndian.PutUint32(rec[28:32], 12)
	binary.LittleEndian.PutUint32(rec[32:36], 4)
	bag := []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}

	bank, err := parseNativeAudioBank(idx, bag)
	if err != nil {
		t.Fatal(err)
	}
	entry := bank.entries["sselect"]
	if entry == nil {
		t.Fatal("sample was not indexed")
	}
	if entry.sampleRate != 22050 || entry.formatFlags != 12 || entry.adpcmBlockSize != 4 {
		t.Fatalf("metadata = rate %d, flags %#x, block %d", entry.sampleRate, entry.formatFlags, entry.adpcmBlockSize)
	}
	if got := entry.data; len(got) != 8 || got[0] != 2 || got[7] != 9 {
		t.Fatalf("sample data = %v", got)
	}
}

func TestParseNativeAudioBankRejectsOutOfBoundsSample(t *testing.T) {
	idx := make([]byte, 12+36)
	copy(idx[:4], "GABA")
	binary.LittleEndian.PutUint32(idx[4:8], 2)
	binary.LittleEndian.PutUint32(idx[8:12], 1)
	rec := idx[12:]
	copy(rec[:16], "broken")
	binary.LittleEndian.PutUint32(rec[16:20], 8)
	binary.LittleEndian.PutUint32(rec[20:24], 8)
	binary.LittleEndian.PutUint32(rec[24:28], 22050)
	binary.LittleEndian.PutUint32(rec[28:32], 12)
	binary.LittleEndian.PutUint32(rec[32:36], 4)

	if _, err := parseNativeAudioBank(idx, make([]byte, 10)); err == nil {
		t.Fatal("out-of-bounds sample was accepted")
	}
}

func TestNativeAudioBankLookup_486A10(t *testing.T) {
	idx := make([]byte, sound.BankIndexHeaderSize+sound.BankIndexEntrySize2)
	copy(idx, sound.BankIndexSignature)
	binary.LittleEndian.PutUint32(idx[sound.BankIndexVersionOffset:], sound.BankIndexVersion2)
	binary.LittleEndian.PutUint32(idx[sound.BankIndexCountOffset:], 1)
	copy(idx[sound.BankIndexHeaderSize:], "PloCKlo")
	bank, err := parseNativeAudioBank(idx, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name  string
		found bool
	}{
		{"plocklo", true},
		{"PloCKlo\x00suffix", true},
		{"plocKlo", false},
	} {
		entry := bank.lookupSample_486A10(test.name)
		if (entry != nil) != test.found {
			t.Errorf("bank lookup %q found = %t, want %t", test.name, entry != nil, test.found)
		}
	}
}

func TestParseNativeAUDAndAVNT(t *testing.T) {
	var state nativeAudioEffectsState
	state.resetDefsLocked()

	aud := make([]byte, 4)
	binary.LittleEndian.PutUint32(aud, 1)
	aud = appendAudioString8(aud, "ShellClick")
	aud = appendAudioI16(aud, -7)
	aud = append(aud, 80)
	aud = appendAudioI16(aud, 10)
	aud = append(aud, 4, 0xfe, 3, 1)
	aud = appendAudioString8(aud, "first.wav")
	aud = appendAudioString8(aud, "second.WAV")
	aud = append(aud, 0)

	n, records, err := state.parseAUDLocked(aud)
	if err != nil {
		t.Fatal(err)
	}
	if n != len(aud) || records != 1 {
		t.Fatalf("consumed %d/%d bytes and %d records", n, len(aud), records)
	}
	def := state.defs[sound.SoundShellClick]
	if !def.enabled || def.playbackFlags != 2 || def.hearingFlags != -7 || def.volume != 163*80 || def.audibleRadius != 150 {
		t.Fatalf("AUD definition = %+v", def)
	}
	if def.maxConcurrentEvents != 4 || def.pitchMin != -2 || def.pitchMax != 3 || def.voicePriorityClass != 1 {
		t.Fatalf("AUD fields = %+v", def)
	}
	if len(def.sampleIDs) != 2 || def.sampleIDs[0] != "first" || def.sampleIDs[1] != "second" {
		t.Fatalf("AUD samples = %q", def.sampleIDs)
	}

	avnt := appendAudioString8(nil, "ShellClick")
	avnt = append(avnt, 2, 4)
	avnt = append(avnt, 3, 90)
	avnt = append(avnt, 5, 6)
	avnt = append(avnt, 6, 0xfd, 8)
	avnt = append(avnt, 7)
	avnt = appendAudioString8(avnt, "override")
	avnt = append(avnt, 0)
	avnt = append(avnt, 8)
	avnt = appendAudioU32(avnt, 33)
	avnt = appendAudioU32(avnt, 44)
	avnt = append(avnt, 9)
	avnt = appendAudioI16(avnt, 25)
	avnt = append(avnt, 10)
	avnt = appendAudioI16(avnt, -3)
	avnt = append(avnt, 0)

	n, err = state.parseAVNTLocked(avnt)
	if err != nil {
		t.Fatal(err)
	}
	if n != len(avnt) {
		t.Fatalf("consumed %d/%d AVNT bytes", n, len(avnt))
	}
	def = state.defs[sound.SoundShellClick]
	if def.playbackFlags != 4 || def.volume != 163*90 || def.maxLoopCycles != 6 || def.pitchMin != -3 || def.pitchMax != 8 {
		t.Fatalf("AVNT definition = %+v", def)
	}
	if def.delayMin != 33 || def.delayMax != 44 || def.audibleRadius != 375 || def.hearingFlags != -3 {
		t.Fatalf("AVNT timing fields = %+v", def)
	}
	if len(def.sampleIDs) != 1 || def.sampleIDs[0] != "override" {
		t.Fatalf("AVNT samples = %q", def.sampleIDs)
	}
}

func TestNativeAUDPreservesUnspecifiedEventFields(t *testing.T) {
	for _, test := range []struct {
		name     string
		distance int16
		radius   int
	}{
		{name: "zero keeps the radius", distance: 0, radius: 375},
		{name: "negative keeps the radius", distance: -1, radius: 375},
		{name: "positive replaces the radius", distance: 18, radius: 270},
	} {
		t.Run(test.name, func(t *testing.T) {
			var state nativeAudioEffectsState
			state.resetDefsLocked()
			avnt := appendAudioString8(nil, "ShellClick")
			avnt = append(avnt, sound.AVNTLoopCycleLimit, 7, sound.AVNTSampleDelayRange)
			avnt = appendAudioU32(avnt, 21)
			avnt = appendAudioU32(avnt, 55)
			avnt = appendAudioI16(append(avnt, sound.AVNTAudibleDistance), 25)
			avnt = appendAudioString8(append(avnt, sound.AVNTSampleList), "old")
			avnt = append(avnt, 0, sound.AVNTEnd)
			if consumed, err := state.parseAVNTLocked(avnt); err != nil || consumed != len(avnt) {
				t.Fatalf("AVNT consumed %d/%d bytes, err=%v", consumed, len(avnt), err)
			}

			aud := appendAudioU32(nil, 1)
			aud = appendAudioString8(aud, "ShellClick")
			aud = appendAudioI16(aud, -7)
			aud = appendAudioI16(append(aud, 80), test.distance)
			aud = append(aud, 4, 0xfe, 3, 1)
			aud = appendAudioString8(aud, "first.WAV")
			aud = append(aud, 0)
			if consumed, count, err := state.parseAUDLocked(aud); err != nil || consumed != len(aud) || count != 1 {
				t.Fatalf("AUD consumed %d/%d bytes, count=%d, err=%v", consumed, len(aud), count, err)
			}

			def := state.defs[sound.SoundShellClick]
			if def.maxLoopCycles != 7 || def.delayMin != 21 || def.delayMax != 55 || def.audibleRadius != test.radius {
				t.Errorf("AUD retained fields = loops %d, delays %d–%d, radius %d", def.maxLoopCycles, def.delayMin, def.delayMax, def.audibleRadius)
			}
			if !def.enabled || def.playbackFlags != sound.EventRandomSampleOrder || def.hearingFlags != -7 ||
				def.volume != 80*163 || def.maxConcurrentEvents != 4 || def.pitchMin != -2 || def.pitchMax != 3 ||
				def.voicePriorityClass != 1 || !slices.Equal(def.sampleIDs, []string{"first"}) {
				t.Errorf("AUD replacement fields = %+v", def)
			}
		})
	}
}

func TestNativeAudioArchiveSoundLookup_40AF50(t *testing.T) {
	for _, test := range []struct {
		name string
		want bool
	}{
		{"lOcK\x00suffix", true},
		{"LocK", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			var state nativeAudioEffectsState
			state.resetDefsLocked()
			aud := appendAudioString8([]byte{1, 0, 0, 0}, test.name)
			aud = append(aud, 0, 0, 36, 1, 0, 1, 0, 0, 1, 0)
			if n, count, err := state.parseAUDLocked(aud); n != len(aud) || count != 1 || err != nil {
				t.Fatalf("AUD read = %d bytes, %d records, %v", n, count, err)
			}
			if def := state.defs[sound.SoundLock]; def.enabled != test.want || test.want && def.volume != 36*163 {
				t.Errorf("AUD Lock definition = %+v, recognized = %t", def, test.want)
			}

			state.resetDefsLocked()
			avnt := appendAudioString8(nil, test.name)
			avnt = append(avnt, sound.AVNTVolumePercent, 72, sound.AVNTEnd)
			if n, err := state.parseAVNTLocked(avnt); n != len(avnt) || err != nil {
				t.Fatalf("AVNT read = %d bytes, %v", n, err)
			}
			if def := state.defs[sound.SoundLock]; def.enabled != test.want || test.want && def.volume != 72*163 {
				t.Errorf("AVNT Lock definition = %+v, recognized = %t", def, test.want)
			}
		})
	}
}

func TestNativeAudioSampleList_45290F(t *testing.T) {
	for _, parser := range []struct {
		name           string
		sampleFileName string
	}{
		{"AUD", "srelease.wav"},
		{"AVNT", "srelease"},
	} {
		t.Run(parser.name, func(t *testing.T) {
			state := nativeAudioEffectsState{bank: &nativeAudioBank{
				entries: map[string]*nativeAudioBankEntry{"srelease": {}, "sanchon": {}},
			}}
			state.resetDefsLocked()
			list := appendAudioString8(nil, "\x00unused")
			for range 36 {
				list = appendAudioString8(list, "missing")
			}
			list = appendAudioString8(list, parser.sampleFileName+"\x00.ignored")
			list = appendAudioString8(list, "sanchon")
			list = append(list, 0)
			var section []byte
			var n int
			var err error
			if parser.name == "AUD" {
				section = appendAudioString8([]byte{1, 0, 0, 0}, "Lock")
				section = append(section, make([]byte, 9)...)
				section = append(section, list...)
				n, _, err = state.parseAUDLocked(section)
			} else {
				section = appendAudioString8(nil, "Lock")
				section = append(section, sound.AVNTSampleList)
				section = append(section, list...)
				section = append(section, sound.AVNTVolumePercent, 64, sound.AVNTEnd)
				n, err = state.parseAVNTLocked(section)
			}
			if n != len(section) || err != nil {
				t.Fatalf("read %d of %d bytes, err = %v", n, len(section), err)
			}
			def := state.defs[sound.SoundLock]
			if want := []string{"srelease", "sanchon"}; !slices.Equal(def.sampleIDs, want) {
				t.Errorf("samples = %q, want %q", def.sampleIDs, want)
			}
			if parser.name == "AVNT" && def.volume != 64*163 {
				t.Errorf("AVNT volume after sample list = %d", def.volume)
			}
		})
	}
}

func TestParseNativeAVNTRejectsUnknownProperty(t *testing.T) {
	var state nativeAudioEffectsState
	state.resetDefsLocked()
	data := appendAudioString8(nil, "ShellClick")
	data = append(data, 0xff)
	if _, err := state.parseAVNTLocked(data); err == nil {
		t.Fatal("unknown AVNT property was accepted")
	}
}

func TestLegacyClientPlaySoundSpecialUsesNativeCallback(t *testing.T) {
	prev := legacy.ClientPlaySoundSpecial
	defer func() { legacy.ClientPlaySoundSpecial = prev }()
	var gotID sound.ID
	var gotVolume int
	legacy.ClientPlaySoundSpecial = func(id sound.ID, volume int) {
		gotID, gotVolume = id, volume
	}
	legacy.Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundShellClick, 73)
	if gotID != sound.SoundShellClick || gotVolume != 73 {
		t.Fatalf("callback = (%v, %d)", gotID, gotVolume)
	}
}

func appendAudioString8(dst []byte, s string) []byte {
	if len(s) > 255 {
		panic("test string too long")
	}
	dst = append(dst, byte(len(s)))
	return append(dst, s...)
}

func appendAudioI16(dst []byte, v int16) []byte {
	return append(dst, byte(v), byte(uint16(v)>>8))
}

func appendAudioU32(dst []byte, v uint32) []byte {
	return append(dst, byte(v), byte(v>>8), byte(v>>16), byte(v>>24))
}
