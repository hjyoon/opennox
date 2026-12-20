package legacy

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestMapObjectList5048A0PreservesNativePointersAndBothLinkSets(t *testing.T) {
	oldHead := GetStagedMapObjectHead_75ADC8()
	SetStagedMapObjectHead_75ADC8(nil)
	first, freeFirst := alloc.NewHigh(server.Object{})
	second, freeSecond := alloc.NewHigh(server.Object{})
	t.Cleanup(func() {
		for node := GetStagedMapObjectHead_75ADC8(); node != nil; {
			next := MapObjectListNodeNext5048A0(node)
			FreeMapObjectListNode5048A0(node)
			node = next
		}
		SetStagedMapObjectHead_75ADC8(oldHead)
		freeSecond()
		freeFirst()
	})

	firstNode := unsafe.Pointer(mapObjectListAdd5048A0(first))
	if firstNode == nil || GetStagedMapObjectHead_75ADC8() != firstNode {
		t.Fatalf("first node/head = %p/%p", firstNode, GetStagedMapObjectHead_75ADC8())
	}
	if got := MapObjectListNodeObject5048A0(firstNode); got != first {
		t.Fatalf("first object = %p, want %p", got, first)
	}
	if next := MapObjectListNodeNext5048A0(firstNode); next != nil {
		t.Fatalf("first next node = %p, want nil", next)
	}
	if first.ObjNext != nil || first.ObjPrev != nil {
		t.Fatalf("first object links = %p/%p, want nil/nil", first.ObjNext, first.ObjPrev)
	}

	secondNode := unsafe.Pointer(mapObjectListAdd5048A0(second))
	if secondNode == nil || GetStagedMapObjectHead_75ADC8() != secondNode {
		t.Fatalf("second node/head = %p/%p", secondNode, GetStagedMapObjectHead_75ADC8())
	}
	if got := MapObjectListNodeObject5048A0(secondNode); got != second {
		t.Fatalf("second object = %p, want %p", got, second)
	}
	if next := MapObjectListNodeNext5048A0(secondNode); next != firstNode {
		t.Fatalf("second next node = %p, want %p", next, firstNode)
	}
	if second.ObjNext != first || second.ObjPrev != nil || first.ObjPrev != second {
		t.Fatalf("object links second=%p/%p first.previous=%p", second.ObjNext, second.ObjPrev, first.ObjPrev)
	}

	if unsafe.Sizeof(uintptr(0)) == 8 && uintptr(unsafe.Pointer(first)) <= math.MaxUint32 {
		t.Logf("allocator returned a low pointer %p; native round-trip checks still passed", first)
	}
}
