//go:build !server

package ail

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"os"

	"github.com/opennox/libs/ifs"
)

const (
	milesMusicMemory_43D779     = 0x32000
	milesDialogMemory_44D6F9    = 0xc800
	milesASIProbeBytes_21020354 = 0x1000
)

// 2101FE68 divides the requested memory among three buffers, rounded to 4 KiB.
func milesStreamBufferBytes_2101FE68(requested int) int {
	return (requested/3 + 0xfff) &^ 0xfff
}

type milesWave struct {
	start      int64
	length     int
	rate       uint32
	format     int32
	blockBytes int
}

// readMilesWave_21020050 leaves the decoder input at the first data
// chunk. A zero rate with no error selects the existing compressed codec path.
func readMilesWave_21020050(file io.ReadSeeker) (milesWave, error) {
	var riff [12]byte
	if _, err := io.ReadFull(file, riff[:]); err != nil {
		return milesWave{}, err
	}
	if string(riff[:4]) != "RIFF" || string(riff[8:]) != "WAVE" {
		return milesWave{}, fmt.Errorf("expected RIFF/WAVE")
	}
	var wave milesWave
	var chunk [8]byte
	for {
		if _, err := io.ReadFull(file, chunk[:]); err != nil {
			return milesWave{}, err
		}
		size := int64(binary.LittleEndian.Uint32(chunk[4:]))
		skip := size + size%2
		switch string(chunk[:4]) {
		case "fmt ":
			var fmtData [16]byte
			if size < int64(len(fmtData)) {
				return milesWave{}, fmt.Errorf("short WAV format chunk")
			}
			if _, err := io.ReadFull(file, fmtData[:]); err != nil {
				return milesWave{}, err
			}
			format := binary.LittleEndian.Uint16(fmtData[:])
			if format != 1 && format != 0x11 {
				return milesWave{}, nil
			}
			channels := int(binary.LittleEndian.Uint16(fmtData[2:]))
			wave.rate = binary.LittleEndian.Uint32(fmtData[4:])
			if (channels != 1 && channels != 2) || wave.rate == 0 || wave.rate > math.MaxInt32 {
				return milesWave{}, fmt.Errorf("invalid WAV channel count or sample rate")
			}
			wave.format = SampleFormatMonoPCM8
			if channels == 2 {
				wave.format |= SampleFormatStereo
			}
			wave.blockBytes = channels
			if format == 0x11 {
				wave.format |= SampleFormatMonoADPCM
				wave.blockBytes = int(binary.LittleEndian.Uint16(fmtData[12:]))
				if wave.blockBytes == 0 || wave.blockBytes%(4*channels) != 0 {
					return milesWave{}, fmt.Errorf("invalid IMA ADPCM block alignment")
				}
			} else {
				switch binary.LittleEndian.Uint16(fmtData[14:]) {
				case 8:
				case 16:
					wave.format |= SampleFormat16Bit
					wave.blockBytes *= 2
				default:
					return milesWave{}, fmt.Errorf("unsupported PCM sample width")
				}
			}
			skip -= int64(len(fmtData))
		case "data":
			if wave.rate == 0 || size > math.MaxInt32 {
				return milesWave{}, fmt.Errorf("invalid WAV data chunk")
			}
			offset, err := file.Seek(0, io.SeekCurrent)
			wave.start, wave.length = offset, int(size)
			return wave, err
		}
		if _, err := file.Seek(skip, io.SeekCurrent); err != nil {
			return milesWave{}, err
		}
	}
}

type milesWaveStream struct {
	file  *os.File
	wav   *wavReader
	mp3   *mp3FrameDecoder
	wave  milesWave
	voice audioSample

	bufferBytes     int
	mp3PositionBias int
	inMemory        bool
	prepared        bool
	addressed       bool
	pauseRequested  bool // Bit 3 of the stream flags at +0x9c.
	readError       bool
	nextByte        int64
	input           [2][]byte
}

func (m *milesWaveStream) hasPlaybackBuffer() bool {
	return m.prepared || (m.inMemory && m.addressed)
}

func openMilesWaveStream_2101FD40(d *audioDriver, name string, requested int) (*milesWaveStream, error) {
	file, err := ifs.Open(name)
	if err != nil {
		return nil, err
	}
	wave, err := readMilesWave_21020050(file)
	if err != nil || wave.rate == 0 {
		_ = file.Close()
		return nil, err
	}
	m := newMilesWaveStream(d, wave, requested)
	m.file = file
	return m, nil
}

