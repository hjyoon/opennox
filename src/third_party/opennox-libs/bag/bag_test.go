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
