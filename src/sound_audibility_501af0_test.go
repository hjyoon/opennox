package opennox

import (
	"math"
	"testing"

	"github.com/opennox/libs/types"
)

func TestSoundFadePercentNative501AF0(t *testing.T) {
	tests := []struct {
		name      string
		max, mute int
		from, to  types.Pointf
		want      int
	}{
		{
			name: "sqrt truncates when converted to distance",
			max:  10,
			from: types.Ptf(1.5, 0),
			want: 90,
		},
		{
			name: "negative delta reaches distance gate",
			max:  10,
			from: types.Ptf(-10, 0),
			want: 0,
		},
		{
			name: "positive max delta short circuits",
			max:  10,
			from: types.Ptf(10, 0),
			want: 0,
		},
		{
			name: "mute threshold is inclusive",
			max:  10,
			mute: 90,
			from: types.Ptf(1.5, 0),
			want: 0,
		},
		{
			name: "unordered x87 comparisons",
			max:  10,
			from: types.Ptf(float32(math.NaN()), 0),
			want: 100,
		},
		{
			name: "nonpositive max distance",
			max:  0,
			from: types.Ptf(1, 0),
			want: 0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := soundAudibilityFromDistance_501AF0(tc.max, tc.mute, tc.from, tc.to); got != tc.want {
				t.Fatalf("fade = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestSoundOccludedPercentNative50D000(t *testing.T) {
	tests := []struct {
		value int
		want  int
	}{
		{value: 1, want: 0},
		{value: 3, want: 1},
		{value: 5, want: 2},
		{value: 7, want: 3},
		{value: -3, want: -1},
		{value: 33554431, want: 16777215},
	}
	for _, tc := range tests {
		if got := applySoundOcclusion_50D079(tc.value); got != tc.want {
			t.Fatalf("occluded(%d) = %d, want %d", tc.value, got, tc.want)
		}
	}
}

func TestSoundPassesThresholdNative50D0C0(t *testing.T) {
	tests := []struct {
		flags, score int
		want         bool
	}{
		{flags: 0, score: 49},
		{flags: 0, score: 50, want: true},
		{flags: 0x20, score: 88},
		{flags: 0x20, score: 89, want: true},
		{flags: 0x40, score: 19},
		{flags: 0x40, score: 20, want: true},
		{flags: 0x60, score: 88},
		{flags: 0x60, score: 89, want: true},
	}
	for _, tc := range tests {
		if got := meetsSoundHearingThreshold_50D0C0(tc.flags, tc.score); got != tc.want {
			t.Fatalf("threshold(%#x, %d) = %t, want %t", tc.flags, tc.score, got, tc.want)
		}
	}
}
