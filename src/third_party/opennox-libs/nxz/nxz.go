package nxz

import (
	"fmt"
	"io"
	"slices"

	"github.com/icza/bitio"
)

const (
	symbols    = 274
	windowSize = 0x10000
	rebuildCnt = 8192
)

var lenTable = [][2]int{
	{1, 0x008},
	{2, 0x00A},
	{3, 0x00E},
	{4, 0x016},
	{5, 0x026},
	{6, 0x046},
	{7, 0x086},
	{8, 0x106},
}

var distTable = [][2]int{
	{0, 0x00},
	{0, 0x01},
	{1, 0x02},
	{2, 0x04},
	{3, 0x08},
	{4, 0x10},
	{5, 0x20},
	{6, 0x40},
}

var initialInd = [16][2]int{
	{0x02, 0x00},
	{0x03, 0x04},
	{0x03, 0x0C},
	{0x04, 0x14},
	{0x04, 0x24},
	{0x04, 0x34},
	{0x04, 0x44},
	{0x04, 0x54},
	{0x04, 0x64},
	{0x04, 0x74},
	{0x04, 0x84},
	{0x04, 0x94},
	{0x04, 0xA4},
	{0x05, 0xB4},
	{0x05, 0xD4},
	{0x05, 0xF4},
}

var initialSymbols = func() [symbols]int {
	var order [symbols]int
	for i := range 16 {
		order[i] = 0x100 + i
	}
	copy(order[16:], []int{0, 0x20, 0x30, 0xff})
	pos := 20
	for sym := 1; sym < symbols; sym++ {
		if sym == 0x20 || sym == 0x30 || sym == 0xff || (sym >= 0x100 && sym <= 0x10f) {
			continue
		}
		order[pos] = sym
		pos++
	}
	return order
}()

type Reader struct {
	br   *bitio.Reader
	buf  []byte
	read int
	sym  [symbols]int
	ind  [16][2]int
	cnt  [symbols]int
	win  [windowSize]byte
	wpos uint
	err  error
}

func NewReader(r io.Reader) *Reader {
	return &Reader{
		br:  bitio.NewReader(r),
		sym: initialSymbols,
		ind: initialInd,
	}
}

// Reset starts a new stream while reusing the reader's decode buffers.
func (r *Reader) Reset(src io.Reader) {
	r.br = bitio.NewReader(src)
	r.buf = r.buf[:0]
	r.read = 0
	r.sym = initialSymbols
	r.ind = initialInd
	clear(r.cnt[:])
	clear(r.win[:])
	r.wpos = 0
	r.err = nil
}

func (r *Reader) rebuild() {
	for i := range r.sym {
		r.sym[i] = i
	}
	slices.SortFunc(r.sym[:], func(x1, x2 int) int {
		return ((r.cnt[x2] << 16) + x2) - ((r.cnt[x1] << 16) + x1)
	})
}

func (r *Reader) readBits(n byte) (uint64, error) {
	if n == 0 {
		return 0, nil
	}
	return r.br.ReadBits(n)
}

func (r *Reader) decodeMore() {
	r.buf = r.buf[:0]
	r.read = 0
	for len(r.buf) < 256 {
		code, err := r.readBits(4)
		if err != nil {
			r.err = err
			return
		}
		bits := r.ind[code][0]
		offs := r.ind[code][1]
		ind, err := r.readBits(byte(bits))
		if err != nil {
			r.err = err
			return
		}
		ind += uint64(offs)
		if int(ind) >= len(r.sym) {
			r.err = fmt.Errorf("nxz: invalid index: %d vs %d", int(ind), len(r.sym))
			return
		}
		sym := r.sym[ind]
		r.cnt[sym]++
		if sym < 0x100 {
			value := byte(sym)
			r.buf = append(r.buf, value)
			r.win[r.wpos%windowSize] = value
			r.wpos++
			continue
		}
		if sym == 0x110 {
			r.rebuild()
			for i := range r.cnt {
				r.cnt[i] /= 2
			}
			bits = 0
			offs = 0
			for i := 0; i < 16; i++ {
				for {
					b, err := r.br.ReadBool()
					if err != nil {
						r.err = err
						return
					} else if b {
						break
					}
					bits++
				}
				r.ind[i][0] = bits
				r.ind[i][1] = offs
				offs += 1 << bits
			}
			continue
		}
		if sym >= 0x111 {
			continue // TODO: a workaround? or is it an end opcode?
		}
		// LZ77
		leng := uint64(4)
		if sym < 0x108 {
			leng += uint64(sym - 0x100)
		} else {
			ind = uint64(sym - 0x108)
			bits = lenTable[ind][0]
			offs = lenTable[ind][1]
			b, err := r.readBits(byte(bits))
			if err != nil {
				r.err = err
				return
			}
			leng += uint64(offs) + b
		}

		code, err = r.readBits(3)
		if err != nil {
			r.err = err
			return
		}
		bits = distTable[code][0]
		offs = distTable[code][1]
		b, err := r.readBits(byte(bits) + 9)
		if err != nil {
			r.err = err
			return
		}
		dist := (uint64(offs) << 9) + b
		r.copyMatch(int(leng), int(dist))
	}
}

func (r *Reader) copyMatch(length, distance int) {
	if distance == 0 {
		// The ring offset wraps to the oldest byte in the window.
		distance = windowSize
	}
	start := len(r.buf)
	r.buf = slices.Grow(r.buf, length)[:start+length]
	match := r.buf[start:]

	// Read one pattern from the history before writes can overwrite it.
	seed := match[:min(length, distance)]
	offset := (r.wpos - uint(distance)) % windowSize
	n := copy(seed, r.win[offset:])
	copy(seed[n:], r.win[:len(seed)-n])

	// Overlapping matches repeat the pattern that was just decoded.
	for n := len(seed); n < length; {
		n += copy(match[n:], match[:n])
	}
	n = copy(r.win[r.wpos%windowSize:], match)
	copy(r.win[:length-n], match[n:])
	r.wpos += uint(length)
}

func (r *Reader) Read(p []byte) (int, error) {
	total := 0
	for len(p) > 0 {
		n := copy(p, r.buf[r.read:])
		r.read += n
		p = p[n:]
		total += n
		if len(p) > 0 {
			if r.err != nil {
				return total, r.err
			}
			r.decodeMore()
		}
	}
	return total, nil
}
