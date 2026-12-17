package opennox

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/opennox/v1/common/sound"
)

func TestAudioSampleCacheKeepsReferencedEntries(t *testing.T) {
	var bank nativeAudioBank
	large := &nativeAudioBankEntry{data: make([]byte, (audioSampleCacheChunkLimit-1)*audioSampleCacheChunkSize)}
	small := &nativeAudioBankEntry{data: []byte{1}}
	next := &nativeAudioBankEntry{data: make([]byte, 2*audioSampleCacheChunkSize)}
	if bank.acquireSample_4BD470(large) != large || bank.acquireSample_4BD470(small) != small {
		t.Fatal("cannot fill the cache")
	}
	if bank.acquireSample_4BD470(next) != nil || bank.cache.chunks != audioSampleCacheChunkLimit {
		t.Fatal("a cache miss displaced a referenced sample")
	}
	small.releaseSample_4BD660()
	if bank.acquireSample_4BD470(next) != nil || small.cached != nil || large.cached.references != 1 {
		t.Fatal("partial cache allocation must evict the available entry and keep the referenced one")
	}
	large.releaseSample_4BD660()
	if bank.acquireSample_4BD470(next) != next || large.cached != nil || bank.cache.chunks != 2 {
		t.Fatal("a later miss could not reclaim the released sample")
	}
}

func TestAudioSampleCacheReloadsWaveAfterEviction(t *testing.T) {
	t.Chdir(t.TempDir())
	write := func(path string, data []byte) {
		t.Helper()
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	bag := []byte{1, 2, 3, 4}
	idx := make([]byte, sound.BankIndexHeaderSize+sound.BankIndexEntrySize2)
	copy(idx, sound.BankIndexSignature)
	binary.LittleEndian.PutUint32(idx[4:], sound.BankIndexVersion2)
	binary.LittleEndian.PutUint32(idx[8:], 1)
	record := idx[sound.BankIndexHeaderSize:]
	copy(record, "Effect")
	binary.LittleEndian.PutUint32(record[20:], uint32(len(bag)))
	binary.LittleEndian.PutUint32(record[24:], 11025)
	write("audio.idx", idx)
	write("audio.bag", bag)
	if err := os.Mkdir("audio", 0700); err != nil {
		t.Fatal(err)
	}
	wavePath := filepath.Join("audio", "Effect.wav")
	writeWave := func(rate uint32, payload []byte) {
		t.Helper()
		header := make([]byte, 44)
		copy(header, "RIFF")
		binary.LittleEndian.PutUint32(header[4:], uint32(36+len(payload)))
		copy(header[8:], "WAVEfmt ")
		binary.LittleEndian.PutUint32(header[16:], 16)
		binary.LittleEndian.PutUint16(header[20:], 1)
		binary.LittleEndian.PutUint16(header[22:], 2)
		binary.LittleEndian.PutUint32(header[24:], rate)
		binary.LittleEndian.PutUint32(header[28:], rate*4)
		binary.LittleEndian.PutUint16(header[32:], 4)
		binary.LittleEndian.PutUint16(header[34:], 16)
		copy(header[36:], "data")
		binary.LittleEndian.PutUint32(header[40:], uint32(len(payload)))
		write(wavePath, append(header, payload...))
	}
	first, second := []byte{0, 1, 0, 2}, []byte{0, 3, 0, 4}
	writeWave(22050, first)
	bank, err := loadNativeAudioBank("audio")
	if err != nil {
		t.Fatal(err)
	}
	indexed := bank.lookupSample_486A10("EFFECT")
	sample := bank.acquireSample_4BD470(indexed)
	if sample == nil || !bytes.Equal(sample.data, first) || sample.sampleRate != 22050 {
		t.Fatal("WAV did not take precedence over the archive")
	}
	writeWave(44100, second)
	if same := bank.acquireSample_4BD470(indexed); same != sample || !bytes.Equal(same.data, first) {
		t.Fatal("a cache hit reread the WAV")
	}
	sample.releaseSample_4BD660()
	pressure := &nativeAudioBankEntry{data: make([]byte, audioSampleCacheChunkLimit*audioSampleCacheChunkSize)}
	if bank.acquireSample_4BD470(pressure) != nil {
		t.Fatal("cache pressure displaced the last reference")
	}
	sample.releaseSample_4BD660()
	if bank.acquireSample_4BD470(pressure) == nil {
		t.Fatal("cannot evict the released WAV")
	}
	pressure.releaseSample_4BD660()
	sample = bank.acquireSample_4BD470(indexed)
	if sample == nil || !bytes.Equal(sample.data, second) || sample.sampleRate != 44100 {
		t.Fatal("an evicted WAV was not reread")
	}
	sample.releaseSample_4BD660()
	if err := os.Remove(wavePath); err != nil {
		t.Fatal(err)
	}
	full := bank.acquireSample_4BD470(pressure)
	if full == nil {
		t.Fatal("cannot evict the cached copy after the file was deleted")
	}
	full.releaseSample_4BD660()
	sample = bank.acquireSample_4BD470(indexed)
	if sample == nil || !bytes.Equal(sample.data, bag) || sample.sampleRate != 44100 || sample.formatFlags != 7 {
		t.Fatal("archive fallback did not retain the last format stored in the original index")
	}
	sample.releaseSample_4BD660()
}

func TestAudioEventBatchReleasesAllCachedReferences(t *testing.T) {
	entry := &nativeAudioBankEntry{data: []byte{7}}
	bank := &nativeAudioBank{entries: map[string]*nativeAudioBankEntry{"effect": entry}}
	s := &nativeAudioEffectsState{bank: bank}
	seq := &nativeAudioSequence{def: nativeSoundDef{
		playbackFlags: sound.EventPlaySampleSequence,
		sampleIDs:     []string{"effect", "EFFECT"},
	}}
	for range 2 {
		s.loadAudioSequenceBatchLocked(seq)
	}
	if entry.cached == nil || entry.cached.references != 2 || len(seq.batch) != 2 {
		t.Fatal("each occurrence in the original event table must retain the shared sample")
	}
	event := &nativeAudioEffectEvent{bank: bank, sequence: seq, phase: audioEventPlaying}
	s.finishAudioEventLocked(event, false)
	if entry.cached.references != 0 || len(seq.batch) != 0 {
		t.Fatal("finishing an event retained its sample table")
	}
}
