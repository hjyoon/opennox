package legacy

import "testing"

func TestSpriteFadeAlpha4C4AE8Original(t *testing.T) {
	// Samples from the original fade branch, using the x87 control word
	// installed by GAME.EXE startup at 0043E2C1.
	for _, tc := range []struct {
		elapsed uint32
		fps     int32
		want    byte
	}{
		{0, 30, 255},
		{1, 30, 246},
		{2, 30, 237},
		{6, 30, 203},
		{14, 30, 135},
		{24, 30, 51},
		{28, 30, 17},
		{31, 30, 0},
		{^uint32(0), 30, 0},
		{0, 0, 0},
		{7, 0, 0},
		{7, -30, 58},
		{5, -2147483648, 255},
	} {
		if got := spriteFadeAlpha_4C4AE8(tc.elapsed, tc.fps); got != tc.want {
			t.Errorf("alpha after %d frames at %d Hz = %d, want %d", tc.elapsed, tc.fps, got, tc.want)
		}
	}
}
