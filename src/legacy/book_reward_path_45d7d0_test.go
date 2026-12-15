package legacy

import (
	"math"
	"testing"

	"github.com/opennox/opennox/v1/common/memmap"
)

func TestBookRewardPath45D7D0OverlappingEndpoints(t *testing.T) {
	// Four header words, 20 points, then the origin that overlaps point 20.
	words := memmap.PtrT[[46]uint32](0x5D4594, 0x6D3E20-0x5D4594)
	old := *words
	t.Cleanup(func() { *words = old })

	*words = [46]uint32{512, 650, 3, 0}
	want := *words
	store := func(start, end rayPoint, count int32, firstWord int) {
		t.Helper()
		if got := storeBookRewardPathSegment_45D7D0(&start, &end); got != count {
			t.Fatalf("path length %d, want %d", got, count)
		}
		want[3] = uint32(count)
		for i, coordinate := range [...]int32{start.x, start.y, end.x, end.y} {
			want[firstWord+i] = math.Float32bits(float32(coordinate))
		}
		if *words != want {
			t.Fatalf("PE32 path and header words differ after segment %d", count)
		}
	}
	store(rayPoint{x: 16, y: -30}, rayPoint{x: 24, y: 60}, 1, 4)
	store(rayPoint{x: 25, y: 61}, rayPoint{x: 40, y: 80}, 2, 6)
	words[3], want[3] = 19, 19
	store(rayPoint{x: 512, y: 640}, rayPoint{x: 512, y: 650}, 20, 42)
	if got := storeBookRewardPathSegment_45D7D0(nil, nil); got != 20 || *words != want {
		t.Fatalf("capped path changed or returned %d, want 20", got)
	}
}
