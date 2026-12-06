package opennox

import "testing"

func TestRankViewCycleMatchesOriginal(t *testing.T) {
	for _, tc := range []struct {
		name     string
		quest    bool
		westwood bool
		views    []int
	}{
		{"Network", false, false, []int{2, 3, 4, 0, 2}},
		{"Westwood", false, true, []int{2, 3, 4, 5, 0, 2}},
		{"Network Quest", true, false, []int{1, 2, 3, 4, 0, 1}},
		{"Westwood Quest", true, true, []int{1, 2, 3, 4, 5, 0, 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view := 0
			for i, want := range tc.views {
				view = nextRankView(view, tc.quest, tc.westwood)
				if view != want {
					t.Fatalf("press %d selected view %d, want %d", i+1, view, want)
				}
			}
		})
	}
}

func TestRankViewAdvanceUsesSignedDWORD(t *testing.T) {
	for _, tc := range []struct {
		current, next uint32
	}{
		{0x7fffffff, 0xfffffffe},
		{0xffffffff, 0},
	} {
		if got := uint32(nextRankView(int(tc.current), false, false)); got != tc.next {
			t.Errorf("view after %#x = %#x, want %#x", tc.current, got, tc.next)
		}
	}
}
