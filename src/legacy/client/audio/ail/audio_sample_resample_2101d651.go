//go:build !server

package ail

// GAME.EXE 00431212 requests a 22,050 Hz WaveOut mixer.
const milesPlaybackRate_431212 = 22050
const milesRateUnit = 1 << 16

type milesSampleRateState struct {
	phase uint64
	last  [2]int32
}

// renderPCM_2101D651 converts a span of interleaved PCM to the WaveOut rate.
// It reports the number of PCM values written and consumed.
func (r *milesSampleRateState) renderPCM_2101D651(dst, src []int16, channels int, rate uint32, stereoPCM8 bool) (written, consumed int) {
	if rate == 0 || len(src) == 0 || len(dst) == 0 {
		return 0, 0
	}
	if rate == milesPlaybackRate_431212 {
		n := copy(dst, src)
		return n, n
	}
	step := uint64(rate) * milesRateUnit / milesPlaybackRate_431212
	if step <= milesRateUnit {
		return r.interpolatePCM(dst, src, channels, step)
	}
	return r.averagePCM(dst, src, channels, step, stereoPCM8)
}

func (r *milesSampleRateState) interpolatePCM(dst, src []int16, channels int, step uint64) (out, in int) {
	// 2101D6F0 restores the fractional part of the previous phase.
	r.phase &= milesRateUnit - 1
	for out < len(dst) && in < len(src) {
		fraction := int32(r.phase)
		for channel := range channels {
			sample := int32(src[in+channel])
			previous := r.last[channel]
			// Miles shifts each weighted term separately, then updates the
			// previous sample even when the input pointer has not advanced.
			previousContribution := previous * (milesRateUnit - 1 - fraction) >> 16
			currentContribution := sample * fraction >> 16
			dst[out+channel] = int16(previousContribution + currentContribution)
			r.last[channel] = sample
		}
		out += channels
		r.phase += step
		in += int(r.phase>>16) * channels
		r.phase &= milesRateUnit - 1
	}
	return out, in
}

func (r *milesSampleRateState) averagePCM(dst, src []int16, channels int, step uint64, stereoPCM8 bool) (out, in int) {
	total := [2]int64{int64(src[0]), int64(src[channels-1])}
	count := int64(1)
	right := channels - 1
	if stereoPCM8 {
		// 21019CF2 reads the left byte again for subsequent frames in a
		// downsampled 8-bit stereo group. Keep that WaveOut behavior.
		right = 0
	}
	for out < len(dst) {
		reciprocal := milesRateUnit / count // 21042880.
		for channel := range channels {
			sample := int32(total[channel] * reciprocal >> 16)
			dst[out+channel] = int16(sample)
			r.last[channel] = sample
		}
		out += channels
		r.phase += step
		total = [2]int64{}
		count = 0
		for r.phase >= milesRateUnit {
			r.phase -= milesRateUnit
			in += channels
			if in >= len(src) {
				return out, in
			}
			total[0] += int64(src[in])
			total[1] += int64(src[in+right])
			count++
		}
	}
	return out, in
}
