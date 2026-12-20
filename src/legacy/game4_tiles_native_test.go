//go:build cgo

package legacy

import (
	"bytes"
	"encoding/binary"
	"math"
	"runtime"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/internal/cfixture"
)

func TestMapgenFloorFillNativeCABI(t *testing.T) {
	selected := memmap.PtrUint32(mapgenTileStateBase, mapgenSelectedTileOffset_97CB60)
	previous := *selected
	t.Cleanup(func() { *selected = previous })
	*selected = emptyFloorPaintIndex
	origin := [2]float32{12, 95}
	wantOrigin := uintptr(unsafe.Pointer(&origin))
	for _, rows := range []int32{0, -3} {
		if got := cfixture.Game4TilesFillColumn(&origin, rows); got != wantOrigin {
			t.Errorf("column height %d returned %#x, want the full input pointer %#x", rows, got, wantOrigin)
		}
	}
	rows := int32(-2)
	if got := cfixture.Game4TilesFillRectangle(&origin, 3, rows); got != uintptr(int64(rows)) {
		t.Errorf("rectangle height %d returned %#x, want %#x", rows, got, uintptr(int64(rows)))
	}
	if got := cfixture.Game4TilesFillRectangle(&origin, 0, 3); got != 3 {
		t.Errorf("zero-width rectangle returned %d, want its height", got)
	}
	if got := cfixture.Game4TilesFillRectangle(&origin, 2, 3); got != 1 {
		t.Errorf("rectangle with NONE selected returned %d, want 1", got)
	}
	if got := cfixture.Game4TilesFillColumn(&origin, 3); got != 1 {
		t.Errorf("column with NONE selected returned %d, want 1", got)
	}
}

func TestGame4TilesNativeAllocation5040A0(t *testing.T) {
	b := game4TilesTestBegin()
	if b == nil {
		t.Fatal("C fixture allocation failed")
	}
	defer b.close()
	// GAME.EXE 005040A0 coordinate words with the game's x87 control word
	// 0x0E3F. The C fixture also checks the native allocation and links.
	cases := []struct {
		x, y         int32
		bits         uint32
		wantX, wantY uint32
	}{
		{3, 4, 1, 0x43210000, 0x43380000},
		{-7, 9, 0x3f800000, 0xc3a10000, 0x43da8000},
		{math.MaxInt32, math.MinInt32, 0x7fc00001, 0x51b7ffff, 0xd1b80000},
		{16777217, -16777217, 0x800000ff, 0x4e380000, 0xce37ffff},
		{16777215, 16777215, 1, 0x4e37ffff, 0x4e37ffff},
		{16777215, 16777215, 0, 0x4e37ffff, 0x4e37ffff},
	}
	var want []cfixture.Game4TilesAllocation
	for _, reference := range []bool{true, false} {
		cfixture.Game4TilesAllocReset()
		var live []cfixture.Game4TilesAllocation
		for i, tc := range cases {
			got := b.Alloc(tc.x, tc.y, tc.bits, reference)
			live = append(live, got)
			if got.Entry == 0 || got.Layer == 0 || got.Entry == got.Layer || !got.Links || !got.ZeroLayer {
				t.Fatalf("allocation ownership/link/zero state: %+v", got)
			}
			if unsafe.Sizeof(uintptr(0)) == 8 && (got.Entry <= math.MaxUint32 || got.Layer <= math.MaxUint32) {
				t.Fatalf("native owners not high-address: %+v", got)
			}
			if got.Kind != tc.bits&255 || got.Count != uint32(i) {
				t.Fatalf("raw kind/count wrap lost: %+v", got)
			}
			if reference {
				want = append(want, got)
				continue
			}
			expected := want[i]
			expected.Entry = got.Entry
			expected.Layer = got.Layer
			expected.XBits = tc.wantX
			expected.YBits = tc.wantY
			if got != expected {
				t.Fatalf("public C entry (%d, %d, %#x): %+v, want %+v", tc.x, tc.y, tc.bits, got, expected)
			}
		}
		runtime.GC()
		for i, expected := range live {
			expected.Count = uint32(len(cases) - 1)
			if got := b.Existing(uint32(i)); got != expected {
				t.Fatalf("native C-owned list changed across GC: %+v / %+v", got, expected)
			}
		}
	}
}

