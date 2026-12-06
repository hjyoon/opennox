package noxrender

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"image"
	"io"
)

const (
	auxPCXHeaderSize  = 128
	auxPCXPlaneLimit  = 640 // GAME.EXE reserves 640 by 640 bytes per RGB plane.
	auxPCXPaletteSize = 256 * 3
)

// decodeAuxPCX_4C57C0 reads the PC Paintbrush file used by the auxiliary
// catalogue. GAME.EXE PE32 file offset 0x0C57C0.
func decodeAuxPCX_4C57C0(file io.ReadSeeker) (*image.NRGBA, error) {
	var header [auxPCXHeaderSize]byte
	if _, err := io.ReadFull(file, header[:]); err != nil {
		return nil, err
	}
	if header[0] != 10 || header[1] != 5 || header[2] != 1 || header[3] != 8 {
		return nil, fmt.Errorf("unsupported auxiliary PCX header")
	}
	width := int(binary.LittleEndian.Uint16(header[8:10])) + 1
	height := int(binary.LittleEndian.Uint16(header[10:12])) + 1
	rowStride := int(binary.LittleEndian.Uint16(header[66:68]))
	if binary.LittleEndian.Uint32(header[4:8]) != 0 ||
		width > auxPCXPlaneLimit || height > auxPCXPlaneLimit ||
		rowStride < width || rowStride > auxPCXPlaneLimit {
		return nil, fmt.Errorf("invalid auxiliary PCX bounds %dx%d with row stride %d", width, height, rowStride)
	}
	planes := int(header[65])
	if planes != 1 && planes != 3 {
		return nil, fmt.Errorf("unsupported auxiliary PCX plane count %d", planes)
	}

	var palette [1 + auxPCXPaletteSize]byte
	var pixels io.Reader = file
	if planes == 1 {
		paletteStart, err := file.Seek(-int64(len(palette)), io.SeekEnd)
		if err != nil || paletteStart < auxPCXHeaderSize {
			return nil, fmt.Errorf("missing auxiliary PCX palette")
		}
		if _, err := io.ReadFull(file, palette[:]); err != nil {
			return nil, err
		}
		if palette[0] != 0x0C {
			return nil, fmt.Errorf("invalid auxiliary PCX palette marker")
		}
		if _, err := file.Seek(auxPCXHeaderSize, io.SeekStart); err != nil {
			return nil, err
		}
		pixels = io.LimitReader(file, paletteStart-auxPCXHeaderSize)
	}

	runs := auxPCXRuns{reader: bufio.NewReader(pixels)}
	row := make([]byte, rowStride*planes)
	result := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		if err := runs.fill_4C5B80(row); err != nil {
			return nil, err
		}
		for x := 0; x < width; x++ {
			pixel := result.Pix[y*result.Stride+x*4:][:4]
			if planes == 1 {
				paletteIndex := 1 + 3*int(row[x])
				copy(pixel, palette[paletteIndex:paletteIndex+3])
			} else {
				pixel[0], pixel[1], pixel[2] = row[x], row[rowStride+x], row[2*rowStride+x]
			}
			pixel[3] = 255
		}
	}
	return result, nil
}

type auxPCXRuns struct {
	reader    *bufio.Reader
	remaining int
	value     byte
}

// fill_4C5B80 retains a run's unconsumed bytes across scanline boundaries.
// GAME.EXE PE32 file offset 0x0C5B80.
func (runs *auxPCXRuns) fill_4C5B80(row []byte) error {
	for len(row) != 0 {
		if runs.remaining == 0 {
			code, err := runs.reader.ReadByte()
			if err != nil {
				return err
			}
			runs.value, runs.remaining = code, 1
			if code&0xC0 == 0xC0 {
				runs.remaining = int(code & 0x3F)
				if runs.remaining == 0 {
					return fmt.Errorf("empty auxiliary PCX run")
				}
				runs.value, err = runs.reader.ReadByte()
				if err != nil {
					return err
				}
			}
		}
		written := min(runs.remaining, len(row))
		for i := range row[:written] {
			row[i] = runs.value
		}
		runs.remaining -= written
		row = row[written:]
	}
	return nil
}