func newMilesMP3WaveStream(d *audioDriver, wav *wavReader) (*milesWaveStream, error) {
	decoder, ok := wav.dec.(*mp3FrameDecoder)
	if !ok {
		return nil, fmt.Errorf("expected a WAV MP3 decoder")
	}
	channels, rate := decoder.Channels(), decoder.SampleRate()
	if (channels != 1 && channels != 2) || rate <= 0 || rate > math.MaxInt32 {
		return nil, fmt.Errorf("invalid WAV MP3 channel count or sample rate")
	}
	dataBytes, err := wav.ChunkSize()
	if err != nil {
		return nil, err
	}
	if dataBytes < 0 {
		return nil, fmt.Errorf("invalid WAV MP3 data length")
	}
	dataStart, err := wav.file.Seek(0, io.SeekCurrent)
	if err != nil {
		return nil, err
	}
	wave := milesWave{
		start:      dataStart,
		length:     dataBytes,
		rate:       uint32(rate),
		blockBytes: 2 * channels,
		format:     SampleFormat16Bit,
	}
	if channels == 2 {
		wave.format |= SampleFormatStereo
	}
	m := newMilesWaveStream(d, wave, milesDialogMemory_44D6F9)
	m.wav, m.mp3 = wav, decoder
	// Miles 210202F3 feeds this ASI stream from the first data chunk.
	m.mp3.input = wav.chunk
	m.mp3.dialog = new(milesMP3DialogState)
	m.mp3PositionBias = m.mp3ProbeOffset_21020BE0()
	return m, nil
}

// Miles installs a probe slot before handing the stream to the mixer.
func (m *milesWaveStream) mp3ProbeOffset_21020BE0() int {
	probe, _ := m.wav.chunk.Peek(min(m.wave.length, milesASIProbeBytes_21020354))
	start, size, _ := findMP3Frame(probe)
	if size == 0 {
		return 0
	}
	frame := probe[start : start+size]
	header := mp3FrameHeader(frame)
	if header.layer() != 3 {
		return 0
	}
	side, ok := readMP3SideInfo(frame, header)
	if !ok {
		return 0
	}
	position := start + side.mainDataOffset
	if m.inMemory {
		return position
	}
	// The buffered stream subtracts the probe slot size before the first read.
	return position - len(probe)
}

func newMilesWaveStream(d *audioDriver, wave milesWave, requested int) *milesWaveStream {
	bufferBytes := milesStreamBufferBytes_2101FE68(requested)
	m := &milesWaveStream{
		wave:        wave,
		bufferBytes: bufferBytes,
		inMemory:    wave.length < 3*bufferBytes+0x3000,
	}
	m.voice.d = d
	m.voice.resetPlayback_21010140()
	m.voice.format, m.voice.playbackRate, m.voice.blockSize = wave.format, wave.rate, uint32(wave.blockBytes)
	return m
}

func (m *milesWaveStream) close() {
	if m.wav != nil {
		m.wav.Close()
	} else {
		_ = m.file.Close()
	}
}

func (m *milesWaveStream) setPosition_21020A10(offset int) {
	m.readError = false
	if m.mp3 != nil {
		// 2101278E and 21020B60 call ASI_stream_seek after an in-memory
		// seek or a seek with a prepared buffered sample.
		if m.inMemory || m.prepared {
			m.mp3PositionBias = 0
			m.mp3.seekMilesASI_22001A00()
		}
		m.seekMP3Input(offset)
		m.voice.pendingPCM = m.voice.pendingPCM[:0]
	} else {
		// The buffered stream rounds compressed seeks to a block, with a
		// half-block tie rounded down. The in-memory sample also aligns PCM.
		blockBytes := int64(m.wave.blockBytes)
		pos := min(math.MaxUint32, int64(max(0, offset)))
		if m.wave.format&SampleFormatADPCM != 0 {
			pos = (pos + (blockBytes-1)/2) / blockBytes * blockBytes
		}
		pos = min(pos, int64(m.wave.length))
		if m.inMemory {
			pos = (pos + blockBytes/2) / blockBytes * blockBytes
			pos = min(pos, int64(m.wave.length))
		}
		m.nextByte = pos
	}
	m.prepared = false
	m.voice.buffers = [2]audioSampleBuf{}
	m.voice.current = 0
	m.voice.rateState = milesSampleRateState{}
	m.voice.mixedADPCM = milesADPCMState{}
}

func (m *milesWaveStream) restart_21020C70() {
	if m.inMemory && m.mp3 != nil {
		// 21010500 resets the addressed sample's cursor. The ASI continues
		// with its pending PCM and decoder history before consuming bytes.
		m.seekMP3Input(0)
		m.voice.pendingPCM = m.voice.pendingPCM[:0]
		m.voice.rateState = milesSampleRateState{}
		return
	}
	m.setPosition_21020A10(0)
}

