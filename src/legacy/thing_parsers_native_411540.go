package legacy

import (
	"encoding/binary"
	"runtime"
	"unsafe"

	"github.com/opennox/opennox/v1/internal/binfile"
)

// Wire words remain little-endian DWORD4. Only the memfile owner/cursor and
// tile/image sidecars are native pointers. Short reads consume available bytes
// to end, return zero, and retain completed writes; there is no rollback.
type thingParserCursor struct {
	f  *binfile.MemFile
	ok bool
}

func newThingParserCursor(f *binfile.MemFile) *thingParserCursor {
	_, ok := f.CheckedOffset()
	return &thingParserCursor{f: f, ok: ok}
}

func (s *thingParserCursor) take(n int) []byte {
	if !s.ok {
		return nil
	}
	data := s.f.Data()
	if n < 0 || n > len(data) {
		s.ok = false
		s.f.Skip(len(data))
		return nil
	}
	if n == 0 {
		return nil
	}
	s.f.Skip(n)
	return data[:n]
}
func (s *thingParserCursor) skip(n int) { s.take(n) }
func (s *thingParserCursor) u8() byte {
	b := s.take(1)
	if !s.ok {
		return 0
	}
	return b[0]
}
func (s *thingParserCursor) i16() int16 {
	b := s.take(2)
	if !s.ok {
		return 0
	}
	return int16(binary.LittleEndian.Uint16(b))
}
func (s *thingParserCursor) u32() uint32 {
	b := s.take(4)
	if !s.ok {
		return 0
	}
	return binary.LittleEndian.Uint32(b)
}
func (s *thingParserCursor) alignedByte() byte {
	if !s.ok {
		return 0
	}
	off, _ := s.f.CheckedOffset()
	s.skip((-off) & 7)
	b := s.take(8)
	if !s.ok {
		return 0
	}
	return b[0]
}
func (s *thingParserCursor) stringSkip() {
	n := s.u8()
	if s.ok {
		s.skip(int(n))
	}
}
func (s *thingParserCursor) imageRef() {
	v := s.u32()
	if !s.ok {
		return
	}
	if v == 0xffffffff {
		s.skip(1)
		s.stringSkip()
	}
}
func (s *thingParserCursor) result(v bool) int32 {
	if s.ok && v {
		return 1
	}
	return 0
}

// The unchanged public buffer ABI requires at least 256 writable bytes, as its
// BYTE lengths can request 255+NUL. Existing Go callers supply 256 KiB. No Go
// pointer is reconstructed from a wire DWORD. Empty nonterminated copies are lazy.
func thingParserScratch(p unsafe.Pointer, data []byte, nul bool) bool {
	n := len(data)
	if nul {
		n++
	}
	if n == 0 {
		return true
	}
	if p == nil {
		return false
	}
	out := unsafe.Slice((*byte)(p), n)
	copy(out, data)
	if nul {
		out[len(data)] = 0
	}
	runtime.KeepAlive(p)
	return true
}

func readFloorDefinition_411540(f *binfile.MemFile, scratch unsafe.Pointer) int32 {
	if *thingTileCountCell411540() >= 176 {
		return 0
	}
	definition := thingTileOwner411540(*thingTileCountCell411540())
	cursor := newThingParserCursor(f)
	cursor.skip(4)
	nameLength := cursor.u8()
	if !cursor.ok {
		return 0
	}
	// The old stack name is 32 bytes. Long BYTE names are a declared rejected
	// malformed domain, with the cursor immediately after the length byte.
	if nameLength >= 32 {
		return 0
	}
	name := cursor.take(int(nameLength))
	if !cursor.ok {
		return 0
	}
	ended := false
	for i := 0; i < 31; i++ {
		if i >= len(name) || name[i] == 0 {
			ended = true
		}
		if ended {
			definition.NameBuf[i] = 0
		} else {
			definition.NameBuf[i] = name[i]
		}
	}
	rgb := cursor.take(3)
	if !cursor.ok {
		return 0
	}
	if rgb[0] == 255 && rgb[1] == 0 && rgb[2] == 255 {
		definition.SolidColor = 0x80000000
	} else {
		// The real RGB endpoint narrows each original int argument to a BYTE;
		// do not read the old uninitialized cbuf high bytes merely to discard them.
		definition.SolidColor = thingParserColor411540(rgb[0], rgb[1], rgb[2])
	}
	definition.TextureFlags = 0
	hasNUL := false
	for _, b := range definition.NameBuf {
		if b == 0 {
			hasNUL = true
			break
		}
	}
	if !hasNUL {
		return 0
	} // Do not scan beyond an unterminated native name.
	if thingParserFacade411540(definition) == 1 {
		definition.TextureFlags |= 1
	}
	v := cursor.u32()
	if !cursor.ok {
		return 0
	}
	definition.FootstepMaterial = int32(v)
	v = cursor.u32()
	if !cursor.ok {
		return 0
	}
	definition.SurfaceFlags = int32(v)
	b := cursor.u8()
	if !cursor.ok {
		return 0
	}
	definition.ReservedVariantByte = b
	b = cursor.u8()
	if !cursor.ok {
		return 0
	}
	definition.VariantRows = b
	b = cursor.u8()
	if !cursor.ok {
		return 0
	}
	definition.VariantColumns = b
	b = cursor.u8()
	if !cursor.ok {
		return 0
	}
	definition.ImagesPerVariant = b
	definition.ImageIndexOffset = 0
	b = cursor.u8()
	if !cursor.ok {
		return 0
	}
	definition.SurfaceTag, definition.SurfaceTagCopy = b, b
	definition.VariantCount = uint16(uint32(definition.VariantColumns) * uint32(definition.VariantRows))
	imageCount := int(definition.VariantColumns) * int(definition.VariantRows) * int(definition.ImagesPerVariant)
	definition.ImageReferences = nil
	for i := 0; i < imageCount; i++ {
		imageRef := cursor.u32()
		if !cursor.ok {
			return 0
		}
		if !thingParserScratch(scratch, []byte{thingFloorScratchByte411540()}, false) {
			return 0
		}
		if imageRef == 0xffffffff {
			cursor.skip(1)
			size := cursor.u8()
			data := cursor.take(int(size))
			if !cursor.ok {
				return 0
			}
			if !thingParserScratch(scratch, data, true) {
				return 0
			}
		}
	}
	(*thingTileCountCell411540())++
	runtime.KeepAlive(f)
	runtime.KeepAlive(scratch)
	return 1
}

