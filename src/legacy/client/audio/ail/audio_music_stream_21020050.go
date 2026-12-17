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

// GAME.EXE 0043D779 requests 0x32000 bytes. Miles 2101FE68 divides
// them among three read buffers and rounds each up to a 4 KiB boundary.
const milesMusicReadBytes_2101FE68 = (0x32000/3 + 0xfff) &^ 0xfff

type milesMusicWave struct {
	start      int64
	length     int
	rate       uint32
	format     int32
	blockBytes int
}

// readMilesMusicWave_21020050 leaves the decoder input at the first data
// chunk. A zero rate with no error selects the existing compressed codec path.
func readMilesMusicWave_21020050(file io.ReadSeeker) (milesMusicWave, error) {
	var riff [12]byte
	if _, err := io.ReadFull(file, riff[:]); err != nil {
		return milesMusicWave{}, err
	}
	if string(riff[:4]) != "RIFF" || string(riff[8:]) != "WAVE" {
		return milesMusicWave{}, fmt.Errorf("expected RIFF/WAVE")
	}
	var wave milesMusicWave
	var chunk [8]byte
	for {
		if _, err := io.ReadFull(file, chunk[:]); err != nil {
			return milesMusicWave{}, err
		}
		size := int64(binary.LittleEndian.Uint32(chunk[4:]))
		skip := size + size%2
		switch string(chunk[:4]) {
		case "fmt ":
			var fmtData [16]byte
			if size < int64(len(fmtData)) {
				return milesMusicWave{}, fmt.Errorf("short WAV format chunk")
			}
			if _, err := io.ReadFull(file, fmtData[:]); err != nil {
				return milesMusicWave{}, err
			}
			format := binary.LittleEndian.Uint16(fmtData[:])
			if format != 1 && format != 0x11 {
				return milesMusicWave{}, nil
			}
			channels := int(binary.LittleEndian.Uint16(fmtData[2:]))
			wave.rate = binary.LittleEndian.Uint32(fmtData[4:])
			if (channels != 1 && channels != 2) || wave.rate == 0 || wave.rate > math.MaxInt32 {
				return milesMusicWave{}, fmt.Errorf("invalid WAV channel count or sample rate")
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
					return milesMusicWave{}, fmt.Errorf("invalid IMA ADPCM block alignment")
				}
			} else {
				switch binary.LittleEndian.Uint16(fmtData[14:]) {
				case 8:
				case 16:
					wave.format |= SampleFormat16Bit
					wave.blockBytes *= 2
				default:
					return milesMusicWave{}, fmt.Errorf("unsupported PCM sample width")
				}
			}
			skip -= int64(len(fmtData))
		case "data":
			if wave.rate == 0 || size > math.MaxInt32 {
				return milesMusicWave{}, fmt.Errorf("invalid WAV data chunk")
			}
			offset, err := file.Seek(0, io.SeekCurrent)
			wave.start, wave.length = offset, int(size)
			return wave, err
		}
		if _, err := file.Seek(skip, io.SeekCurrent); err != nil {
			return milesMusicWave{}, err
		}
	}
}

type milesMusicStream struct {
	file  *os.File
	wave  milesMusicWave
	voice audioSample

	inMemory  bool
	prepared  bool
	addressed bool
	readError bool
	nextByte  int
	input     [2][]byte
	build     [2 * milesMixFrames_2100E145]int32
	pcm       [2 * milesMixFrames_2100E145]int16
	scratch   [2 * milesMixFrames_2100E145]int16
}

func openMilesMusicStream_2101FD40(d *audioDriver, name string) (*milesMusicStream, error) {
	file, err := ifs.Open(name)
	if err != nil {
		return nil, err
	}
	wave, err := readMilesMusicWave_21020050(file)
	if err != nil || wave.rate == 0 {
		_ = file.Close()
		return nil, err
	}
	m := &milesMusicStream{
		file:     file,
		wave:     wave,
		inMemory: wave.length < 3*milesMusicReadBytes_2101FE68+0x3000,
	}
	m.voice.d = d
	m.voice.resetPlayback_21010140()
	m.voice.format, m.voice.playbackRate, m.voice.blockSize = wave.format, wave.rate, uint32(wave.blockBytes)
	return m, nil
}

func (m *milesMusicStream) setPosition_21020A10(offset int) {
	// The buffered stream rounds compressed seeks to a block, with a
	// half-block tie rounded down. The in-memory sample also aligns PCM.
	pos := min(math.MaxUint32, int64(max(0, offset)))
	blockBytes := int64(m.wave.blockBytes)
	if m.wave.format&SampleFormatADPCM != 0 {
		pos = (pos + (blockBytes-1)/2) / blockBytes * blockBytes
	}
	pos = min(pos, int64(m.wave.length))
	if m.inMemory {
		pos = (pos + blockBytes/2) / blockBytes * blockBytes
		pos = min(pos, int64(m.wave.length))
	}
	m.nextByte = int(pos)
	m.prepared, m.readError = false, false
	m.voice.buffers = [2]audioSampleBuf{}
	m.voice.current = 0
	m.voice.rateState = milesSampleRateState{}
	m.voice.mixedADPCM = milesADPCMState{}
}

func (m *milesMusicStream) position_21020BE0() int {
	if m.readError {
		return -1
	}
	pos := m.nextByte
	for _, slot := range m.voice.buffers {
		pos -= len(slot.buf) - slot.pos
	}
	return pos
}

func (m *milesMusicStream) readSlot(slot byte) {
	buf := &m.voice.buffers[slot]
	if buf.pos != len(buf.buf) {
		return
	}
	size := m.wave.length - m.nextByte
	if !m.inMemory {
		// Keep whole IMA blocks together at input swaps.
		blockBytes := m.wave.blockBytes
		size = min(size, milesMusicReadBytes_2101FE68/blockBytes*blockBytes)
	}
	if size == 0 || m.readError {
		*buf = audioSampleBuf{end: true}
		return
	}
	if cap(m.input[slot]) < size {
		m.input[slot] = make([]byte, size)
	}
	n, err := m.file.ReadAt(m.input[slot][:size], m.wave.start+int64(m.nextByte))
	m.readError = err != nil
	m.nextByte += n
	*buf = audioSampleBuf{buf: m.input[slot][:n], end: n == 0}
}

func (m *milesMusicStream) mixFragment() ([]int16, bool) {
	if !m.prepared {
		// 2101FB96 installs the first in-memory sample address and starts
		// it from zero, replacing any seek made before it had an address.
		if m.inMemory && !m.addressed {
			m.nextByte = 0
		}
		m.voice.singleSlot = m.inMemory
		m.readSlot(0)
		m.prepared, m.addressed = true, true
		m.voice.status.Store(SampleStatusPlaying)
	}
	if !m.inMemory {
		m.readSlot(m.voice.current ^ 1)
	}
	clear(m.build[:])
	frames := m.voice.mixSample_2100E760(m.build[:], m.scratch[:])
	pcm := m.pcm[:2*frames]
	copyMilesMix16_2101D7EC(pcm, m.build[:len(pcm)])
	return pcm, m.voice.status.Load() == SampleStatusDone
}