func (m *milesWaveStream) seekMP3Input(offset int) {
	offset = min(m.wave.length, max(0, offset))
	_, err := m.wav.file.Seek(m.wave.start+int64(offset), io.SeekStart)
	m.readError = err != nil
	if m.readError {
		return
	}
	m.wav.openChunk(m.wave.length - offset)
	m.wav.chunkPos = 0
	m.mp3.bufOff, m.mp3.bufSz = 0, 0
	m.mp3.eof = false
	m.mp3.encodedPosition = int64(offset)
}

func (m *milesWaveStream) position_21020BE0() int {
	if m.readError {
		return -1
	}
	if m.mp3 != nil {
		pos := m.mp3.encodedPosition + int64(m.mp3PositionBias)
		if !m.inMemory {
			// 21020C5B divides the unsigned 32-bit buffered cursor.
			return int(uint64(uint32(pos)) % (uint64(m.wave.length) + 1))
		}
		return int(pos)
	}
	pos := m.nextByte
	for _, slot := range m.voice.buffers {
		pos -= int64(len(slot.buf) - slot.pos)
	}
	return int(min(pos, math.MaxInt))
}

func (m *milesWaveStream) readSlot(slot byte) {
	buf := &m.voice.buffers[slot]
	if buf.pos != len(buf.buf) {
		return
	}
	size := int(int64(m.wave.length) - m.nextByte)
	if !m.inMemory {
		// Keep whole IMA blocks together at input swaps.
		blockBytes := m.wave.blockBytes
		size = min(size, m.bufferBytes/blockBytes*blockBytes)
	}
	if size == 0 || m.readError {
		*buf = audioSampleBuf{end: true}
		return
	}
	if cap(m.input[slot]) < size {
		m.input[slot] = make([]byte, size)
	}
	n, err := m.file.ReadAt(m.input[slot][:size], m.wave.start+m.nextByte)
	m.readError = err != nil
	m.nextByte += int64(n)
	*buf = audioSampleBuf{buf: m.input[slot][:n], end: n == 0}
}

func (m *milesWaveStream) prepare_2101FB60() {
	if m.prepared {
		return
	}
	// 2101FB96 installs the first in-memory sample address and starts
	// it from zero, replacing any seek made before it had an address.
	if m.mp3 != nil {
		if m.inMemory && !m.addressed && m.mp3.encodedPosition != 0 {
			m.seekMP3Input(0)
		}
		m.mp3PositionBias = 0
	} else {
		if m.inMemory && !m.addressed {
			m.nextByte = 0
		}
		m.voice.singleSlot = m.inMemory
		m.readSlot(0)
		m.voice.status.Store(SampleStatusPlaying)
	}
	m.prepared, m.addressed = true, true
}

func (m *milesWaveStream) mixFragment(build []int32, scratch []int16) (int, bool) {
	m.prepare_2101FB60()
	if m.mp3 != nil {
		return m.mixMP3Fragment(build, scratch)
	}
	if !m.inMemory {
		m.readSlot(m.voice.current ^ 1)
	}
	frames := m.voice.mixSample_2100E760(build, scratch)
	return frames, m.voice.status.Load() == SampleStatusDone
}

func (m *milesWaveStream) mixMP3Fragment(build []int32, scratch []int16) (int, bool) {
	// Miles 2100E760 stops on the next mixer call once the encoded slots
	// are exhausted. The ASI may still have PCM from its last MP3 frame.
	if m.readError || m.mp3.encodedPosition >= int64(m.wave.length) {
		return 0, true
	}
	channels := m.mp3.Channels()
	outputFrames := len(build) / 2
	inputFrames := outputFrames
	if rate := m.voice.playbackRate; rate != milesPlaybackRate_431212 {
		inputFrames = int(uint64(outputFrames)*uint64(rate)/milesPlaybackRate_431212+
			m.voice.rateState.phase/milesRateUnit) + 2
	}
	samples := inputFrames * channels
	d := m.voice.d
	if cap(d.decodePCM) < samples {
		d.decodePCM = make([]int16, samples)
	}
	pcm := d.decodePCM[:samples]
	ready := copy(pcm, m.voice.pendingPCM)
	var done bool
	for ready < samples {
		n, ok := m.mp3.Decode(pcm[ready:])
		ready += n
		if !ok || n == 0 {
			done = true
			break
		}
	}
	rendered, consumed := m.voice.rateState.renderPCM_2101D651(scratch[:outputFrames*channels], pcm[:ready], channels, m.voice.playbackRate, false)
	m.voice.pendingPCM = append(m.voice.pendingPCM[:0], pcm[consumed:ready]...)
	left, right := milesStereoScales_21010270(m.voice.volume, m.voice.pan)
	return addMilesPCM_2101D651(build, scratch[:rendered], channels, left, right), done
}
