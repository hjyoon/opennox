//go:build !server

package ail

import (
	"slices"
	"testing"
)

func TestMilesWaveOutSampleRateConversion(t *testing.T) {
	// PCM captured from the stereo WaveOut mixer in the original mss32.dll.
	cases := []struct {
		name       string
		rate       uint32
		channels   int
		stereoPCM8 bool
		in, want   []int16
		consumed   int
	}{
		{
			name: "interpolated mono", rate: 11025, channels: 1,
			in:       []int16{-32768, -13521, 32767, -12345},
			want:     []int16{0, -32768, -32768, -13522, -13521, 32766, 32766, -12346},
			consumed: 4,
		},
		{
			name: "same rate", rate: 22050, channels: 1,
			in:       []int16{-32768, -13521, 32767, -12345},
			want:     []int16{-32768, -13521, 32767, -12345},
			consumed: 4,
		},
		{
			name: "downsampled 8-bit stereo", rate: 24000, channels: 2, stereoPCM8: true,
			in:       []int16{-32768, 19968, -13568, 0, 32512, -256, -12544, -1280},
			want:     []int16{-32768, 19968, -13568, -13568, 32512, 32512, -12544, -12544},
			consumed: 8,
		},
		{
			name: "downsampled 16-bit stereo", rate: 44100, channels: 2,
			in:       []int16{-32768, 20000, -13521, 123, 32767, -1, -12345, -1200, 16666, -21684},
			want:     []int16{-32768, 20000, 9623, 61, 2160, -11442},
			consumed: 10,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var state milesSampleRateState
			out := make([]int16, len(tc.want))
			written, consumed := state.renderPCM_2101D651(out, tc.in, tc.channels, tc.rate, tc.stereoPCM8)
			if !slices.Equal(out[:written], tc.want) || consumed != tc.consumed {
				t.Fatalf("rendered %v from %d values, want %v from %d", out[:written], consumed, tc.want, tc.consumed)
			}
		})
	}
}
