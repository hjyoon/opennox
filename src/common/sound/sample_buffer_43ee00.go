package sound

// SampleCopyBufferSize_43EE5A is the capacity of each of the original
// playback voice's two scratch buffers.
const SampleCopyBufferSize_43EE5A = 0x4000

// FillSampleBuffer_43EE00 returns the first span directly when it supplies
// the whole slot. When several spans are needed, it joins them in scratch.
// next returns the unconsumed source bytes or an empty slice at EOF. It can
// also mark a final span. consume advances the source by the submitted bytes.
func FillSampleBuffer_43EE00(next func() ([]byte, bool), consume func(int), scratch func() []byte) []byte {
	first, last := next()
	if len(first) == 0 {
		return nil
	}
	// The original forwards a full first span even when it exceeds 16 KiB.
	consume(len(first))
	if last || len(first) >= SampleCopyBufferSize_43EE5A {
		return first
	}
	chunk, last := next()
	if len(chunk) == 0 {
		return first
	}
	out := scratch()[:len(first)]
	copy(out, first)
	for {
		count := min(SampleCopyBufferSize_43EE5A-len(out), len(chunk))
		out = append(out, chunk[:count]...)
		consume(count)
		if last || len(out) == SampleCopyBufferSize_43EE5A {
			return out
		}
		chunk, last = next()
		if len(chunk) == 0 {
			return out
		}
	}
}
