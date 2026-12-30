package legacy

import "unsafe"

type audioCacheNative struct {
	Bank, Chunks, Samples unsafe.Pointer
	LRU                   audioNativeLink
	ChunkSize             int32
}

type audioCachedSampleNative struct {
	Link   audioNativeLink
	Refs   uint32
	ID     int32
	Loaded uint32
	Buffer AudioBufferNative
	Cache  *audioCacheNative
	Format [7]uint32
}

func allocateAudioFixedPool_4BD280(count, size int32) unsafe.Pointer {
	if count <= 0 || size < 0 {
		return nil
	}
	word := unsafe.Sizeof(uintptr(0))
	stride := (uintptr(size) + word + word - 1) &^ (word - 1)
	if uintptr(count) > (^uintptr(0)-word)/stride {
		return nil
	}
	pool := audioNativeAlloc(word + uintptr(count)*stride)
	if pool == nil {
		return nil
	}
	first := unsafe.Add(pool, word)
	*(*unsafe.Pointer)(pool) = first
	for i := uintptr(0); i+1 < uintptr(count); i++ {
		*(*unsafe.Pointer)(unsafe.Add(first, i*stride)) = unsafe.Add(first, (i+1)*stride)
	}
	return pool
}

func freeAudioFixedPool_4BD2D0(pool unsafe.Pointer) { audioNativeFree(pool) }

func takeAudioPoolRecord_4BD2E0(pool unsafe.Pointer) unsafe.Pointer {
	header := *(*unsafe.Pointer)(pool)
	if header == nil {
		return nil
	}
	*(*unsafe.Pointer)(pool) = *(*unsafe.Pointer)(header)
	return unsafe.Add(header, unsafe.Sizeof(uintptr(0)))
}

func returnAudioPoolRecord_4BD300(pool, item unsafe.Pointer) unsafe.Pointer {
	header := unsafe.Add(item, -int(unsafe.Sizeof(uintptr(0))))
	*(*unsafe.Pointer)(header) = *(*unsafe.Pointer)(pool)
	*(*unsafe.Pointer)(pool) = header
	return header
}

func createAudioSampleCache_4BD340(bank unsafe.Pointer, bytes, count, chunkSize int32) *audioCacheNative {
	if chunkSize <= 0 || bytes <= 0 || count <= 0 || int64(chunkSize)+int64(unsafe.Sizeof(AudioChunkNative{})) > 0x7fffffff {
		return nil
	}
	cache := (*audioCacheNative)(audioNativeAlloc(unsafe.Sizeof(audioCacheNative{})))
	if cache == nil {
		return nil
	}
	cache.Bank, cache.ChunkSize = bank, chunkSize
	// The stock capacity uses the PE32 chunk header, even with native pointers.
	cache.Chunks = allocateAudioFixedPool_4BD280(bytes/(chunkSize+24), int32(unsafe.Sizeof(AudioChunkNative{}))+chunkSize)
	cache.Samples = allocateAudioFixedPool_4BD280(count, int32(unsafe.Sizeof(audioCachedSampleNative{})))
	cache.LRU.init()
	if cache.Chunks != nil && cache.Samples != nil {
		return cache
	}
	cache.destroy_4BD3C0()
	return nil
}

func (cache *audioCacheNative) destroy_4BD3C0() {
	for node := cache.LRU.first(); node != nil; node = cache.LRU.first() {
		(*audioCachedSampleNative)(unsafe.Pointer(node)).recycle_4BD690()
	}
	freeAudioFixedPool_4BD2D0(cache.Chunks)
	freeAudioFixedPool_4BD2D0(cache.Samples)
	audioNativeFree(unsafe.Pointer(cache))
}

func (cache *audioCacheNative) findLoadedSample_4BD420(id int32) *audioCachedSampleNative {
	for node := cache.LRU.first(); node != nil; node = node.next() {
		sample := (*audioCachedSampleNative)(unsafe.Pointer(node))
		if sample.ID == id && sample.Loaded != 0 {
			return sample
		}
	}
	return nil
}

