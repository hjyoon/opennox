package client

import (
	"encoding/binary"
	"errors"
	"io"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func newAnimationMemFile(t *testing.T, data []byte) *binfile.MemFile {
	t.Helper()
	buf, _ := alloc.CloneSliceHigh(data)
	f := binfile.NewMemFile(unsafe.Pointer(&buf[0]), len(buf))
	t.Cleanup(f.Free)
	return f
}

func appendAnimationU32(dst []byte, v uint32) []byte {
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], v)
	return append(dst, buf[:]...)
}

func appendZeroFrameState(dst []byte, params uint32, delay byte, kind string) []byte {
	dst = appendAnimationU32(dst, 0x53544154) // "STAT"
	dst = appendAnimationU32(dst, params)
	dst = append(dst, 4, 'N', 'U', 'L', 'L', 0)
	dst = append(dst, 0, delay, byte(len(kind)))
	return append(dst, kind...)
}

func TestParseAnimStateDrawDataUsesNativeLayout(t *testing.T) {
	var data []byte
	data = appendZeroFrameState(data, 2, 7, "Loop\x00note")
	data = appendZeroFrameState(data, 4, 8, "OneShot")
	data = appendZeroFrameState(data, 8, 9, "Slave")
	data = appendAnimationU32(data, 0x454E4420) // "END "

	f := newAnimationMemFile(t, data)
	dd, free := alloc.NewHigh(AnimationStateDrawData{})
	t.Cleanup(free)
	if err := ParseAnimStateDrawData(dd, f, nil); err != nil {
		t.Fatalf("parse animate-state draw: %v", err)
	}
	if got, want := dd.Size, uint32(unsafe.Sizeof(*dd)); got != want {
		t.Fatalf("draw-data size = %d, want native size %d", got, want)
	}
	want := [...]struct {
		delay uint16
		kind  AnimKind
	}{{7, AnimLoop}, {8, AnimOneShot}, {9, AnimSlave}}
	for i, v := range want {
		if dd.Anim[i].FrameCount != 0 || dd.Anim[i].FrameDelay != v.delay || dd.Anim[i].Kind != v.kind {
			t.Errorf("animation %d = %+v", i, dd.Anim[i])
		}
	}
	if len(f.Data()) != 0 {
		t.Fatalf("parser left %d unread bytes", len(f.Data()))
	}
}

func TestParseAnimStateDrawDataRejectsMissingState(t *testing.T) {
	var data []byte
	data = appendAnimationU32(data, 0x53544154)
	data = appendAnimationU32(data, 0)

	f := newAnimationMemFile(t, data)
	dd, free := alloc.NewHigh(AnimationStateDrawData{})
	t.Cleanup(free)
	if err := ParseAnimStateDrawData(dd, f, nil); err == nil {
		t.Fatal("parse animate-state draw succeeded without a state bit")
	}
}

func TestParseAnimStateDrawDataReplacesFrameOwner(t *testing.T) {
	var program []byte
	for _, delay := range []byte{3, 7} {
		program = appendAnimationU32(program, 0x53544154)
		program = appendAnimationU32(program, 2)
		program = append(program, 0, 0, 1, delay, 4, 'L', 'o', 'o', 'p')
		program = appendAnimationU32(program, 42)
	}

	for _, tc := range []struct {
		name     string
		complete bool
	}{
		{"keep replacement", true},
		{"release replacement on error", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := program
			if tc.complete {
				input = appendAnimationU32(input, 0x454E4420)
			}
			var freed [2]int
			allocated := 0
			allocate := func(count int) ([]noxrender.ImageHandle, func()) {
				owner := allocated
				allocated++
				return make([]noxrender.ImageHandle, count), func() { freed[owner]++ }
			}
			var data AnimationStateDrawData
			err := ParseAnimStateDrawDataWithAllocator(&data, newAnimationMemFile(t, input),
				func(int, byte, string) noxrender.ImageHandle { return nil }, allocate)
			if allocated != 2 || freed[0] != 1 {
				t.Fatalf("allocations = %d, releases = %v", allocated, freed)
			}
			replacement := data.Anim[0]
			if tc.complete {
				if err != nil || freed[1] != 0 || replacement.FrameDelay != 7 || replacement.Frames[0] == nil {
					t.Fatalf("replacement = %+v, releases = %v, error = %v", replacement, freed, err)
				}
			} else if err == nil || freed[1] != 1 || replacement.Frames[0] != nil {
				t.Fatalf("failed replacement = %+v, releases = %v, error = %v", replacement, freed, err)
			}
		})
	}
}

