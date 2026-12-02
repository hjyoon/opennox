package bag

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

func TestImageRawSegmentBounds(t *testing.T) {
	seg := &Segment{
		f:         &File{bag: bytes.NewReader([]byte("xabcdey"))},
		BagOffset: 1,
		Size:      5,
		SizeComp:  5,
	}
	for _, tc := range []struct {
		name         string
		offset, size uint32
		want         string
		err          error
	}{
		{"middle", 1, 2, "bc", nil},
		{"empty at end", 5, 0, "", nil},
		{"read at end", 5, 1, "\x00", io.EOF},
		{"truncated image", 4, 2, "e\x00", io.ErrUnexpectedEOF},
		{"offset beyond segment", 6, 0, "", io.EOF},
		{"offset beyond signed range", 0xffffffff, 1, "", io.EOF},
	} {
		t.Run(tc.name, func(t *testing.T) {
			img := &ImageRec{s: seg, Offset: tc.offset, Size: tc.size}
			got, err := img.Raw()
			if string(got) != tc.want || !errors.Is(err, tc.err) {
				t.Fatalf("Raw() = %q, %v, want %q, %v", got, err, tc.want, tc.err)
			}
		})
	}
	img := &ImageRec{s: seg, Offset: 1, Size: 2}
	got, err := img.Raw()
	if err != nil {
		t.Fatal(err)
	}
	got[0] = 'z'
	got, err = img.Raw()
	if err != nil || string(got) != "bc" {
		t.Fatalf("modified prior image data, new Raw() = %q, %v", got, err)
	}
}

type segmentReadAt struct {
	file   *bytes.Reader
	offset int64
	length int
	calls  int
}

func (r *segmentReadAt) ReadAt(p []byte, offset int64) (int, error) {
	r.offset, r.length = offset, len(p)
	r.calls++
	return r.file.ReadAt(p, offset)
}

func TestCompressedSpriteSegmentUsesOneBoundedRead(t *testing.T) {
	const offset, size = 3, 5000
	// Each 0x6e encodes one literal 'A'. Include a trailing byte so the
	// segment's packed size differs from its decoded size.
	packed := bytes.Repeat([]byte{0x6e}, size+1)
	archive := append([]byte("pre"), packed...)
	archive = append(archive, "next segment"...)
	source := &segmentReadAt{file: bytes.NewReader(archive)}
	seg := &Segment{f: &File{bag: source}, BagOffset: offset, Size: size, SizeComp: len(packed)}
	got, err := seg.load()
	if err != nil || !bytes.Equal(got, bytes.Repeat([]byte{'A'}, size)) {
		t.Fatalf("load returned %d bytes with error %v", len(got), err)
	}
	if source.calls != 1 || source.offset != offset || source.length != len(packed) {
		t.Fatalf("read %d times, last read at %d for %d bytes", source.calls, source.offset, source.length)
	}
}

func TestPreloadSegmentChargesOnlyNewlyCachedBytes(t *testing.T) {
	source := &segmentReadAt{file: bytes.NewReader([]byte("xabcdey"))}
	seg := &Segment{f: &File{bag: source}, BagOffset: 1, Size: 5, SizeComp: 5}
	first := &ImageRec{s: seg, Offset: 1, Size: 2}
	second := &ImageRec{s: seg, Offset: 3, Size: 1}
	if size, err := first.PreloadSegment(4); size != 0 || err != nil || source.calls != 0 {
		t.Fatalf("preload with insufficient budget = %d, %v, file reads = %d", size, err, source.calls)
	}
	if size, err := first.PreloadSegment(5); size != 5 || err != nil || source.calls != 1 {
		t.Fatalf("first preload = %d, %v, file reads = %d", size, err, source.calls)
	}
	if size, err := second.PreloadSegment(0); size != 0 || err != nil {
		t.Fatalf("preload of sibling image = %d, %v", size, err)
	}
	if got, err := second.Raw(); string(got) != "d" || err != nil || source.calls != 1 {
		t.Fatalf("Raw() = %q, %v, file reads = %d", got, err, source.calls)
	}
}
