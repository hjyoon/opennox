//go:build !server

package ail

// mixSample_2100E760 adds one voice to the build buffer until the fragment or
// the sample's available input ends. The input callbacks run after this pass.
func (s *audioSample) mixSample_2100E760(dst []int32, scratch []int16) int {
	s.bmu.Lock()
	channels := 1
	if s.format&SampleFormatStereo != 0 {
		channels = 2
	}
	adpcm := s.format&SampleFormatADPCM != 0
	sixteenBit := s.format&SampleFormat16Bit != 0
	bytesPerFrame := channels
	if sixteenBit {
		bytesPerFrame *= 2
	}
	stereoPCM8 := channels == 2 && !sixteenBit && !adpcm
	left, right := milesStereoScales_21010270(s.volume, s.pan)

	written, completed := 0, 0
	ended := false
	for written < len(dst)/2 {
		buf := &s.buffers[s.current]
		outputFrames := len(dst)/2 - written
		var decoded []int16
		if adpcm {
			if buf.pos < len(buf.buf) {
				decoded = s.stageADPCM_2100EA05(buf, outputFrames, channels)
			}
		} else {
			// Include the source frames the converter advances over after
			// writing the final destination frame.
			inputFrames := int(uint64(outputFrames)*uint64(s.playbackRate)/milesPlaybackRate_431212+s.rateState.phase/milesRateUnit) + 2
			frames := min(inputFrames, (len(buf.buf)-buf.pos)/bytesPerFrame)
			if frames != 0 {
				decoded = decodeSamplePCM_2101D651(s.d.decodePCM[:0], buf.buf[buf.pos:buf.pos+frames*bytesPerFrame], sixteenBit)
				s.d.decodePCM = decoded
			}
		}
		if len(decoded) == 0 {
			completed++
			if s.endsAfterCurrentBuffer() {
				ended = true
				break
			}
			next := s.current ^ 1
			if alternate := &s.buffers[next]; len(alternate.buf) == 0 || alternate.pos != 0 {
				break
			}
			s.current = next
			continue
		}

		converted, consumed := s.rateState.renderPCM_2101D651(scratch[:outputFrames*channels], decoded, channels, s.playbackRate, stereoPCM8)
		if !adpcm {
			if converted == 0 {
				ended = true
				break
			}
			buf.pos += consumed / channels * bytesPerFrame
		}
		written += addMilesPCM_2101D651(dst[2*written:], scratch[:converted], channels, left, right)
	}
	if ended {
		s.status.Store(SampleStatusDone)
		if s.mixedPlayback != nil {
			s.mixedPlayback.finished = true
		}
	}
	s.bmu.Unlock()
	s.notifyEndCallbacks(completed, ended)
	return written
}

func addMilesPCM_2101D651(dst []int32, pcm []int16, channels int, left, right int32) int {
	frames := len(pcm) / channels
	for i := range frames {
		dst[2*i] += int32(pcm[i*channels]) * left
		dst[2*i+1] += int32(pcm[i*channels+channels-1]) * right
	}
	return frames
}

func (s *audioSample) stageADPCM_2100EA05(buf *audioSampleBuf, outputFrames, channels int) []int16 {
	// Miles rounds the decoded input window up to a multiple of four
	// bytes. It advances the compressed cursor even if the converter
	// leaves some of this window unused.
	bytes := int(uint64(outputFrames) * uint64(s.playbackRate) * uint64(channels*2) / milesPlaybackRate_431212)
	const maxStagingBytes = 2048
	samples := min(maxStagingBytes, max(4, (bytes+3)&^3)) / 2
	blockBytes := int(s.blockSize)
	if blockBytes < 4*channels || (channels == 2 && blockBytes%8 != 0) {
		return nil
	}
	if cap(s.d.decodePCM) < samples {
		s.d.decodePCM = make([]int16, samples)
	}
	return s.mixedADPCM.decode(s.d.decodePCM[:samples], buf, blockBytes, channels)
}

// The mono and stereo decoders at 2101D8FD and 2101DA0A fetch compressed
// groups of eight frames. Pending frames from a fetched group survive a
// staging call even after the compressed cursor has moved past that group.
type milesADPCMState struct {
	channels       [2]imaADPCMChannel
	group          [16]int16
	position       int
	length         int
	blockRemaining int
}

func (a *milesADPCMState) decode(out []int16, buf *audioSampleBuf, blockBytes, channels int) []int16 {
	groupBytes := 4 * channels
	written := 0
	for written < len(out) {
		if a.position < a.length {
			n := copy(out[written:], a.group[a.position:a.length])
			a.position += n
			written += n
			continue
		}
		remaining := len(buf.buf) - buf.pos
		if a.blockRemaining == 0 {
			if remaining < blockBytes {
				break
			}
			for channel := range channels {
				a.channels[channel] = readIMAADPCMHeader(buf.buf[buf.pos+4*channel:])
				a.group[channel] = a.channels[channel].predictor
			}
			a.position, a.length = 0, channels
			a.blockRemaining = blockBytes - groupBytes
			buf.pos += groupBytes
			continue
		}
		size := min(groupBytes, a.blockRemaining)
		if remaining < size {
			break
		}
		for i, value := range buf.buf[buf.pos : buf.pos+size] {
			channel, pair := i/4, i%4
			first, second := a.channels[channel].decodeByte(value)
			a.group[2*pair*channels+channel] = first
			a.group[(2*pair+1)*channels+channel] = second
		}
		a.position, a.length = 0, 2*size
		a.blockRemaining -= size
		buf.pos += size
	}
	return out[:written]
}
