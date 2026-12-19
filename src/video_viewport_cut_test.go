package opennox

import (
	"image"
	"testing"
)

func TestGameplayViewportCutUsesOriginalSignedValues(t *testing.T) {
	tests := []struct {
		name    string
		step    int32
		percent int32
		screen  image.Rectangle
	}{
		{"shrink", -2, 73, image.Rect(84, 65, 556, 414)},
		{"grow", 2, 77, image.Rect(72, 55, 568, 424)},
		{"signed DWORD overflow", 2147483647, 40, image.Rect(192, 144, 448, 335)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			percent, screen := gameplayViewportCutLayout_476700(image.Pt(640, 480), 80, 481, 0, tt.step)
			if percent != tt.percent || screen != tt.screen {
				t.Errorf("cut=%d screen=%v, want %d %v", percent, screen, tt.percent, tt.screen)
			}
		})
	}
}
