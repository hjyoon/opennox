package legacy

import (
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/common/ntype"
)

func TestInventoryPointerCoordinates463370PreserveOutputOrder(t *testing.T) {
	origin := ntype.Point32{X: -79, Y: -13}
	point := ntype.Point32{X: 55, Y: 82}
	var separate ntype.Point32
	if got := inventoryPointerWindowCoordinates_463370(origin, &point, &separate); got != 95 || separate != (ntype.Point32{X: 134, Y: 95}) {
		t.Fatalf("separate result = %v, returned %d", separate, got)
	}
	if got := inventoryPointerWindowCoordinates_463370(origin, &point, &point); got != 95 || point != separate {
		t.Fatalf("in-place result = %v, returned %d", point, got)
	}

	// GAME.EXE writes output X before loading input Y.
	words := [3]int32{55, 82, 0}
	input := (*ntype.Point32)(unsafe.Pointer(&words[0]))
	output := (*ntype.Point32)(unsafe.Pointer(&words[1]))
	if got := inventoryPointerWindowCoordinates_463370(origin, input, output); got != 147 || words != ([3]int32{55, 134, 147}) {
		t.Fatalf("overlapping result = %v, returned %d", words, got)
	}
}