func thingReadEdgeNative411850(f *binfile.MemFile, scratch unsafe.Pointer) int32 {
	i := *thingEdgeCountCell411850()
	if i >= 64 {
		return 0
	}
	s := newThingParserCursor(f)
	s.skip(4)
	n := s.u8()
	if !s.ok {
		return 0
	}
	if n >= 32 {
		return 0
	}
	name := s.take(int(n))
	if !s.ok {
		return 0
	}
	// strcpy stops at an embedded NUL, while the file cursor consumes all n bytes.
	end := len(name)
	for j, b := range name {
		if b == 0 {
			end = j
			break
		}
	}
	copy(thingEdgeBytes411850(i, 28644, end+1), append(append([]byte(nil), name[:end]...), 0))
	v := s.u32()
	if !s.ok {
		return 0
	}
	thingEdgeStore32411850(i, 28680, v)
	v = s.u32()
	if !s.ok {
		return 0
	}
	thingEdgeStore32411850(i, 28684, v)
	a := s.u8()
	if !s.ok {
		return 0
	}
	thingEdgeBytes411850(i, 28701, 1)[0] = a
	b := s.u8()
	if !s.ok {
		return 0
	}
	thingEdgeBytes411850(i, 28698, 1)[0] = b
	thingEdgeStore16411850(i, floorEdgeImageBaseIndexOffset_86240E, 0)
	c := s.u8()
	if !s.ok {
		return 0
	}
	thingEdgeBytes411850(i, 28699, 1)[0], thingEdgeBytes411850(i, 28700, 1)[0] = c, c
	flag := s.u8()
	if !s.ok || flag == 1 {
		return 0
	}
	d := s.u8()
	if !s.ok {
		return 0
	}
	thingEdgeBytes411850(i, 28697, 1)[0] = d
	e := s.u8()
	if !s.ok {
		return 0
	}
	thingEdgeBytes411850(i, 28696, 1)[0] = e
	thingEdgeStore16411850(i, 28688, uint16(2*(uint32(d)+uint32(e))))
	thingEdgeStore32411850(i, floorEdgeImageRefsOffset_862400, 0)
	*thingEdgeImageCell411850(i) = nil
	for j := 0; j < 2*int(b)*(int(d)+int(e)); j++ {
		ref := s.u32()
		if !s.ok {
			return 0
		}
		if !thingParserScratch(scratch, []byte{thingEdgeScratchByte411850()}, false) {
			return 0
		}
		if ref == 0xffffffff {
			s.skip(1)
			n := s.u8()
			data := s.take(int(n))
			if !s.ok {
				return 0
			}
			if !thingParserScratch(scratch, data, true) {
				return 0
			}
		}
	}
	if s.u32() != 0x454e4420 || !s.ok {
		return 0
	}
	(*thingEdgeCountCell411850())++
	runtime.KeepAlive(f)
	runtime.KeepAlive(scratch)
	return 1
}

