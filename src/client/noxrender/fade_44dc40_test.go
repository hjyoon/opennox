package noxrender

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"testing"

	noxcolor "github.com/opennox/libs/color"
	"github.com/opennox/libs/noximage"
)

func TestDarkenScreenRectAgainstRGB555MMX49DC70(t *testing.T) {
	// game_exe_display_modes.py feeds the same rows through 00433F10 and
	// 0049D0F0. Width 35 includes the final three-pixel MMX remainder.
	const width = 35
	pixels := noximage.NewImage16(image.Rect(0, 0, width, 1))
	r := new(NoxRender)
	r.SetData(newRenderData(width, 1))
	r.SetPixBuffer(pixels)
	h := sha256.New()
	for amount := range 256 {
		for i := range width {
			pixels.Pix[i] = uint16(i*1103 + amount*271)
		}
		r.darkenScreenRect_49D0F0(pixels.Rect, amount)
		if err := binary.Write(h, binary.LittleEndian, pixels.Pix[:width]); err != nil {
			t.Fatal(err)
		}
	}
	if got := fmt.Sprintf("%x", h.Sum(nil)); got != "c8f65cacaa615839bb18cd828dc8c548e7dd9abf0f8e1d9e3eac6aa4d5da8078" {
		t.Fatalf("screen subtraction digest %s", got)
	}
}

func TestAdditiveScreenFadeZeroFrames(t *testing.T) {
	r := new(NoxRender)
	r.SetData(newRenderData(4, 1))
	r.SetPixBuffer(noximage.NewImage16(image.Rect(0, 0, 4, 1)))
	for i, schedule := range []func(int, bool, func()) bool{
		r.ScheduleIncreasingAdditiveScreenFade_44DBA0, r.ScheduleDecreasingAdditiveScreenFade_44DBF0,
	} {
		r.FadeReset()
		calls := 0
		if !schedule(0, false, func() { calls++ }) {
			t.Fatal("no fade slot")
		}
		r.DrawFade(false)
		r.DrawFade(false)
		level := i * 255
		if calls != 1 || r.Data().ParticleColor() != (RGB{level, level, level}) {
			t.Fatalf("direction %d: completion count %d, color %v", i, calls, r.Data().ParticleColor())
		}
	}
}

