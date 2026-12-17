package opennox

import (
	"container/list"
	"io"
	"os"
	"path/filepath"

	"github.com/opennox/libs/ifs"

	"github.com/opennox/opennox/v1/common/sound"
)

const (
	audioSampleCacheEntryLimit = 200                                                           // GAME.EXE 0045189A.
	audioSampleCacheByteBudget = 0x100000                                                      // GAME.EXE 0045189F.
	audioSampleCacheChunkSize  = 0x2000                                                        // GAME.EXE 00451895.
	audioSampleCacheChunkLimit = audioSampleCacheByteBudget / (audioSampleCacheChunkSize + 24) // PE32 chunk has 24 bytes of metadata.
)

// The cache is serviced under the audio effects lock. Data in Audio.bag
// already belongs to the bank, so a cached bag sample can borrow its slice.
type nativeAudioSampleCache struct {
	resident list.List
	chunks   int
}

type nativeAudioCachedSample struct {
	indexed    *nativeAudioBankEntry
	sample     *nativeAudioBankEntry
	link       *list.Element
	chunks     int
	references int
}

func (bank *nativeAudioBank) openWaveOverride_486B60(entry *nativeAudioBankEntry) (*os.File, sound.WaveOverride) {
	if bank.waveDirectory == "" {
		return nil, sound.WaveOverride{}
	}
	file, err := ifs.Open(filepath.Join(bank.waveDirectory, entry.name+".wav"))
	if err != nil {
		return nil, sound.WaveOverride{}
	}
	info, ok := sound.ReadWaveOverride_486C60(file)
	if !ok {
		_ = file.Close()
		return nil, sound.WaveOverride{}
	}
	return file, info
}

// acquireSample_4BD470 selects the file on a cache miss. The event retains
// each selected entry until its sample table is cleared at GAME.EXE 00451F90.
func (bank *nativeAudioBank) acquireSample_4BD470(indexed *nativeAudioBankEntry) *nativeAudioBankEntry {
	if indexed == nil {
		return nil
	}
	cache := &bank.cache
	if hit := indexed.cached; hit != nil {
		cache.resident.MoveToFront(hit.link)
		hit.references++
		return hit.sample
	}

	sample := indexed
	remaining := uint32(len(indexed.data))
	wave, info := bank.openWaveOverride_486B60(indexed)
	if wave != nil {
		defer wave.Close()
		// 00486D14 and 00486D4B update the index even when a later read fails.
		indexed.formatFlags, indexed.sampleRate = info.FormatFlags, info.SampleRate
		override := *indexed
		override.data = nil
		sample, remaining = &override, info.PayloadSize
	} else if !indexed.playable() {
		return nil
	}
	if cache.resident.Len() == audioSampleCacheEntryLimit && !cache.evictSample_4BD600() {
		return nil
	}

	var data []byte
	if wave != nil {
		data = make([]byte, min(remaining, audioSampleCacheChunkSize))
	}
	chunks := 0
	for remaining != 0 {
		for cache.chunks+chunks == audioSampleCacheChunkLimit {
			if !cache.evictSample_4BD600() {
				return nil
			}
		}
		size := min(remaining, audioSampleCacheChunkSize)
		if wave != nil {
			if _, err := io.ReadFull(wave, data[:size]); err != nil {
				return nil
			}
			sample.data = append(sample.data, data[:size]...)
		}
		chunks++
		remaining -= size
	}

	item := &nativeAudioCachedSample{indexed: indexed, sample: sample, chunks: chunks, references: 1}
	item.link = cache.resident.PushFront(item)
	indexed.cached, sample.cached = item, item
	cache.chunks += chunks
	return sample
}

func (cache *nativeAudioSampleCache) evictSample_4BD600() bool {
	for link := cache.resident.Back(); link != nil; link = link.Prev() {
		item := link.Value.(*nativeAudioCachedSample)
		if item.references != 0 {
			continue
		}
		cache.resident.Remove(link)
		item.indexed.cached, item.sample.cached = nil, nil
		cache.chunks -= item.chunks
		return true
	}
	return false
}

func (sample *nativeAudioBankEntry) releaseSample_4BD660() {
	if item := sample.cached; item != nil && item.references > 0 {
		item.references--
	}
}
