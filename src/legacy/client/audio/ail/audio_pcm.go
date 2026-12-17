//go:build !server

package ail

import (
	"encoding/binary"
	"io"
)

func newPCMDecoder(r *wavReader, hr io.Reader, wf waveFormat, hdr []byte) (*pcmDecoder, error) {
	d := &pcmDecoder{
		r:          r,
		sampleRate: int(wf.samplesPerSec),
		channels:   int(wf.channels),
	}
	audioLog.Printf("PCM stream: %q, %d channels", r.Name(), wf.channels)
	return d, nil
}

type pcmDecoder struct {
	r          *wavReader
	position   int
	sampleRate int
	buf        []byte
	channels   int
}

func (*pcmDecoder) Format() string {
	return "PCM"
}

func (d *pcmDecoder) Channels() int {
	return d.channels
}

func (d *pcmDecoder) SampleRate() int {
	return d.sampleRate
}

func (d *pcmDecoder) Close() {}

// The Miles mixer at 2101D651 treats PCM bytes as unsigned and PCM words as signed.
func decodeSamplePCM_2101D651(dst []int16, data []byte, sixteenBit bool) []int16 {
	if sixteenBit {
		for i := range len(data) / 2 {
			dst = append(dst, int16(binary.LittleEndian.Uint16(data[2*i:])))
		}
		return dst
	}
	for _, b := range data {
		dst = append(dst, (int16(b)-128)<<8)
	}
	return dst
}

func (d *pcmDecoder) Decode(out []int16) (int, bool) {
	n := len(out) * 2
	if cap(d.buf) < n {
		d.buf = make([]byte, n)
	} else {
		d.buf = d.buf[:n]
	}
	n, err := d.r.Read(d.buf)
	d.buf = d.buf[:n]
	decoded := decodeSamplePCM_2101D651(out[:0], d.buf, true)
	d.position += n / 2 / d.channels
	if n == 0 && err != nil {
		return 0, false
	}
	return len(decoded), true
}

func (d *pcmDecoder) Seek(position int) {
	d.position = 0
	position = max(position, 0)
	frameBytes := 2 * d.channels
	if frameBytes <= 0 {
		return
	}
	// wavReader.Seek has rewound the RIFF chunks. Consume complete frames
	// through its buffered reader so read-ahead and truncated data stay honest.
	for d.position < position {
		size, err := d.r.ChunkSize()
		if err != nil {
			return
		}
		frames := min(position-d.position, size/frameBytes)
		if frames == 0 {
			return
		}
		n, err := io.CopyN(io.Discard, d.r, int64(frames)*int64(frameBytes))
		d.position += int(n) / frameBytes
		if err != nil {
			return
		}
	}
}

func (d *pcmDecoder) Position() int {
	return d.position
}