func TestAdditiveScreenFadeFrames(t *testing.T) {
	const width = 35
	pixels := noximage.NewImage16(image.Rect(0, 0, width, 1))
	r := new(NoxRender)
	r.SetData(newRenderData(width, 1))
	r.SetPixBuffer(pixels)
	h := sha256.New()
	for direction, schedule := range []func(int, bool, func()) bool{
		r.ScheduleIncreasingAdditiveScreenFade_44DBA0, r.ScheduleDecreasingAdditiveScreenFade_44DBF0,
	} {
		for _, duration := range []int{1, 3, 7, 255} {
			menu := duration == 7
			r.FadeReset()
			done := false
			if !schedule(duration, menu, func() { done = true }) {
				t.Fatal("no free slot")
			}
			r.DrawFade(!menu)
			if r.fade.slots[0].remainingFrames != duration {
				t.Fatal("frame advanced on other layer")
			}
			for frame := 0; frame <= duration; frame++ {
				for i := range width {
					pixels.Pix[i] = uint16(i*1103 + frame*271)
				}
				r.DrawFade(menu)
				level := int(byte((frame + 1) * (0xff0000 / duration) >> 16))
				if direction == 1 {
					level = 255 - level
				}
				if done != (frame == duration) || r.Data().ParticleColor() != (RGB{level, level, level}) {
					t.Fatalf("direction %d, frame %d/%d: done=%t color=%v", direction, frame, duration, done, r.Data().ParticleColor())
				}
				if err := binary.Write(h, binary.LittleEndian, pixels.Pix[:width]); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	// Original 0044D9F0 -> 0044DDF0/0044DE30 -> MMX rectangle raster.
	if got := fmt.Sprintf("%x", h.Sum(nil)); got != "0f68aa6c070915d780498ce4f8b43648857a2056c3054a5bb5a677c0a6b6c3ee" {
		t.Fatalf("additive RGB555 digest %s", got)
	}
}

func TestCheckFadeOriginalSlots44DFD0(t *testing.T) {
	r := new(NoxRender)
	for _, key := range []FadeKey{FadeInCinemaKey, FadeOutCinemaKey, FadeInScreenKey, FadeOutScreenKey, FadeClearScreenKey} {
		for active := range 16 {
			for matching := range 16 {
				for i := range 4 {
					slot := &r.fade.slots[i]
					slot.flags, slot.key = fadeKeep|fadeMenu, -1
					if active&(1<<i) != 0 {
						slot.flags |= fadeActive
					}
					if matching&(1<<i) != 0 {
						slot.key = key
					}
				}
				// The original returns the first active record, or zero.
				if got := r.CheckFade(key); got != (active&matching != 0) {
					t.Fatalf("key %d, active %04b, matching %04b: found %t", key, active, matching, got)
				}
			}
		}
	}
}

func TestOriginalCinemaAndScreenFadeSteps(t *testing.T) {
	const height = 480
	pixels := noximage.NewImage16(image.Rect(0, 0, 4, height))
	renderer := new(NoxRender)
	renderer.SetData(newRenderData(4, height))
	renderer.SetPixBuffer(pixels)
	const white = uint16(0x7fff)
	fill := func() {
		for i := range pixels.Pix {
			pixels.Pix[i] = white
		}
	}

	renderer.FadeInCinema(16, 10, color.Black)
	for i := 0; i < 12; i++ {
		fill()
		renderer.DrawFade(false)
	}
	if bottomOfBar, next := pixels.Pix[pixels.PixOffset(2, 74)], pixels.Pix[pixels.PixOffset(2, 75)]; bottomOfBar != 0 || next != white {
		t.Fatalf("original retained bars are 75 pixels, got rows 74 and 75 as %#x and %#x", bottomOfBar, next)
	}

	renderer.FadeReset()
	renderer.FadeOutScreen(25, false, nil)
	for i := 0; i <= 25; i++ {
		fill()
		renderer.DrawFade(false)
	}
	want := uint16(noxcolor.RGB5551Color(247, 247, 247))
	if got := pixels.Pix[0]; got != want {
		t.Fatalf("last 25-frame fade-out pixel = %#x, want %#x", got, want)
	}
}

func TestOriginalCinemaBarHeightPercent(t *testing.T) {
	// Rectangle heights observed in GAME.EXE 0044DE80 and 0044DEE0.
	tests := []struct {
		name     string
		height   int
		percent  int32
		duration int
		incoming bool
		bars     []int
	}{
		{name: "incoming", height: 600, percent: 21, duration: 1, incoming: true, bars: []int{126, 126}},
		{name: "outgoing", height: 400, percent: 53, duration: 10, bars: []int{190, 169, 148}},
		{name: "campaign", height: 768, percent: 16, duration: 30, bars: []int{117, 113, 109}},
	}
	const width, white = 4, uint16(0x7fff)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pixels := noximage.NewImage16(image.Rect(0, 0, width, tc.height))
			renderer := new(NoxRender)
			renderer.SetData(newRenderData(width, tc.height))
			renderer.SetPixBuffer(pixels)
			if tc.incoming {
				renderer.FadeInCinema(tc.percent, tc.duration, color.Black)
			} else {
				renderer.FadeOutCinema(tc.percent, tc.duration, color.Black)
			}
			for frame, want := range tc.bars {
				for i := range pixels.Pix {
					pixels.Pix[i] = white
				}
				renderer.DrawFade(false)
				for _, row := range []int{want - 1, tc.height - want} {
					if got := pixels.Pix[pixels.PixOffset(2, row)]; got != 0 {
						t.Fatalf("frame %d row %d = %#x, want black", frame+1, row, got)
					}
				}
				for _, row := range []int{want, tc.height - want - 1} {
					if got := pixels.Pix[pixels.PixOffset(2, row)]; got != white {
						t.Fatalf("frame %d row %d = %#x, want %#x", frame+1, row, got, white)
					}
				}
			}
		})
	}
}
