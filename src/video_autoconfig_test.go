package opennox

import "testing"

func TestVideoAutoConfigOriginalProcessorPresets(t *testing.T) {
	const (
		intel = "GenuineIntel"
		amd   = "AuthenticAMD"
	)
	tests := []struct {
		name string
		cpu  videoProcessorInfo
		want int32
	}{
		{"no MMX", videoProcessorInfo{false, intel, 2700}, 0},
		{"Intel unavailable clock", videoProcessorInfo{true, intel, 0}, 0},
		{"Intel 195", videoProcessorInfo{true, intel, 195}, 0},
		{"Intel 196", videoProcessorInfo{true, intel, 196}, 200},
		{"Intel 261", videoProcessorInfo{true, intel, 261}, 200},
		{"Intel 262", videoProcessorInfo{true, intel, 262}, 266},
		{"Intel 295", videoProcessorInfo{true, intel, 295}, 266},
		{"Intel 296", videoProcessorInfo{true, intel, 296}, 300},
		{"Intel 445", videoProcessorInfo{true, intel, 445}, 300},
		{"Intel 446", videoProcessorInfo{true, intel, 446}, 450},
		{"AMD unavailable clock", videoProcessorInfo{true, amd, 0}, 200},
		{"AMD 549", videoProcessorInfo{true, amd, 549}, 200},
		{"AMD 550", videoProcessorInfo{true, amd, 550}, 450},
		{"signed DWORD before overflow", videoProcessorInfo{true, intel, (1 << 31) - 6}, 450},
		{"signed DWORD overflow", videoProcessorInfo{true, intel, (1 << 31) - 5}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := selectVideoProcessorPreset_4445C7(tt.cpu); got != tt.want {
				t.Errorf("preset = %d, want %d", got, tt.want)
			}
		})
	}
}
