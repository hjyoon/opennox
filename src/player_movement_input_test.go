package opennox

import (
	"image"
	"math"
	"testing"

	"github.com/opennox/libs/types"
)

func TestPlayerCursorDirection42DC88(t *testing.T) {
	// Directions from GAME.EXE with the gameplay x87 control word 0x0E7F.
	cases := []struct {
		offset image.Point
		want   uint8
	}{
		{image.Pt(0, 0), 0},
		{image.Pt(200, 0), 0},
		{image.Pt(0, 55), 64},
		{image.Pt(-200, 0), 128},
		{image.Pt(0, -55), 192},
		{image.Pt(304, 113), 14},
		{image.Pt(-417, 191), 110},
		{image.Pt(-113, 304), 78},
	}
	for _, tc := range cases {
		if got := playerCursorDirection_42DC88(tc.offset.X, tc.offset.Y); got != tc.want {
			t.Errorf("direction at cursor offset %v = %d, want %d", tc.offset, got, tc.want)
		}
	}
}

func TestCursorBeyondRunDistance4F8C4B(t *testing.T) {
	cases := []struct {
		name     string
		cursor   image.Point
		position types.Pointf
		want     bool
	}{
		{"below threshold", image.Pt(163, 1024), types.Ptf(64, 1024), false},
		{"exactly at threshold", image.Pt(164, 1024), types.Ptf(64, 1024), false},
		{"just beyond threshold", image.Pt(164, 1024), types.Ptf(math.Nextafter32(64, 0), 1024), true},
		{"just inside threshold", image.Pt(164, 1024), types.Ptf(math.Nextafter32(64, 128), 1024), false},
		{"diagonal at threshold", image.Pt(124, 1104), types.Ptf(64, 1024), false},
		{"diagonal just beyond threshold", image.Pt(124, 1104), types.Ptf(math.Nextafter32(64, 0), 1024), true},
		{"squared distance rounds toward zero", image.Pt(164, 0), types.Ptf(64, 1.2e-6), false},
		{"unordered distance", image.Pt(164, 1024), types.Ptf(float32(math.NaN()), 1024), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := cursorBeyondRunDistance_4F8C4B(tc.cursor, tc.position); got != tc.want {
				t.Errorf("cursor %v with player at %v gives %t, want %t", tc.cursor, tc.position, got, tc.want)
			}
		})
	}
}