func (cache *audioCacheNative) loadSample_4BD470(id int32) *audioCachedSampleNative {
	if hit := cache.findLoadedSample_4BD420(id); hit != nil {
		hit.Link.remove()
		cache.LRU.prepend(&hit.Link)
		return hit
	}
	if AudioBankSelectNative(cache.Bank, id) == 0 {
		return nil
	}
	item := takeAudioPoolRecord_4BD2E0(cache.Samples)
	if item == nil {
		cache.evictSample_4BD600()
		item = takeAudioPoolRecord_4BD2E0(cache.Samples)
		if item == nil {
			AudioBankCloseReadNative(cache.Bank)
			return nil
		}
	}
	sample := (*audioCachedSampleNative)(item)
	sample.ID, sample.Cache = id, cache
	sample.Link.init()
	sample.Refs = 0
	initAudioBuffer_487C30(unsafe.Pointer(&sample.Buffer))
	sample.Buffer.Format = &sample.Format
	remaining := AudioBankRemainingNative(cache.Bank)
	for remaining != 0 {
		n := uint32(cache.ChunkSize)
		if int32(n) > int32(remaining) {
			n = remaining
		}
		chunk := takeAudioPoolRecord_4BD2E0(cache.Chunks)
		for chunk == nil && cache.evictSample_4BD600() {
			chunk = takeAudioPoolRecord_4BD2E0(cache.Chunks)
		}
		if chunk == nil {
			sample.recycle_4BD690()
			return nil
		}
		data := unsafe.Add(chunk, unsafe.Sizeof(AudioChunkNative{}))
		initAudioChunk_487D30(chunk, data, int32(n))
		appendAudioChunk_487C50(unsafe.Pointer(&sample.Buffer), chunk)
		read := AudioBankReadNative(cache.Bank, (*byte)(data), int32(n))
		if uint32(read) != n {
			sample.recycle_4BD690()
			return nil
		}
		remaining -= uint32(read)
	}
	readAudioBankPlaybackFormat_486AA0(cache.Bank, id, &sample.Format[0])
	cache.LRU.prepend(&sample.Link)
	sample.Loaded = 1
	AudioBankCloseReadNative(cache.Bank)
	return sample
}

func (cache *audioCacheNative) evictSample_4BD600() bool {
	head := &cache.LRU
	for node := head.Prev; node != nil && node != head; node = node.Prev {
		sample := (*audioCachedSampleNative)(unsafe.Pointer(node))
		if sample.referenceCount_4BD680() == 0 {
			sample.recycle_4BD690()
			return true
		}
	}
	return false
}

func (sample *audioCachedSampleNative) retain_4BD650() *audioCachedSampleNative {
	sample.Refs++
	return sample
}

func (sample *audioCachedSampleNative) release_4BD660() int32 {
	sample.Refs--
	result := int32(sample.Refs)
	if result < 0 {
		sample.Refs = 0
	}
	return result
}

func (sample *audioCachedSampleNative) referenceCount_4BD680() uint32 { return sample.Refs }

func (sample *audioCachedSampleNative) recycle_4BD690() unsafe.Pointer {
	sample.Link.remove()
	for node := sample.Buffer.Chunks.first(); node != nil; node = sample.Buffer.Chunks.first() {
		chunk := (*AudioChunkNative)(unsafe.Pointer(node))
		chunk.Link.remove()
		clearAudioChunkBuffer_487D60(unsafe.Pointer(chunk))
		returnAudioPoolRecord_4BD300(sample.Cache.Chunks, unsafe.Pointer(chunk))
	}
	return returnAudioPoolRecord_4BD300(sample.Cache.Samples, unsafe.Pointer(sample))
}

func (sample *audioCachedSampleNative) sampleBuffer_4BD710() *AudioBufferNative {
	return &sample.Buffer
}
