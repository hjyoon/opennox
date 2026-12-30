//go:build cgo

package legacy

import (
	"bytes"
	"encoding/binary"
	"hash/fnv"
	"math"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
)

func TestMapgenTileScratchNativeCEntries(t *testing.T) {
	preserveMapgenWorkspaceSettings(t)
	data := memmap.PtrT[[73]byte](mapgenTileStateBase, mapgenSelectedTileOffset_97CB60)
	old := *data
	t.Cleanup(func() { *data = old })
	data[72] = 0xa9
	var initial [72]byte
	for i := range initial {
		initial[i] = byte(i*19 + 3)
	}
	cfixture.WriteMapgenTileStateC(&initial)
	if got := cfixture.MapgenTileStateC(); &got[0] != &data[0] || *got != initial || data[72] != 0xa9 {
		t.Fatalf("tile scratch address, state, or adjacent byte differs")
	}
	svc := game4TilesDefaultServices(nil)
	restore := svc.saveBrush()
	var later [72]byte
	later[0], later[71] = 0x34, 0x56
	cfixture.WriteMapgenTileStateC(&later)
	restore()
	if *cfixture.MapgenTileStateC() != initial || data[72] != 0xa9 {
		t.Fatal("renderer snapshot or restore changed the tile state contract")
	}
	mapgenTileState_97CB60().EdgeVariation = 7
	if got := binary.LittleEndian.Uint32(cfixture.MapgenTileStateC()[20:]); got != 7 {
		t.Fatalf("C snapshot edge variation = %d, want 7", got)
	}
	live := cfixture.MapgenTileStateC()
	if setMapgenWallMode_526C40(1) != 1 || binary.LittleEndian.Uint32(live[0x18:]) != 1 {
		t.Fatal("wall mode did not change in the tile state already returned to C")
	}
	if setMapgenWallMergeMode_526C80(1, nil) != 1 || binary.LittleEndian.Uint32(live[0x1C:]) != 1 {
		t.Fatal("wall merge mode did not change in the tile state already returned to C")
	}
	priorStaging := mapStaging
	t.Cleanup(func() { mapStaging = priorStaging })
	mapStaging = &mapStagingState{loadedArchiveIndex: 31}
	binary.LittleEndian.PutUint32(live[0x38:], 31)
	if !mapgenStagedArchiveReady() {
		t.Fatal("the selected archive word written through the C entry is stale in Go")
	}
}

func TestMapgenTileRestoreAgainstGameEXENativeC(t *testing.T) {
	// 004D3C50 stores all 18 words in ascending address order.
	fixture := readMapgenTileStateOriginalFixture(t)
	preserveMapgenWorkspaceSettings(t)
	raw := memmap.Slice(mapgenTileStateBase, mapgenSelectedTileOffset_97CB60-4)[:80]
	old := bytes.Clone(raw)
	t.Cleanup(func() { copy(raw, old) })
	for _, sample := range fixture.Direct {
		t.Run(sample.Name, func(t *testing.T) {
			setMapgenTileWordsForTest(sample.Before)
			binary.LittleEndian.PutUint32(raw[:4], sample.LowerGuard)
			binary.LittleEndian.PutUint32(raw[76:], sample.UpperGuard)
			floorEditorState.edgeSelectionActive_8341F0 = 2
			source := (*[72]byte)(raw[4+sample.SourceOffset:])
			if sample.External {
				image := encodeMapgenTileWordsForTest(sample.After)
				source = &image
			}
			cfixture.WriteMapgenTileStateC(source)
			if got := liveMapgenTileWordsForTest(); got != sample.After {
				t.Errorf("live restored words = %x, want %x", got, sample.After)
			}
			packed := cfixture.MapgenTileStateC()
			if want := encodeMapgenTileWordsForTest(sample.After); packed != mapgenTileInitState() || *packed != want {
				t.Errorf("C snapshot address or bytes differ: got %x, want %x", packed, want)
			}
			if lower, upper := binary.LittleEndian.Uint32(raw[:4]), binary.LittleEndian.Uint32(raw[76:]); lower != sample.LowerGuard || upper != sample.UpperGuard {
				t.Errorf("adjacent words = %08x/%08x, want %08x/%08x", lower, upper, sample.LowerGuard, sample.UpperGuard)
			}
			if got := floorEditorState.edgeSelectionActive_8341F0; got != 2 {
				t.Errorf("edge selection active after direct restore = %d, want 2", got)
			}
		})
	}
}

func TestRandomMapNameNativeCEntries(t *testing.T) {
	data := memmap.Slice(0x587000, mapgenAreaNameOffset_5B74E4)[:24]
	old := bytes.Clone(data)
	t.Cleanup(func() { copy(data, old) })
	for i := range data {
		data[i] = 0xcc
	}
	name := []byte{'r', 'a', 'n', 0xfe, 0, 'x', 0}
	if got := cfixture.WriteRandomMapNameC(&name[0]); got != 5 {
		t.Fatalf("C setter returned %d, want 5 bytes including NUL", got)
	}
	ptr := cfixture.RandomMapNameC()
	if ptr != &data[0] || !bytes.Equal(data[:5], name[:5]) || data[5] != 0xcc {
		t.Fatalf("random map name address or copy differs: % x", data[:7])
	}
	SetMapgenAreaName_4D42E0("go\x00later")
	if got := cfixture.RandomMapNameC(); got != ptr || !bytes.Equal(data[:6], []byte{'g', 'o', 0, 0xfe, 0, 0xcc}) {
		t.Fatalf("Go write did not update the same C name slot: % x", data[:7])
	}
}

func TestMapgenCornerOrderNativeCEntry4D3C80(t *testing.T) {
	// Compare the four boundary values on each coordinate to GAME.EXE 004D3C80.
	keys := [...]uint32{0, math.MaxInt32, 1 << 31, math.MaxUint32}
	digest := fnv.New64a()
	corners, free := alloc.NewHigh([8]uint32{})
	t.Cleanup(free)
	var encoded [32]byte
	for bits := 0; bits < 1<<16; bits++ {
		for i := range corners {
			corners[i] = keys[(bits>>(2*i))&3]
		}
		if got := cfixture.OrderMapgenCornersC(corners); got != corners {
			t.Fatalf("case %d returned %p, want %p", bits, got, corners)
		}
		for i, word := range corners {
			binary.LittleEndian.PutUint32(encoded[4*i:], word)
		}
		digest.Write(encoded[:])
	}
	const want uint64 = 0x67888f4858500725
	if got := digest.Sum64(); got != want {
		t.Fatalf("corner order digest = %016x, want %016x", got, want)
	}
}

func TestMapgenOrientationDirectionNativeCEntry4D3FF0(t *testing.T) {
	for direction, want := range []int32{3, 0, 1, 6, -1, 2, 7, 8, 5} {
		if got := cfixture.MapgenOrientationDirectionC(int32(direction)); got != want {
			t.Errorf("direction %d returned %d, want %d", direction, got, want)
		}
	}
	for _, direction := range []int32{math.MinInt32, -1, 9, math.MaxInt32} {
		if got := cfixture.MapgenOrientationDirectionC(direction); got != -1 {
			t.Errorf("direction %d returned %d, want -1", direction, got)
		}
	}
}