func TestParseAnimStateDrawDataLoadsSingleFrameSequence(t *testing.T) {
	var data []byte
	data = appendAnimationU32(data, 0x53544154)
	data = appendAnimationU32(data, 0xE) // bit 2 wins over bits 4 and 8
	data = append(data, 4, 'N', 'U', 'L', 'L', 0)
	data = append(data, 2, 3, 4, 'L', 'o', 'o', 'p')
	data = appendAnimationU32(data, 42)
	data = appendAnimationU32(data, ^uint32(0))
	data = append(data, 7, 8, 'f', 'o', 'o', '\x00', 'n', 'o', 't', 'e')
	data = appendAnimationU32(data, 0x454E4420)

	f := newAnimationMemFile(t, data)
	dd, free := alloc.NewHigh(AnimationStateDrawData{})
	t.Cleanup(free)
	type imageRequest struct {
		id   int
		typ  byte
		name string
	}
	var requests []imageRequest
	err := ParseAnimStateDrawData(dd, f, func(id int, typ byte, name string) noxrender.ImageHandle {
		requests = append(requests, imageRequest{id: id, typ: typ, name: name})
		return nil
	})
	if err != nil {
		t.Fatalf("parse animate-state frames: %v", err)
	}
	frames := dd.Anim[0].FramesSlice(0)
	t.Cleanup(func() { alloc.FreeSlice(frames) })
	if len(frames) != 2 {
		t.Fatalf("frame count = %d, want 2", len(frames))
	}
	if dd.Anim[1].FrameCount != 0 || dd.Anim[2].FrameCount != 0 {
		t.Fatal("state-bit priority did not select animation zero")
	}
	if dd.Anim[0].Frames[1] != nil || dd.Anim[0].Frames[2] != nil {
		t.Fatal("single-sequence loader populated a directional frame slot")
	}
	want := []imageRequest{{id: 42}, {id: -1, typ: 7, name: "foo"}}
	if len(requests) != len(want) {
		t.Fatalf("image requests = %+v, want %+v", requests, want)
	}
	for i := range want {
		if requests[i] != want[i] {
			t.Errorf("image request %d = %+v, want %+v", i, requests[i], want[i])
		}
	}
}

func TestReadFacingFrames_44BC50UsesEightDirectionSlots(t *testing.T) {
	var wire []byte
	for i := range 8 {
		wire = appendAnimationU32(wire, uint32(100+i))
	}
	file := newAnimationMemFile(t, append(wire, 0x56))
	var images [9]noxrender.ImageHandle
	var ids []int
	vector := AnimationVector{FrameCount: 1}
	vector.Frames[4] = &images[8]
	err := ReadFacingFrames_44BC50(file, &vector.Frames, int(vector.FrameCount), func(id int, kind byte, name string) noxrender.ImageHandle {
		ids = append(ids, id)
		if kind != 0 || name != "" {
			t.Errorf("indexed frame %d got type %d and name %q", id, kind, name)
		}
		return nil
	}, func(count int) ([]noxrender.ImageHandle, func()) {
		return images[len(ids) : len(ids)+count], func() {}
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 8 || len(file.Data()) != 1 || file.Data()[0] != 0x56 {
		t.Fatalf("got %v and unread bytes %x", ids, file.Data())
	}
	for i, id := range ids {
		facing := i
		if facing >= 4 {
			facing++
		}
		if id != 100+i || vector.Frames[facing] != &images[i] {
			t.Errorf("frame %d was not loaded into slot %d", id, facing)
		}
	}
	if vector.Frames[4] != &images[8] {
		t.Fatal("center slot changed")
	}
}

func TestReadFacingFrames_44BC50ReleasesPartialInput(t *testing.T) {
	file := newAnimationMemFile(t, append(appendAnimationU32(nil, 42), 0x17))
	vector := AnimationVector{FrameCount: 1}
	var previous noxrender.ImageHandle
	vector.Frames[0] = &previous
	before := vector.Frames
	allocated, released, resolved := 0, 0, 0
	err := ReadFacingFrames_44BC50(file, &vector.Frames, int(vector.FrameCount), func(int, byte, string) noxrender.ImageHandle {
		resolved++
		return nil
	}, func(count int) ([]noxrender.ImageHandle, func()) {
		allocated++
		return make([]noxrender.ImageHandle, count), func() { released++ }
	})
	if !errors.Is(err, io.ErrUnexpectedEOF) || allocated != 2 || released != 2 || resolved != 1 || vector.Frames != before {
		t.Fatalf("err=%v allocations=%d releases=%d resolved=%d slots restored=%t", err, allocated, released, resolved, vector.Frames == before)
	}
}
