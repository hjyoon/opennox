package legacy

import "testing"

func TestSelectAudioVoice_487810(t *testing.T) {
	playing := func(priority int32, gain uint32) AudioVoiceCandidate {
		return audioVoiceCandidate487810(audioVoicePlaying, priority, gain)
	}
	for _, tc := range []struct {
		name     string
		voices   []AudioVoiceCandidate
		priority int32
		want     int
	}{
		{"empty", nil, 9, 0},
		{"free after reservation", []AudioVoiceCandidate{audioVoiceCandidate487810(audioVoiceReserved, 1, 0), {}}, 0, 2},
		{"pause wins equal priority", []AudioVoiceCandidate{playing(4, 0), audioVoiceCandidate487810(audioVoicePaused, 4, 0)}, 4, 2},
		{"playing wins lower priority", []AudioVoiceCandidate{audioVoiceCandidate487810(audioVoiceReserved, 4, 0), playing(3, 0xffff)}, 4, 2},
		{"gain below threshold", []AudioVoiceCandidate{playing(4, 0x1665), playing(4, 0x1000)}, 4, 1},
		{"gain exactly at threshold", []AudioVoiceCandidate{playing(4, 0x1666), playing(4, 0x1000)}, 4, 2},
		{"priority before gain", []AudioVoiceCandidate{playing(4, 0), playing(-1, 0xffff)}, 4, 2},
		{"occupied higher priority", []AudioVoiceCandidate{playing(4, 0)}, 3, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := AcquireAudioVoice_452810(func(visit func(int, AudioVoiceCandidate) bool) {
				for i, voice := range tc.voices {
					if !visit(i+1, voice) {
						return
					}
				}
			}, tc.priority)
			if got != tc.want {
				t.Fatalf("selected voice %d, want %d", got, tc.want)
			}
		})
	}
}