func thingSkipAudioNative414D40(f *binfile.MemFile) int32 {
	s := newThingParserCursor(f)
	count := int32(s.u32())
	if !s.ok {
		return 0
	}
	if count <= 0 {
		return 1
	}
	for i := int32(0); i < count; i++ {
		n := s.u8()
		s.skip(int(n) + 9)
		for {
			n = s.u8()
			if !s.ok {
				return 0
			}
			if n == 0 {
				break
			}
			s.skip(int(n))
		}
	}
	return s.result(true)
}
func thingReadFloorNative414DB0(f *binfile.MemFile) int32 {
	s := newThingParserCursor(f)
	s.skip(4)
	n := s.u8()
	s.skip(int(n) + 12)
	a, b, c := s.u8(), s.u8(), s.u8()
	s.skip(1)
	for i := 0; i < int(a)*int(b)*int(c); i++ {
		s.imageRef()
		if !s.ok {
			return 0
		}
	}
	return s.result(s.u32() == 0x454e4420)
}
func thingReadEdgeNative414E70(f *binfile.MemFile, scratch unsafe.Pointer) int32 {
	s := newThingParserCursor(f)
	s.skip(4)
	n := s.u8()
	data := s.take(int(n))
	if !s.ok {
		return 0
	}
	if !thingParserScratch(scratch, data, false) {
		return 0
	}
	s.skip(9)
	count := s.u8()
	s.skip(1)
	flag := s.u8()
	if !s.ok || flag == 1 {
		return 0
	}
	a, b := s.u8(), s.u8()
	for i := 0; i < 2*int(count)*(int(a)+int(b)); i++ {
		s.imageRef()
		if !s.ok {
			return 0
		}
	}
	return s.result(s.u32() == 0x454e4420)
}
func thingReadWallNative414F60(f *binfile.MemFile, scratch unsafe.Pointer) int32 {
	s := newThingParserCursor(f)
	readName := func() bool {
		n := s.u8()
		data := s.take(int(n))
		return s.ok && thingParserScratch(scratch, data, true)
	}
	s.skip(4)
	if !readName() {
		return 0
	}
	s.skip(14)
	groups := s.alignedByte()
	for i := 0; i < int(groups); i++ {
		if i >= 8 {
			return 0
		}
		if !readName() {
			return 0
		}
	}
	for i := 0; i < 3; i++ {
		if !readName() {
			return 0
		}
	}
	s.skip(1)
	for i := 0; i < 15; i++ {
		records := s.alignedByte()
		if !s.ok {
			return 0
		}
		for j := 0; j < int(records); j++ {
			for k := 0; k < 4; k++ {
				s.skip(8)
				s.imageRef()
				if !s.ok {
					return 0
				}
			}
		}
	}
	return s.result(s.u32() == 0x454e4420)
}
func thingSkipSpellsNative415100(f *binfile.MemFile) int32 {
	s := newThingParserCursor(f)
	count := int32(s.u32())
	if !s.ok {
		return 0
	}
	if count <= 0 {
		return 1
	}
	for i := int32(0); i < count; i++ {
		n := s.u8()
		s.skip(int(n) + 3)
		s.stringSkip()
		for j := 0; j < 2; j++ {
			s.imageRef()
		}
		s.skip(4)
		s.stringSkip()
		next := s.i16()
		s.skip(int(next))
		for j := 0; j < 3; j++ {
			s.stringSkip()
		}
		if !s.ok {
			return 0
		}
	}
	return 1
}
func thingReadImageNative415240(f *binfile.MemFile) int32 {
	s := newThingParserCursor(f)
	count := int32(s.u32())
	if !s.ok {
		return 0
	}
	if count <= 0 {
		return 1
	}
	for i := int32(0); i < count; i++ {
		s.stringSkip()
		kind := s.u8()
		refs := byte(1)
		if kind == 2 {
			refs = s.u8()
			s.skip(1)
			s.stringSkip()
		}
		for j := 0; j < int(refs); j++ {
			s.imageRef()
			if !s.ok {
				return 0
			}
		}
		if !s.ok {
			return 0
		}
	}
	return 1
}
func thingReadAbilityNative415320(f *binfile.MemFile) int32 {
	s := newThingParserCursor(f)
	count := int32(s.u32())
	if !s.ok {
		return 0
	}
	if count <= 0 {
		return 1
	}
	for i := int32(0); i < count; i++ {
		n := s.u8()
		s.skip(int(n) + 1)
		for j := 0; j < 3; j++ {
			s.imageRef()
		}
		s.stringSkip()
		next := s.i16()
		s.skip(int(next))
		for j := 0; j < 3; j++ {
			s.stringSkip()
		}
		if !s.ok {
			return 0
		}
	}
	return 1
}
func thingReadAudioNative415660(f *binfile.MemFile, scratch unsafe.Pointer) int32 {
	s := newThingParserCursor(f)
	count := int32(s.u32())
	if !s.ok {
		return 0
	}
	if count <= 0 {
		return 1
	}
	for i := int32(0); i < count; i++ {
		// The existing external sound helper stays real. Preflight a complete
		// serialized record on a private CURSOR copy, never a copied payload.
		// Move the live cursor to the end if the complete record is missing.
		probeFile := *f
		probe := newThingParserCursor(&probeFile)
		probe.stringSkip()
		probe.skip(9)
		for {
			n := probe.u8()
			if !probe.ok {
				f.Skip(len(f.Data()))
				return 0
			}
			if n == 0 {
				break
			}
			probe.skip(int(n))
		}
		if scratch == nil {
			return 0
		}
		if thingParserAudio415660(f, scratch) == 0 {
			return 0
		}
		s = newThingParserCursor(f)
		if !s.ok {
			return 0
		}
	}
	runtime.KeepAlive(f)
	runtime.KeepAlive(scratch)
	return 1
}