func TestGame4TilesNativeInit504150ReferenceOrder(t *testing.T) {
	b := game4TilesTestBegin()
	if b == nil {
		t.Fatal("C fixture allocation failed")
	}
	defer b.close()
	old := game4TilesServiceFactory
	defer func() { game4TilesServiceFactory = old }()
	game4TilesServiceFactory = game4TilesTestServices
	for _, tc := range []struct {
		name               string
		shape, definitions int
		cached             int32
	}{
		{"find exact transparent", 0, 0, -1},
		{"missing case-sensitive transparent continues", 0, 1, -1},
		{"empty definition table continues", 0, 2, -1},
		{"preloaded cache is not rescanned", 0, 0, 7},
		{"live layer links and cache, cached coordinates", 1, 0, -1},
		{"empty list still restores snapshot", 2, 0, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b.Seed(tc.shape, tc.definitions, tc.cached)
			// Compare the C ABI and callback order at exact coordinates.
			// TestMapgenStagedTilePaintAgainstGameEXE covers x87 rounding.
			wantResult, wantCached := cfixture.Game4TilesInit(367, -1024, true)
			want := b.Data()
			b.Seed(tc.shape, tc.definitions, tc.cached)
			runtime.GC()
			gotResult, gotCached := cfixture.Game4TilesInit(367, -1024, false)
			if gotResult != wantResult || gotResult != 1 || gotCached != wantCached || !bytes.Equal(b.Data(), want) || !b.Canaries() {
				t.Fatalf("ordered C callback/state comparison failed: return %d/%d cache %d/%d", gotResult, wantResult, gotCached, wantCached)
			}
			if tc.definitions == 1 && gotCached != -1 {
				t.Fatal("missing TransparentFloor policy was silently changed")
			}
		})
	}
}

func TestFloorEdgeSelectionNativeCEntry(t *testing.T) {
	selected, edge, variation := cfixture.Game4TilesEdgeWords()
	count := thingEdgeCountCell411850()
	oldSelected, oldEdge, oldVariation, oldCount := *selected, *edge, *variation, *count
	var saved [3][60]byte
	for i, name := range []string{"First", "Bend", "Bend"} {
		record := thingEdgeBytes411850(uint32(i), 28644, 60)
		copy(saved[i][:], record)
		clear(record)
		copy(record, name)
	}
	t.Cleanup(func() {
		*selected, *edge, *variation, *count = oldSelected, oldEdge, oldVariation, oldCount
		for i := range saved {
			copy(thingEdgeBytes411850(uint32(i), 28644, 60), saved[i][:])
		}
	})
	*selected, *edge, *variation, *count = 1, 0, 42, 3
	binary.LittleEndian.PutUint16(floorEdgeDefinitionAt_8623E0(1).VariantCount[:], 1)
	binary.LittleEndian.PutUint16(floorEdgeDefinitionAt_8623E0(2).VariantCount[:], 3)

	if cfixture.Game4TilesSelectEdge("Bend") != 1 || *selected != 1 || *edge != 1 {
		t.Fatalf("first exact match selected = %d, edge = %d", *selected, *edge)
	}
	if nox_xxx_tileCheckByte3_544070(3) != 0 || *selected != 1 || *edge != 1 {
		t.Fatalf("out-of-range edge changed selection to %d, edge = %d", *selected, *edge)
	}
	if nox_xxx_tileCheckByte4_5440A0(1) != 0 || *variation != 42 {
		t.Fatalf("variation equal to its limit changed the state to %d", *variation)
	}
	if nox_xxx_tileCheckByte4_5440A0(2) != 1 || *variation != 2 {
		t.Fatalf("variation using its own record was rejected, state = %d", *variation)
	}
	if cfixture.Game4TilesSelectEdge("bend") != 0 || *selected != 0 || *edge != 1 {
		t.Fatalf("case-sensitive rejection selected = %d, edge = %d", *selected, *edge)
	}
	if cfixture.Game4TilesSelectEdge("nOnE") != 1 || *selected != 0 || *edge != 255 ||
		nox_xxx_tileCheckByte4_5440A0(-1) != 1 || *variation != 2 {
		t.Fatalf("NONE selected = %d, edge = %d, variation = %d", *selected, *edge, *variation)
	}
	*selected, *edge, *count = 1, math.MaxUint32, math.MaxUint32
	if sub_543FB0(nil) != -1 || nox_xxx_tileCheckByte3_544070(0) != 0 ||
		nox_xxx_tileCheckByte4_5440A0(2) != 0 || *variation != 2 {
		t.Fatal("null name or signed edge sentinel was accepted")
	}
}
