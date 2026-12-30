package legacy

import (
	"math"
	"testing"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestPolygonEditorNearestAngleUsesNativePointer420E80(t *testing.T) {
	ResetMapPolygons_421B10()
	t.Cleanup(ResetMapPolygons_421B10)

	want := SetMapPolygonVertex_420D40(123.5, -47.25, 1, 0)
	if want == nil {
		t.Fatal("could not allocate polygon angle")
	}
	got := NearestMapPolygonVertex_420E80(123.5, -47.25, 900)
	if got != want {
		t.Fatalf("nearest polygon angle = %p, want %p", got, want)
	}
	if got.Index != 1 || got.X != 123.5 || got.Y != -47.25 || got.Active == 0 {
		t.Fatalf("polygon angle = %+v, want index=1 position=(123.5,-47.25) active", *got)
	}
	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(got)) <= math.MaxUint32 {
		t.Fatalf("polygon angle address = %p, want a native address above 4 GiB", got)
	}
}

func TestMapPolygonDraftCommitUsesNativeVertexSlots(t *testing.T) {
	const base = 0x5D4594
	const name = "test region"
	oldFlags := noxflags.GetGame()
	nameSlot := memmap.PtrT[[100]byte](0x587000, polygonEditorNameOffset_595BCC)
	colorSlot := memmap.PtrT[[3]byte](0x587000, polygonEditorColorOffset_595C30)
	zoneSlot := memmap.PtrUint8(0x587000, polygonEditorZoneOffset_595C4A)
	oldName, oldColor, oldZone := *nameSlot, *colorSlot, *zoneSlot
	ResetMapPolygons_421B10()
	noxflags.UnsetGame(noxflags.GameMapEditor)
	t.Cleanup(func() {
		ResetMapPolygons_421B10()
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		*nameSlot, *colorSlot, *zoneSlot = oldName, oldColor, oldZone
	})

	for i, point := range [3][2]float32{{1.5, 2}, {12, 2}, {1.5, 13}} {
		index := uint32(i + 1)
		if vertex := appendMapPolygonDraftVertex_420DA0(point[0], point[1]); vertex != &mapPolygonVertexByIndex(index).Index || *vertex != index {
			t.Fatalf("vertex %d was not stored in its original slot", index)
		} else if !mapPolygonDraftContainsVertex_421B40(vertex) {
			t.Fatalf("vertex %d was not appended to the draft", index)
		}
	}
	fields := mapPolygonRecord{Color: [3]byte{3, 5, 7}, AudioZone: 11}
	alloc.StrCopyZero(fields.Name[:], name)
	loadMapPolygonEditorFields_4211D0(&fields)
	commitMapPolygonDraft_4214D0()

	first := mapPolygonByIndex(1)
	if count := memmap.Uint16(base, polygonDraftVertexCountOffset_663EBC); count != 0 || first.VertexCount != 3 ||
		alloc.GoStringS(first.Name[:]) != name || first.Color != fields.Color || first.AudioZone != fields.AudioZone {
		t.Fatalf("draft count=%d, committed region=%+v", count, *first)
	}
	vertices := (*[3]uint32)(unsafe.Pointer(mapPolygonVertices(unsafe.Pointer(first))))
	if vertices == nil || *vertices != [3]uint32{1, 2, 3} {
		t.Fatalf("committed vertices = %v", vertices)
	}
}
